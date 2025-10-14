package visualizer

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/board"
)

const testBoard = `4.2.4
.1.1.
-.S.-
.1.1.
4.3.4`

func TestConsoleRenderer_NewConsoleRenderer(t *testing.T) {
	defaultBoard, err := board.Default()
	if err != nil {
		t.Fatalf("Failed to create default board: %v", err)
	}
	placements := []board.TilePlacement{
		{
			Coordinate: board.Coordinate{Row: 7, Column: 7},
			Tile:       board.Tile{Letter: 'A', Score: 1},
		},
	}
	options := VisualizerOptions{}
	renderer := NewConsoleRenderer(defaultBoard, placements, options)

	if renderer == nil {
		t.Error("Expected NewConsoleRenderer to return a non-nil ConsoleRenderer")
	}
}

func TestConsoleRenderer_getEffectColor(t *testing.T) {
	startEffect := board.StartEffect()
	doubleLetterEffect := board.DoubleLetterEffect()
	tripleLetterEffect := board.TripleLetterEffect()
	doubleWordEffect := board.DoubleWordEffect()
	tripleWordEffect := board.TripleWordEffect()
	tests := []struct {
		Name     string
		Effect   *board.Effect
		Expected string
	}{
		{"StartEffect", &startEffect, BG_MAGENTA},
		{"DoubleLetterEffect", &doubleLetterEffect, BG_CYAN},
		{"TripleLetterEffect", &tripleLetterEffect, BG_BLUE},
		{"DoubleWordEffect", &doubleWordEffect, BG_RED},
		{"TripleWordEffect", &tripleWordEffect, BG_GREEN},
		{"NilEffect", nil, ""},
		{"UnknownEffect", &board.Effect{Type: board.EffectType(999), CharacterMultiplier: 1, WordMultiplier: 1}, BG_GRAY},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			renderer := &ConsoleRenderer{
				options: VisualizerOptions{
					ColorTheme: ColorTheme{
						StartEffect:        BG_MAGENTA,
						DoubleLetterEffect: BG_CYAN,
						TripleLetterEffect: BG_BLUE,
						DoubleWordEffect:   BG_RED,
						TripleWordEffect:   BG_GREEN,
						UnknownEffect:      BG_GRAY,
					},
					BorderCell: '█',
				},
			}
			color := renderer.getEffectColor(tt.Effect)
			if color != tt.Expected {
				t.Errorf("getEffectColor(%v) = %v; want %v %v", tt.Effect, color, tt.Expected, RESET)
			}
		})
	}
}

func TestConsoleRenderer_getEffectCode(t *testing.T) {
	startEffect := board.StartEffect()
	doubleLetterEffect := board.DoubleLetterEffect()
	tripleLetterEffect := board.TripleLetterEffect()
	doubleWordEffect := board.DoubleWordEffect()
	tripleWordEffect := board.TripleWordEffect()

	tests := []struct {
		Name     string
		Effect   *board.Effect
		Expected rune
	}{
		{"StartEffect", &startEffect, board.EffectCodeStart},
		{"DoubleLetterEffect", &doubleLetterEffect, board.EffectCodeDoubleLetter},
		{"TripleLetterEffect", &tripleLetterEffect, board.EffectCodeTripleLetter},
		{"DoubleWordEffect", &doubleWordEffect, board.EffectCodeDoubleWord},
		{"TripleWordEffect", &tripleWordEffect, board.EffectCodeTripleWord},
		{"NilEffect", nil, board.EffectCodeEmpty},
		{"UnknownEffect", &board.Effect{Type: board.EffectType(999), CharacterMultiplier: 1, WordMultiplier: 1}, '?'},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			renderer := &ConsoleRenderer{}
			code := renderer.getEffectCode(tt.Effect)
			if code != tt.Expected {
				t.Errorf("getEffectCode(%v) = %v; want %v", tt.Effect, code, tt.Expected)
			}
		})
	}
}

