package app

import (
	"net/http"
	"strconv"
	"testing"
	"time"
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
