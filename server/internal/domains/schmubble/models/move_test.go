package models

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/core/schmubble"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestMove_UniqueConstraint(t *testing.T) {
	tests := []struct {
		name          string
		existingMoves []any
		newMove       Move
		wantError     bool
	}{
		{
			name: "new move with non exisiting turn number for gameID",
			existingMoves: []any{
				&Move{GameID: 1, TurnNumber: 1},
			},
			newMove: Move{GameID: 1, TurnNumber: 2},
		},
		{
			name: "new move with existing turn number for gameID",
			existingMoves: []any{
				&Move{GameID: 1, TurnNumber: 1},
			},
			newMove:   Move{GameID: 1, TurnNumber: 1},
			wantError: true,
		},
		{
			name: "new move with existing turn number for different gameID",
			existingMoves: []any{
				&Move{GameID: 1, TurnNumber: 1},
			},
			newMove:   Move{GameID: 2, TurnNumber: 1},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			if err := db.CreateTable(
				db.AddTable(Move{}),
			); err != nil {
				t.Fatalf("Failed to create table: %v", err)
			}

			// Insert existing moves into the database
			if err := db.Insert(tt.existingMoves...); err != nil {
				t.Fatalf("Failed to insert existing moves: %v", err)
			}

			// Attempt to insert the new move
			err := db.Insert(&tt.newMove)
			if (err != nil) != tt.wantError {
				t.Errorf("Inserting move %v, got error: %v, want error: %v", tt.newMove, err, tt.wantError)
			}
		})
	}
}

func TestMove_SetTurnNumber_GetTurnNumber(t *testing.T) {
	move := Move{
		GameID:     1,
		TurnNumber: 0,
	}

	move.SetTurnNumber(5)

	if move.GetTurnNumber() != 5 {
		t.Errorf("GetTurnNumber() = %d; want %d", move.GetTurnNumber(), 5)
	}

	if move.TurnNumber != 5 {
		t.Errorf("TurnNumber field = %d; want %d", move.TurnNumber, 5)
	}
}

func TestMove_GetPayload(t *testing.T) {
	move := Move{
		GameID: 1,
		Data:   "example",
	}

	expected := "example"
	if move.GetPayload() != expected {
		t.Errorf("GetPayload() = %s; want %s", move.GetPayload(), expected)
	}
}

func TestMove_GetType(t *testing.T) {
	move := Move{
		GameID: 1,
		Type:   schmubble.MoveTypeExchange,
	}

	expectedType := schmubble.MoveTypeExchange
	if move.GetType() != expectedType {
		t.Errorf("GetType() = %s; want %s", move.GetType(), expectedType)
	}
}