func TestConsoleRenderer_renderMoveInfo(t *testing.T) {
	tests := []struct {
		Name           string
		TilePlacements []board.TilePlacement
		Expected       string
	}{
		{
			Name:           "No placements",
			TilePlacements: []board.TilePlacement{},
			Expected:       "\nMove: 0 tiles placed\n",
		},
		{
			Name: "Single placement",
			TilePlacements: []board.TilePlacement{
				{
					Coordinate: board.Coordinate{Row: 7, Column: 7},
					Tile:       board.Tile{Letter: 'A', Score: 1},
				},
			},
			Expected: "\nMove: 1 tiles placed\n  1: A at (7,7)\n",
		},
		{
			Name: "Multiple placements",
			TilePlacements: []board.TilePlacement{
				{
					Coordinate: board.Coordinate{Row: 7, Column: 7},
					Tile:       board.Tile{Letter: 'H', Score: 4},
				},
				{
					Coordinate: board.Coordinate{Row: 7, Column: 8},
					Tile:       board.Tile{Letter: 'E', Score: 1},
				},
				{
					Coordinate: board.Coordinate{Row: 7, Column: 9},
					Tile:       board.Tile{Letter: 'L', Score: 1},
				},
			},
			Expected: "\nMove: 3 tiles placed\n  1: H at (7,7)\n  2: E at (7,8)\n  3: L at (7,9)\n",
		},
		{
			Name: "Joker placement",
			TilePlacements: []board.TilePlacement{
				{
					Coordinate: board.Coordinate{Row: 0, Column: 0},
					Tile:       board.Tile{Letter: 'Z', Score: 10, IsJoker: true},
				},
			},
			Expected: "\nMove: 1 tiles placed\n  1: Z at (0,0)\n",
		},
		{
			Name: "High coordinate values",
			TilePlacements: []board.TilePlacement{
				{
					Coordinate: board.Coordinate{Row: 14, Column: 14},
					Tile:       board.Tile{Letter: 'X', Score: 8},
				},
			},
			Expected: "\nMove: 1 tiles placed\n  1: X at (14,14)\n",
		},
		{
			Name: "Mixed tiles with different scores",
			TilePlacements: []board.TilePlacement{
				{
					Coordinate: board.Coordinate{Row: 3, Column: 5},
					Tile:       board.Tile{Letter: 'Q', Score: 10},
				},
				{
					Coordinate: board.Coordinate{Row: 4, Column: 5},
					Tile:       board.Tile{Letter: 'U', Score: 1},
				},
			},
			Expected: "\nMove: 2 tiles placed\n  1: Q at (3,5)\n  2: U at (4,5)\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			renderer := &ConsoleRenderer{
				tilePlacements: tt.TilePlacements,
			}

			result := renderer.renderMoveInfo()

			if result != tt.Expected {
				t.Errorf("renderMoveInfo() = %q; want %q", result, tt.Expected)
			}
		})
	}
}

