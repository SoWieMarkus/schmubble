package tiles

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/pkg/language"
)

func TestBag_DeepCopy(t *testing.T) {
	originalTiles := []Tile{
		{Letter: 'A', Score: 1},
		{Letter: 'B', Score: 3},
	}
	bag := Bag(originalTiles)
	copiedBag := bag.DeepCopy()

	// Modify the copied bag
	copiedBag[0].Letter = 'Z'

	// Check that the original bag is unchanged
	if bag[0].Letter != 'A' {
		t.Errorf("Expected original bag tile to be 'A', got '%c'", bag[0].Letter)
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
			bag := Bag(tt.initialTiles)
			drawnTiles := bag.Draw(tt.drawAmount)

			if len(drawnTiles) != len(tt.expectedDraw) {
				t.Errorf("Expected %d drawn tiles, got %d", len(tt.expectedDraw), len(drawnTiles))
			}
			if !reflect.DeepEqual(drawnTiles, tt.expectedDraw) {
				t.Errorf("Expected drawn tiles %v, got %v", tt.expectedDraw, drawnTiles)
			}
			if len(bag) != tt.expectedLeft {
				t.Errorf("Expected %d tiles left in bag, got %d", tt.expectedLeft, len(bag))
			}
		})
	}
}

func TestBag_Exchange(t *testing.T) {
	tests := []struct {
		name          string
		initialBag    Bag
		exchangeTiles []Tile
		expectedTiles []Tile
		expectedBag   Bag
		expectedError bool
	}{
		{
			name: "Successful exchange",
			initialBag: Bag{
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
			expectedBag: Bag{
				{Letter: 'C', Score: 3},
				{Letter: 'D', Score: 2},
				{Letter: 'E', Score: 1},
			},
			expectedError: false,
		},
		{
			name: "Exchange more tiles than in bag",
			initialBag: []Tile{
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
		{
			name: "Exchange exactly the amount of tiles than in bag",
			initialBag: []Tile{
				{Letter: 'A', Score: 1},
				{Letter: 'B', Score: 3},
			},
			exchangeTiles: []Tile{
				{Letter: 'C', Score: 3},
				{Letter: 'D', Score: 3},
			},
			expectedTiles: nil,
			expectedBag: []Tile{
				{Letter: 'A', Score: 1},
				{Letter: 'B', Score: 3},
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exchangedTiles, err := tt.initialBag.Exchange(tt.exchangeTiles)

			if (err != nil) != tt.expectedError {
				t.Errorf("Expected error: %v, got: %v", tt.expectedError, err)
			}

			if !reflect.DeepEqual(tt.initialBag, tt.expectedBag) {
				t.Errorf("Expected bag tiles after exchange to be %v, got %v", tt.expectedBag, tt.initialBag)
			}

			if tt.expectedError {
				if exchangedTiles != nil {
					t.Errorf("Expected exchanged tiles to be nil on error, got %v", exchangedTiles)
				}
				if !reflect.DeepEqual(tt.initialBag, tt.initialBag) {
					t.Errorf("Expected bag tiles to remain unchanged, got %v", tt.initialBag)
				}
				return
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
	original := Bag(tiles)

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
			bag := Bag(tt.initialTiles)
			encoded := bag.Encode()
			decodedBag, err := DecodeBag(encoded)
			if err != nil {
				t.Fatalf("DecodeBag() returned error: %v", err)
			}
			if !reflect.DeepEqual(bag, decodedBag) {
				t.Errorf("Decoded bag tiles %v do not match original %v", decodedBag, bag)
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

func Test_BagFromLanguage(t *testing.T) {
	language := language.Language{
		Code: "TEST",
		LetterDistribution: map[rune]int{
			'A': 2,
			'B': 3,
			'C': 1,
		},
		Joker: 2,
	}
	bag, err := NewBagFromLanguage(&language)
	if err != nil {
		t.Fatalf("BagFromLanguage() returned error: %v", err)
	}

	// Expect 8 tiles, 2 A's, 3 B's, 1 C, and 2 Jokers
	if len(*bag) != 8 {
		t.Errorf("Expected bag to have 8 tiles, got %d", len(*bag))
	}

	for letter, count := range language.LetterDistribution {
		actualCount := 0
		for _, tile := range *bag {
			if tile.Letter == letter {
				actualCount++
			}
		}
		if actualCount != count {
			t.Errorf("Expected %d tiles of letter '%c', got %d", count, letter, actualCount)
		}
	}

	jokerCount := 0
	for _, tile := range *bag {
		if tile.IsJoker {
			jokerCount++
			if tile != Joker() {
				t.Errorf("Expected joker tile to equal Joker(), got %+v", tile)
			}
		}
	}
	if jokerCount != language.Joker {
		t.Errorf("Expected %d jokers, got %d", language.Joker, jokerCount)
	}
}

func TestNewScaledBag(t *testing.T) {
	lang := language.Language{
		LetterDistribution: map[rune]int{'A': 4, 'B': 3, 'E': 1, 'Q': 1, 'X': 1},
		LetterScores:       map[rune]int{'A': 1, 'B': 3, 'E': 1, 'Q': 10, 'X': 8},
		Joker:              2,
	}
	for percent, want := range map[int]string{50: "AABBE*", 100: "AAAABBBEQX**", 200: "AAAAAAAABBBBBBEEQQXX****"} {
		bag, err := NewScaledBag(&lang, percent)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, tile := range *bag {
			if tile.IsJoker {
				got += "*"
			} else {
				got += string(tile.Letter)
			}
		}
		if got != want {
			t.Errorf("%d percent: got %s, want %s", percent, got, want)
		}
	}
	if _, err := NewScaledBag(&lang, 0); err == nil {
		t.Error("expected an error for an empty bag")
	}
}
