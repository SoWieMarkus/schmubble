package game

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/internal/storage/sqlc"
	"github.com/SoWieMarkus/schmubble/pkg/schmubble"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
)

func TestBestPlacement(t *testing.T) {
	if _, ok := bestPlacement(nil); ok {
		t.Fatal("expected no best placement for empty results")
	}
	results := []solver.SolverResult{
		{Word: "a", Score: 3},
		{Word: "b", Score: 9},
		{Word: "c", Score: 5},
	}
	best, ok := bestPlacement(results)
	if !ok {
		t.Fatal("expected a best placement")
	}
	if best.Score != 9 || best.Word != "b" {
		t.Fatalf("expected highest-scoring result (b,9), got (%s,%d)", best.Word, best.Score)
	}
}

func TestFindCurrentBot(t *testing.T) {
	uid := int64(7)
	players := []sqlc.GamePlayer{
		{ID: 1, UserID: &uid, IsBot: false, Active: true, TurnOrder: 0},
		{ID: 2, IsBot: true, Active: true, TurnOrder: 1},
		{ID: 3, IsBot: true, Active: false, TurnOrder: 2}, // forfeited bot
	}

	if _, ok := findCurrentBot(players, 0); ok {
		t.Fatal("human at index 0 must not be treated as bot")
	}
	bot, ok := findCurrentBot(players, 1)
	if !ok || bot.ID != 2 {
		t.Fatalf("expected active bot id 2 at index 1, got ok=%v id=%d", ok, bot.ID)
	}
	if _, ok := findCurrentBot(players, 2); ok {
		t.Fatal("inactive (forfeited) bot must not be selected")
	}
}

func TestBoardWithHistoryUnknownBoard(t *testing.T) {
	if _, err := boardWithHistory("does-not-exist", nil); err == nil {
		t.Fatal("expected error for unknown board")
	}
}

func TestComputeBotMoveEmptyRackPasses(t *testing.T) {
	snapshot := &Snapshot{
		Game:  sqlc.Game{LanguageCode: "en", BoardName: "default"},
		Moves: nil,
	}
	bot := sqlc.GamePlayer{ID: 2, IsBot: true, Active: true, Rack: ""}

	input, err := computeBotMove(snapshot, bot)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if input.Type != schmubble.MoveTypePass {
		t.Fatalf("expected pass for empty rack, got %q", input.Type)
	}
}
