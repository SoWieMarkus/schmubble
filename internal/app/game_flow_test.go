package app

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SoWieMarkus/schmubble/assets/languages"
)

type wsEvent struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// connect opens the event stream of c with its session cookie.
func (c *client) connect(ctx context.Context) *websocket.Conn {
	c.t.Helper()
	wsURL := "ws" + strings.TrimPrefix(c.base, "http") + "/ws"
	conn, res, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{
		HTTPClient: c.http,
		HTTPHeader: http.Header{"Origin": []string{testOrigin}},
	})
	if err != nil {
		c.t.Fatalf("dial websocket: %v (%v)", err, res)
	}
	c.t.Cleanup(func() { conn.CloseNow() }) //nolint:errcheck
	return conn
}

// expect reads events until one of the given type arrives.
func expect(t *testing.T, ctx context.Context, conn *websocket.Conn, eventType string) wsEvent {
	t.Helper()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			t.Fatalf("waiting for %s: %v", eventType, err)
		}
		var e wsEvent
		if err := json.Unmarshal(data, &e); err != nil {
			t.Fatal(err)
		}
		if e.Type == eventType {
			return e
		}
	}
}

type gameState struct {
	ID              int64  `json:"id"`
	State           string `json:"state"`
	DictionaryID    string `json:"dictionaryId"`
	Version         int64  `json:"version"`
	MyPlayerID      int64  `json:"myPlayerId"`
	CurrentPlayerID *int64 `json:"currentPlayerId"`
	Rack            []struct {
		Letter string `json:"letter"`
	} `json:"rack"`
	Players []struct {
		ID           int64  `json:"id"`
		InviteStatus string `json:"inviteStatus"`
		Bot          string `json:"bot"`
		Online       *bool  `json:"online"`
	} `json:"players"`
}

