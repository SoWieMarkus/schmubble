package schmubble

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/tiles"
)

func TestGame_GetID(t *testing.T) {
	gameID := int64(42)
	game := &game{id: gameID}

	if got := game.GetID(); got != gameID {
		t.Errorf("Game.GetID() = %v, want %v", got, gameID)
	}
}

func TestGame_SetBag_GetBag(t *testing.T) {
	initialBag := tiles.Bag{}
	game := &game{bag: initialBag}

	if got := game.GetBag(); !reflect.DeepEqual(initialBag, got) {
		t.Errorf("Game.GetBag() = %v, want %v", got, initialBag)
	}

	newBag := tiles.Bag{tiles.NewTile('A', 1)}
	game.SetBag(newBag)

	if got := game.GetBag(); !reflect.DeepEqual(got, newBag) {
		t.Errorf("Game.GetBag() = %v, want %v", got, newBag)
	}
}

func TestGame_SetState_GetState(t *testing.T) {
	initialState := GameStateWaitingForPlayers
	game := &game{state: initialState}

	if got := game.GetState(); got != initialState {
		t.Errorf("Game.GetState() = %v, want %v", got, initialState)
	}
	newState := GameStateInProgress
	game.SetState(newState)

	if got := game.GetState(); got != newState {
		t.Errorf("Game.GetState() = %v, want %v", got, newState)
	}
}

func TestGame_SetCurrentPlayerIndex_GetCurrentPlayerIndex(t *testing.T) {
	initialIndex := 0
	game := &game{currentPlayerIndex: initialIndex}

	if got := game.GetCurrentPlayerIndex(); got != initialIndex {
		t.Errorf("Game.GetCurrentPlayerIndex() = %v, want %v", got, initialIndex)
	}
	newIndex := 1
	game.SetCurrentPlayerIndex(newIndex)

	if got := game.GetCurrentPlayerIndex(); got != newIndex {
		t.Errorf("Game.GetCurrentPlayerIndex() = %v, want %v", got, newIndex)
	}
}
