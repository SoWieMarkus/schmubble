package app

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/bots"
)

// An expert bot is offered and plays a game started against it.
func TestExpertBotGame(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	me := newClient(t, srv)
	me.do("POST", "/auth/register", `{"username":"carla","password":"correct horse"}`, nil)

	var roster struct {
		Items []struct {
			ID    string `json:"id"`
			Level string `json:"level"`
		} `json:"items"`
	}
	if code := me.do("GET", "/bots", "", &roster); code != http.StatusOK {
		t.Fatalf("bots: %d", code)
	}
	expert := ""
	for _, b := range roster.Items {
		if b.Level == "expert" {
			expert = b.ID
		}
	}
	if expert == "" {
		t.Fatalf("no expert bot offered: %+v", roster.Items)
	}

	var created struct {
		ID int64 `json:"id"`
	}
	if code := me.do("POST", "/games", `{"language":"en","opponents":[{"bot":"`+expert+`"}]}`, &created); code != http.StatusCreated {
		t.Fatalf("create game: %d", code)
	}
	gamePath := "/games/" + strconv.FormatInt(created.ID, 10)
	var g gameState
	if code := me.do("POST", gamePath+"/moves", `{"type":"pass"}`, &g); code != http.StatusOK {
		t.Fatalf("pass: %d", code)
	}
	if len(g.Players) != 2 || g.Players[1].Bot != "expert" {
		t.Fatalf("expected an expert bot seat, got %+v", g.Players)
	}
	deadline := time.Now().Add(5 * time.Second)
	for g.CurrentPlayerID == nil || *g.CurrentPlayerID != g.Players[0].ID {
		if time.Now().After(deadline) {
			t.Fatal("the expert bot did not move")
		}
		time.Sleep(20 * time.Millisecond)
		me.do("GET", gamePath, "", &g)
	}
}

// GET /bots and the bot avatar show a bot's persona for the given language.
func TestBotPersonas(t *testing.T) {
	bots.UsePersona(t, "bot-easy", "xx", bots.Persona{Name: "Bébé", Avatar: "quill.svg"})
	srv := newTestServer(t)
	me := newClient(t, srv)
	name := func(query string) string {
		var roster struct {
			Items []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"items"`
		}
		if code := me.do("GET", "/bots"+query, "", &roster); code != http.StatusOK {
			t.Fatalf("bots%s: %d", query, code)
		}
		for _, b := range roster.Items {
			if b.ID == "bot-easy" {
				return b.Name
			}
		}
		t.Fatalf("bot-easy not offered: %+v", roster.Items)
		return ""
	}
	if got := name("?language=xx"); got != "Bébé" {
		t.Errorf("persona name: got %q", got)
	}
	if got := name("?language=en"); got != "Baby Girl" {
		t.Errorf("name in a language without persona: got %q", got)
	}
	if got := name(""); got != "Baby Girl" {
		t.Errorf("default name: got %q", got)
	}
	contentType := func(query string) string {
		resp, err := http.Get(srv.URL + "/api/v1/bots/bot-easy/avatar" + query)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("avatar%s: %d", query, resp.StatusCode)
		}
		return resp.Header.Get("Content-Type")
	}
	if got := contentType("?language=xx"); got != "image/svg+xml" {
		t.Errorf("persona avatar: got %q", got)
	}
	if got := contentType(""); got != "image/jpeg" {
		t.Errorf("default avatar: got %q", got)
	}
}