func TestRealtimeGameFlow(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	srv := newTestServer(t)
	alice, bob := newClient(t, srv), newClient(t, srv)
	var aliceMe, bobMe struct {
		ID int64 `json:"id"`
	}
	alice.do("POST", "/auth/register", `{"username":"alice","password":"correct horse"}`, &aliceMe)
	bob.do("POST", "/auth/register", `{"username":"bob","password":"correct horse"}`, &bobMe)

	// Without a session there is no event stream.
	anonymous := newClient(t, srv)
	if _, res, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(anonymous.base, "http")+"/ws", &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{testOrigin}},
	}); err == nil || res == nil || res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous websocket must be rejected, got %v", err)
	}

	aliceWS := alice.connect(ctx)
	bobWS := bob.connect(ctx)

	// Friend request and acceptance arrive live.
	bob.do("POST", "/friends/requests", `{"username":"alice"}`, nil)
	expect(t, ctx, aliceWS, "friend.request")
	if code := alice.do("POST", "/friends/requests/"+strconv.FormatInt(bobMe.ID, 10)+"/accept", "", nil); code != http.StatusNoContent {
		t.Fatalf("accept friend: %d", code)
	}
	expect(t, ctx, bobWS, "friend.accepted")

	// Bob invites alice and a bot.
	var created struct {
		ID int64 `json:"id"`
	}
	body := `{"language":"en","opponents":[{"userId":` + strconv.FormatInt(aliceMe.ID, 10) + `},{"bot":"bot-hard"}],"assists":{"noMove":true}}`
	if code := bob.do("POST", "/games", body, &created); code != http.StatusCreated {
		t.Fatalf("create game: %d", code)
	}
	expect(t, ctx, aliceWS, "game.invited")
	gamePath := "/games/" + strconv.FormatInt(created.ID, 10)

	var g gameState
	if code := alice.do("POST", gamePath+"/accept", "", &g); code != http.StatusOK || g.State != "in_progress" {
		t.Fatalf("accept invitation: %d %s", code, g.State)
	}
	if en, _ := languages.GetLanguage("en"); g.DictionaryID != en.DictionaryID {
		t.Fatalf("game dictionary %q, want the current one %q", g.DictionaryID, en.DictionaryID)
	}
	expect(t, ctx, bobWS, "game.started")

	// Previews never fail with an HTTP error for bad placements.
	var preview struct {
		Valid bool `json:"valid"`
		Error *struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if code := bob.do("POST", gamePath+"/preview", `{"placements":[{"row":0,"column":0,"letter":"A","isJoker":false}]}`, &preview); code != http.StatusOK || preview.Valid || preview.Error == nil {
		t.Fatalf("preview: %d %+v", code, preview)
	}
	// The game was created with the no move assist only.
	var help map[string]any
	if code := bob.do("GET", gamePath+"/assist", "", &help); code != http.StatusOK || help["hasMove"] == nil || help["bestScore"] != nil {
		t.Fatalf("assist: %d %+v", code, help)
	}
	if code := alice.do("GET", gamePath+"/assist", "", nil); code != http.StatusConflict {
		t.Fatalf("assist off turn, expected 409, got %d", code)
	}
	if code := alice.do("POST", gamePath+"/moves", `{"type":"pass"}`, nil); code != http.StatusConflict {
		t.Fatalf("alice is not on turn, expected 409, got %d", code)
	}
	var problem struct {
		Code string `json:"code"`
	}
	if code := bob.do("POST", gamePath+"/moves", `{"type":"place","placements":[{"row":0,"column":0,"letter":"A","isJoker":false}]}`, &problem); code != http.StatusUnprocessableEntity || problem.Code == "" {
		t.Fatalf("invalid placement must be 422 with a code, got %d %+v", code, problem)
	}

	// Bob and alice pass, then the bot moves on its own.
	if code := bob.do("POST", gamePath+"/moves", `{"type":"pass"}`, &g); code != http.StatusOK {
		t.Fatalf("bob passes: %d", code)
	}
	expect(t, ctx, aliceWS, "game.move")
	if code := alice.do("POST", gamePath+"/moves", `{"type":"pass"}`, &g); code != http.StatusOK {
		t.Fatalf("alice passes: %d", code)
	}
	// The bot moves on its own after alice. Players get events for every
	// move, their own included, so wait for the state instead.
	deadline := time.Now().Add(5 * time.Second)
	for {
		bob.do("GET", gamePath, "", &g)
		if g.CurrentPlayerID != nil && *g.CurrentPlayerID == g.Players[0].ID {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the bot did not move")
		}
		time.Sleep(20 * time.Millisecond)
	}

	var moves struct {
		Items []struct {
			Type string `json:"type"`
		} `json:"items"`
	}
	bob.do("GET", gamePath+"/moves", "", &moves)
	if len(moves.Items) != 3 || moves.Items[0].Type != "pass" || moves.Items[1].Type != "pass" {
		t.Fatalf("expected two passes and a bot move, got %+v", moves.Items)
	}

	var list struct {
		Items []struct {
			ID int64 `json:"id"`
		} `json:"items"`
	}
	alice.do("GET", "/games?filter=active", "", &list)
	if len(list.Items) != 1 || list.Items[0].ID != created.ID {
		t.Fatalf("alice has one active game, got %+v", list.Items)
	}

	// Emotes reach the other player live, a second one right away is too fast.
	if code := bob.do("POST", gamePath+"/emote", `{"emote":"fire"}`, nil); code != http.StatusNoContent {
		t.Fatalf("emote: %d", code)
	}
	var emote struct {
		GameID   int64  `json:"gameId"`
		PlayerID int64  `json:"playerId"`
		Emote    string `json:"emote"`
	}
	_ = json.Unmarshal(expect(t, ctx, aliceWS, "emote").Data, &emote)
	if emote.GameID != created.ID || emote.PlayerID != g.MyPlayerID || emote.Emote != "fire" {
		t.Fatalf("unexpected emote %+v, bob is player %d", emote, g.MyPlayerID)
	}
	if code := bob.do("POST", gamePath+"/emote", `{"emote":"clown"}`, nil); code != http.StatusTooManyRequests {
		t.Fatalf("second emote right away, expected 429, got %d", code)
	}
	if code := alice.do("POST", gamePath+"/emote", `{"emote":"poop"}`, nil); code != http.StatusBadRequest {
		t.Fatalf("unknown emote, expected 400, got %d", code)
	}

	// Alice disconnects and comes back: bob, her friend, sees both.
	var presence struct {
		UserID int64 `json:"userId"`
		Online bool  `json:"online"`
	}
	aliceWS.Close(websocket.StatusNormalClosure, "bye") //nolint:errcheck
	_ = json.Unmarshal(expect(t, ctx, bobWS, "presence").Data, &presence)
	if presence.UserID != aliceMe.ID || presence.Online {
		t.Fatalf("expected alice offline, got %+v", presence)
	}
	aliceWS = alice.connect(ctx)
	_ = json.Unmarshal(expect(t, ctx, bobWS, "presence").Data, &presence)
	if presence.UserID != aliceMe.ID || !presence.Online {
		t.Fatalf("expected alice online, got %+v", presence)
	}
	var friends struct {
		Friends []struct {
			Online bool `json:"online"`
		} `json:"friends"`
	}
	bob.do("GET", "/friends", "", &friends)
	if len(friends.Friends) != 1 || !friends.Friends[0].Online {
		t.Fatalf("alice must be listed as online friend, got %+v", friends)
	}

	// The game shows who is online: alice is, the bot has no flag.
	bob.do("GET", gamePath, "", &g)
	for _, p := range g.Players {
		switch {
		case p.Bot != "" && p.Online != nil:
			t.Fatalf("bots have no online flag, got %+v", p)
		case p.Bot == "" && p.ID != g.MyPlayerID && (p.Online == nil || !*p.Online):
			t.Fatalf("alice must be online in the game, got %+v", p)
		}
	}

	// Without the friendship bob still learns about alice, they share a game.
	if code := bob.do("DELETE", "/friends/"+strconv.FormatInt(aliceMe.ID, 10), "", nil); code != http.StatusNoContent {
		t.Fatalf("remove friend: %d", code)
	}
	aliceWS.Close(websocket.StatusNormalClosure, "bye") //nolint:errcheck
	_ = json.Unmarshal(expect(t, ctx, bobWS, "presence").Data, &presence)
	if presence.UserID != aliceMe.ID || presence.Online {
		t.Fatalf("expected alice offline for her co-player, got %+v", presence)
	}
}
