package models

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/internal/testlib"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

func TestLevel_GetRack(t *testing.T) {
	rack := tiles.Rack{
		{Letter: 'A', Score: 1},
		{Letter: 'B', Score: 3},
		{Letter: 'C', Score: 3},
	}

	level := &Level{
		Rack: rack.Encode(),
	}

	decodedRack := level.GetRack()
	if !reflect.DeepEqual(decodedRack, rack) {
		t.Errorf("Expected rack %v, got %v", rack, decodedRack)
	}
}

func TestLevel_GetBoard(t *testing.T) {
	boardString := ".....\n.....\n..S..\n.....\n....."
	defaultBoard, err := board.FromString(boardString)
	if err != nil {
		t.Fatalf("Failed to create default board: %v", err)
	}
	initialPlacements := []board.TilePlacement{
		{Tile: tiles.Tile{Letter: 'A', Score: 1}, Coordinate: board.Coordinate{Row: 2, Column: 2}},
		{Tile: tiles.Tile{Letter: 'B', Score: 3}, Coordinate: board.Coordinate{Row: 2, Column: 3}},
	}
	if err := defaultBoard.SetTile(initialPlacements...); err != nil {
		t.Fatalf("Failed to set initial tiles on default board: %v", err)
	}

	level := &Level{
		Board: boardString,
		Tiles: board.EncodeTilePlacements(initialPlacements),
	}

	reconstructedBoard := level.GetBoard()
	if !reflect.DeepEqual(reconstructedBoard, defaultBoard) {
		t.Errorf("Expected board %v, got %v", defaultBoard, reconstructedBoard)
	}
}

func TestResult_UniqueConstraints(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	result1 := LevelResult{
		UserID:      1,
		LevelNumber: 1,
		Score:       100,
		Solution:    "solution1",
	}
	result2 := LevelResult{
		UserID:      1,
		LevelNumber: 1,
		Score:       150,
		Solution:    "solution2",
	}

	if err := db.CreateTable(
		db.AddTable(LevelResult{}),
	); err != nil {
		t.Fatalf("Failed to create Result table: %v", err)
	}

	if err := db.Insert(&result1); err != nil {
		t.Fatalf("Failed to insert first result: %v", err)
	}
	if err := db.Insert(&result2); err == nil {
		t.Fatalf("Expected unique constraint violation when inserting second result, but insert succeeded")
	}
}