func TestConsoleRenderer_buildDisplayMatrix(t *testing.T) {
	testBoard, err := board.FromString(testBoard)
	if err != nil {
		t.Fatalf("Failed to create board from string: %v", err)
	}

	placements := []board.TilePlacement{
		{
			Coordinate: board.Coordinate{Row: 0, Column: 2},
			Tile:       board.Tile{Letter: 'H', Score: 4},
		},
		{
			Coordinate: board.Coordinate{Row: 1, Column: 2},
			Tile:       board.Tile{Letter: 'E', Score: 1},
		},
		{
			Coordinate: board.Coordinate{Row: 2, Column: 2},
			Tile:       board.Tile{Letter: 'L', Score: 1},
		},
		{
			Coordinate: board.Coordinate{Row: 3, Column: 2},
			Tile:       board.Tile{Letter: 'L', Score: 1},
		},
		{
			Coordinate: board.Coordinate{Row: 4, Column: 2},
			Tile:       board.Tile{Letter: 'O', Score: 1},
		},
	}

	if err := testBoard.SetTile(placements...); err != nil {
		t.Fatalf("Failed to set tiles: %v", err)
	}

	tests := []struct {
		Name       string
		Options    VisualizerOptions
		Placements []board.TilePlacement
		Expected   [][]DisplayCell
	}{
		{
			Name: "With effects and without placements",
			Options: VisualizerOptions{
				ColorTheme: ColorTheme{
					StartEffect:            "BG_S",
					DoubleLetterEffect:     "BG_1",
					TripleLetterEffect:     "BG_2",
					DoubleWordEffect:       "BG_3",
					TripleWordEffect:       "BG_4",
					UnknownEffect:          "BG_U",
					BorderBackgroundColor:  "BG_B",
					NewTileLetter:          "FG_T",
					NewTileBackground:      "BG_T",
					JokerTileColor:         "FG_J",
					ExistingTileLetter:     "FG_E",
					ExistingTileBackground: "BG_E",
				},
				BorderCell:  '#',
				ShowEffects: true,
			},
			Placements: nil,
			Expected: [][]DisplayCell{
				{
					{DisplayChar: board.EffectCodeTripleWord, LetterColor: "", BackgroundColor: "BG_4"},
					{DisplayChar: '.', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: 'H', LetterColor: "FG_E", BackgroundColor: "BG_E"},
					{DisplayChar: '.', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: board.EffectCodeTripleWord, LetterColor: "", BackgroundColor: "BG_4"},
				},
				{
					{DisplayChar: '.', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: board.EffectCodeDoubleLetter, LetterColor: "", BackgroundColor: "BG_1"},
					{DisplayChar: 'E', LetterColor: "FG_E", BackgroundColor: "BG_E"},
					{DisplayChar: board.EffectCodeDoubleLetter, LetterColor: "", BackgroundColor: "BG_1"},
					{DisplayChar: '.', LetterColor: "", BackgroundColor: ""},
				},
				{
					{DisplayChar: '#', LetterColor: "", BackgroundColor: "BG_B"},
					{DisplayChar: '.', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: 'L', LetterColor: "FG_E", BackgroundColor: "BG_E"},
					{DisplayChar: '.', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: '#', LetterColor: "", BackgroundColor: "BG_B"},
				},
				{
					{DisplayChar: '.', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: board.EffectCodeDoubleLetter, LetterColor: "", BackgroundColor: "BG_1"},
					{DisplayChar: 'L', LetterColor: "FG_E", BackgroundColor: "BG_E"},
					{DisplayChar: board.EffectCodeDoubleLetter, LetterColor: "", BackgroundColor: "BG_1"},
					{DisplayChar: '.', LetterColor: "", BackgroundColor: ""},
				},
				{
					{DisplayChar: board.EffectCodeTripleWord, LetterColor: "", BackgroundColor: "BG_4"},
					{DisplayChar: '.', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: 'O', LetterColor: "FG_E", BackgroundColor: "BG_E"},
					{DisplayChar: '.', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: board.EffectCodeTripleWord, LetterColor: "", BackgroundColor: "BG_4"},
				},
			},
		},
		{
			Name: "Without effects and without placements",
			Options: VisualizerOptions{
				ColorTheme: ColorTheme{
					BorderBackgroundColor:  "BG_B",
					NewTileLetter:          "FG_T",
					NewTileBackground:      "BG_T",
					JokerTileColor:         "FG_J",
					ExistingTileLetter:     "FG_E",
					ExistingTileBackground: "BG_E",
				},
				BorderCell:  '#',
				ShowEffects: false,
			},
			Placements: nil,
			Expected: [][]DisplayCell{
				{
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: 'H', LetterColor: "FG_E", BackgroundColor: "BG_E"},
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
				},
				{
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: 'E', LetterColor: "FG_E", BackgroundColor: "BG_E"},
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
				},
				{
					{DisplayChar: '#', LetterColor: "", BackgroundColor: "BG_B"},
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: 'L', LetterColor: "FG_E", BackgroundColor: "BG_E"},
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: '#', LetterColor: "", BackgroundColor: "BG_B"},
				},
				{
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: 'L', LetterColor: "FG_E", BackgroundColor: "BG_E"},
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
				},
				{
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: 'O', LetterColor: "FG_E", BackgroundColor: "BG_E"},
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
					{DisplayChar: ' ', LetterColor: "", BackgroundColor: ""},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			renderer := NewConsoleRenderer(testBoard, tt.Placements, tt.Options)
			displayMatrix, err := renderer.buildDisplayMatrix()
			if err != nil {
				t.Fatalf("Failed to build display matrix: %v", err)
			}
			for rowIdx, row := range displayMatrix {
				for colIdx, cell := range row {
					expectedCell := tt.Expected[rowIdx][colIdx]
					if !reflect.DeepEqual(cell, expectedCell) {
						t.Errorf("Cell mismatch at (%d,%d): got %+v, want %+v", rowIdx, colIdx, cell, expectedCell)
					}
				}
			}
		})
	}
}
