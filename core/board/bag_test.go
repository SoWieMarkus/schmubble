package board

import (
	"reflect"
	"testing"
)

func Test_NewBag(t *testing.T) {
	tiles := []Tile{
		{Letter: 'A', Score: 1},
		{Letter: 'B', Score: 3},
	}
	bag := NewBag(tiles)
	if len(bag.Tiles) != 2 {
		t.Errorf("Expected 2 tiles in bag, got %d", len(bag.Tiles))
	}
}

func TestBag_DeepCopy(t *testing.T) {
	originalTiles := []Tile{
		{Letter: 'A', Score: 1},
		{Letter: 'B', Score: 3},
	}
	bag := NewBag(originalTiles)
	copiedBag := bag.DeepCopy()

	// Modify the copied bag
	copiedBag.Tiles[0].Letter = 'Z'

	// Check that the original bag is unchanged
	if bag.Tiles[0].Letter != 'A' {
		t.Errorf("Expected original bag tile to be 'A', got '%c'", bag.Tiles[0].Letter)
	}
}

func TestBag_Draw(t *testing.T) {
	tests := []struct {
		name         string
		initialTiles []Tile
		drawAmount   int
		expectedDraw []Tile
		expectedLeft int
	}{
		{
			name: "Draw fewer tiles than available",
			initialTiles: []Tile{
				{Letter: 'A', Score: 1},
				{Letter: 'B', Score: 3},
				{Letter: 'C', Score: 3},
			},
			drawAmount:   2,
			expectedDraw: []Tile{{Letter: 'A', Score: 1}, {Letter: 'B', Score: 3}},
			expectedLeft: 1,
		},
		{
			name: "Draw more tiles than available",
			initialTiles: []Tile{
				{Letter: 'A', Score: 1},
				{Letter: 'B', Score: 3},
			},
			drawAmount:   5,
			expectedDraw: []Tile{{Letter: 'A', Score: 1}, {Letter: 'B', Score: 3}},
			expectedLeft: 0,
		},
		{
			name:         "Draw from empty bag",
			initialTiles: []Tile{},
			drawAmount:   3,
			expectedDraw: []Tile{},
			expectedLeft: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bag := NewBag(tt.initialTiles)
			drawnTiles := bag.Draw(tt.drawAmount)

			if len(drawnTiles) != len(tt.expectedDraw) {
				t.Errorf("Expected %d drawn tiles, got %d", len(tt.expectedDraw), len(drawnTiles))
			}
			if !reflect.DeepEqual(drawnTiles, tt.expectedDraw) {
				t.Errorf("Expected drawn tiles %v, got %v", tt.expectedDraw, drawnTiles)
			}
			if bag.Count() != tt.expectedLeft {
				t.Errorf("Expected %d tiles left in bag, got %d", tt.expectedLeft, bag.Count())
			}
		})
	}
}

func TestBag_Count(t *testing.T) {
	tiles := []Tile{
		{Letter: 'A', Score: 1},
		{Letter: 'B', Score: 3},
		{Letter: 'C', Score: 3},
	}
	bag := NewBag(tiles)
	if bag.Count() != 3 {
		t.Errorf("Expected bag count to be 3, got %d", bag.Count())
	}
}

