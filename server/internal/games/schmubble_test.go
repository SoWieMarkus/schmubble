package schmubble

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/board"
)

func Test_DecodeEncodeMovePlay(t *testing.T) {
	tests := []struct {
		name  string
		tiles []board.TilePlacement
	}{
		{
			name: "Single tile placement",
			tiles: []board.TilePlacement{
				{
					Tile: board.NewTile('A', 1),
					Coordinate: board.Coordinate{
						Row:    1,
						Column: 2,
					},
				},
			},
		},
		{
			name: "Multiple tile placement",
			tiles: []board.TilePlacement{
				{
					Tile: board.NewTile('A', 1),
					Coordinate: board.Coordinate{
						Row:    1,
						Column: 2,
					},
				},
				{
					Tile: board.NewTile('B', 2),
					Coordinate: board.Coordinate{
						Row:    1,
						Column: 2,
					},
				},
			},
		},
		{
			name:  "No tile placement",
			tiles: []board.TilePlacement{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded := EncodeMovePlay(tt.tiles)

			decoded, err := DecodeMovePlay(encoded)
			if err != nil {
				t.Fatalf("Decoding failed: %v", err)
			}
			if len(tt.tiles) != len(decoded) {
				t.Fatalf("Expected %d tiles, got %d", len(tt.tiles), len(decoded))
			}

			if !reflect.DeepEqual(tt.tiles, decoded) {
				t.Errorf("Expected tiles %+v, got %+v", tt.tiles, decoded)
			}
		})
	}
}

func Test_DecodeEncodeMoveExchange(t *testing.T) {
	tests := []struct {
		name  string
		tiles []board.Tile
	}{
		{
			name: "Single tile placement",
			tiles: []board.Tile{
				board.NewTile('A', 1),
			},
		},
		{
			name: "Multiple tile placement",
			tiles: []board.Tile{
				board.NewTile('A', 1),
				board.NewTile('B', 2),
			},
		},
		{
			name:  "No tile placement",
			tiles: []board.Tile{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded := EncodeMoveExchange(tt.tiles)

			decoded, err := DecodeMoveExchange(encoded)

			if err != nil {
				t.Fatalf("Decoding failed: %v", err)
			}
			if len(tt.tiles) != len(decoded) {
				t.Fatalf("Expected %d tiles, got %d", len(tt.tiles), len(decoded))
			}

			if !reflect.DeepEqual(tt.tiles, decoded) {
				t.Errorf("Expected tiles %+v, got %+v", tt.tiles, decoded)
			}
		})
	}
}

func Test_NewSchmubbleGame(t *testing.T) {
	// TODO: Implement test for NewSchmubbleGame
}
