package schmubble

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/tiles"
)

func TestPlayer_GetID(t *testing.T) {
	player := &player{ID: 42}
	if player.GetID() != 42 {
		t.Errorf("GetID() = %d; want 42", player.GetID())
	}
}

func TestPlayer_IsBot(t *testing.T) {
	botPlayer := &player{isBot: true}
	humanPlayer := &player{isBot: false}

	if !botPlayer.IsBot() {
		t.Errorf("IsBot() = %v; want true", botPlayer.IsBot())
	}

	if humanPlayer.IsBot() {
		t.Errorf("IsBot() = %v; want false", humanPlayer.IsBot())
	}
}

func TestPlayer_AddScore_GetScore(t *testing.T) {
	player := &player{score: 10}
	player.AddScore(5)
	if player.GetScore() != 15 {
		t.Errorf("GetScore() = %d; want 15", player.GetScore())
	}
}

func TestPlayer_SetRack_GetRack(t *testing.T) {
	player := player{}
	if player.GetRack() != nil {
		t.Errorf("GetRack() = %v; want nil", player.GetRack())
	}

	newRack := tiles.Rack{{Letter: 'C', Score: 3}, {Letter: 'D', Score: 2}}
	player.SetRack(newRack)

	if !reflect.DeepEqual(player.GetRack(), newRack) {
		t.Errorf("GetRack() = %v; want %v", player.GetRack(), newRack)
	}
}

func TestPlayer_SetReady_Ready(t *testing.T) {
	player := &player{ready: false}
	if player.Ready() {
		t.Errorf("Ready() = %v; want false", player.Ready())
	}

	player.SetReady(true)
	if !player.Ready() {
		t.Errorf("Ready() = %v; want true", player.Ready())
	}
}

func TestPlayer_SetForfeited_HasForfeited(t *testing.T) {
	player := &player{forfeited: false}
	if player.HasForfeited() {
		t.Errorf("HasForfeited() = %v; want false", player.HasForfeited())
	}

	player.SetForfeited()
	if !player.HasForfeited() {
		t.Errorf("HasForfeited() = %v; want true", player.HasForfeited())
	}
}

func TestPlayer_SetTurnOrder_GetTurnOrder(t *testing.T) {
	player := &player{turnOrder: 0}
	player.SetTurnOrder(3)
	if player.GetTurnOrder() != 3 {
		t.Errorf("GetTurnOrder() = %d; want 3", player.GetTurnOrder())
	}
}