func TestBag_Exchange(t *testing.T) {
	tests := []struct {
		name          string
		initialTiles  []Tile
		exchangeTiles []Tile
		expectedTiles []Tile
		expectedBag   []Tile
		expectedError bool
	}{
		{
			name: "Successful exchange",
			initialTiles: []Tile{
				{Letter: 'A', Score: 1},
				{Letter: 'B', Score: 3},
				{Letter: 'C', Score: 3},
			},
			exchangeTiles: []Tile{
				{Letter: 'D', Score: 2},
				{Letter: 'E', Score: 1},
			},
			expectedTiles: []Tile{
				{Letter: 'A', Score: 1},
				{Letter: 'B', Score: 3},
			},
			expectedBag: []Tile{
				{Letter: 'C', Score: 3},
				{Letter: 'D', Score: 2},
				{Letter: 'E', Score: 1},
			},
			expectedError: false,
		},
		{
			name: "Exchange more tiles than in bag",
			initialTiles: []Tile{
				{Letter: 'A', Score: 1},
			},
			exchangeTiles: []Tile{
				{Letter: 'B', Score: 3},
				{Letter: 'C', Score: 3},
			},
			expectedTiles: nil,
			expectedBag: []Tile{
				{Letter: 'A', Score: 1},
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bag := NewBag(tt.initialTiles)
			exchangedTiles, err := bag.Exchange(tt.exchangeTiles)

			if (err != nil) != tt.expectedError {
				t.Errorf("Expected error: %v, got: %v", tt.expectedError, err)
			}

			if !reflect.DeepEqual(bag.Tiles, tt.expectedBag) {
				t.Errorf("Expected bag tiles after exchange to be %v, got %v", tt.expectedBag, bag.Tiles)
			}

			if tt.expectedError {
				if exchangedTiles != nil {
					t.Errorf("Expected exchanged tiles to be nil on error, got %v", exchangedTiles)
				}
				if !reflect.DeepEqual(bag.Tiles, tt.initialTiles) {
					t.Errorf("Expected bag tiles to remain unchanged, got %v", bag.Tiles)
				}
				return
			}

			if len(exchangedTiles) != len(tt.exchangeTiles) {
				t.Errorf("Expected %d exchanged tiles, got %d", len(tt.exchangeTiles), len(exchangedTiles))
			}

			if !reflect.DeepEqual(exchangedTiles, tt.expectedTiles) {
				t.Errorf("Expected exchanged tiles %v, got %v", tt.expectedTiles, exchangedTiles)
			}
		})
	}
}

func TestBag_Shuffle(t *testing.T) {
	tiles := []Tile{
		{Letter: 'A', Score: 1},
		{Letter: 'B', Score: 3},
		{Letter: 'C', Score: 3},
		{Letter: 'D', Score: 2},
		{Letter: 'E', Score: 1},
	}
	original := NewBag(tiles)

	// Shuffle with a fixed seed
	bag := original.DeepCopy()
	bag.Shuffle(42)
	firstShuffle := bag.DeepCopy()

	// Shuffle again with the same seed
	bag = original.DeepCopy()
	bag.Shuffle(42)
	secondShuffle := bag.DeepCopy()

	if !reflect.DeepEqual(firstShuffle, secondShuffle) {
		t.Errorf("Expected shuffles with the same seed to be equal, got %v and %v", firstShuffle, secondShuffle)
	}

	// Shuffle with a different seed
	bag = original.DeepCopy()
	bag.Shuffle(99)
	thirdShuffle := bag.DeepCopy()

	if reflect.DeepEqual(firstShuffle, thirdShuffle) {
		t.Errorf("Expected shuffles with different seeds to be different, but got the same order %v", thirdShuffle)
	}
}

func TestBag_EncodeDecode(t *testing.T) {
	tests := []struct {
		name         string
		initialTiles []Tile
	}{
		{
			name: "Encode and Decode Bag",
			initialTiles: []Tile{
				{Letter: 'A', Score: 1},
				{Letter: 'B', Score: 3},
				{Letter: 'C', Score: 3},
			},
		},
		{
			name:         "Encode and Decode Empty Bag",
			initialTiles: []Tile{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bag := NewBag(tt.initialTiles)
			encoded := bag.Encode()
			decodedBag, err := DecodeBag(encoded)
			if err != nil {
				t.Fatalf("DecodeBag() returned error: %v", err)
			}
			if !reflect.DeepEqual(bag.Tiles, decodedBag.Tiles) {
				t.Errorf("Decoded bag tiles %v do not match original %v", decodedBag.Tiles, bag.Tiles)
			}
		})
	}
}

func Test_DecodeBag_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		encoded string
	}{
		{
			name:    "Decode invalid bag",
			encoded: "invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decodedBag, err := DecodeBag(tt.encoded)
			if err == nil {
				t.Errorf("Expected error for invalid encoded bag, got decoded bag: %v", decodedBag)
			}
			if decodedBag != nil {
				t.Errorf("Expected nil decoded bag for invalid input, got: %v", decodedBag)
			}
		})
	}
}
