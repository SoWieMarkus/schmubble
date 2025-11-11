package tiles

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/SoWieMarkus/schmubble/pkg/language"
)

func EncodeTiles(tiles []Tile) string {
	encodedTiles := []string{}
	for _, tile := range tiles {
		encodedTiles = append(encodedTiles, tile.Encode())
	}
	return strings.Join(encodedTiles, "|")
}

func DecodeTiles(data string) ([]Tile, error) {
	tiles := []Tile{}
	if data == "" {
		return tiles, nil
	}

	encodedTiles := strings.SplitSeq(data, "|")
	for encodedTile := range encodedTiles {
		var tile Tile
		if err := tile.Decode(encodedTile); err != nil {
			return nil, fmt.Errorf("failed to decode tile: %v", err)
		}
		tiles = append(tiles, tile)
	}
	return tiles, nil
}

const JokerTileLetter = '*'

// Represents a tile in the game
type Tile struct {
	// The letter on the tile, e.g., 'A', 'B', etc. For a joker tile, this can be a placeholder like '*'.
	Letter rune `json:"letter" validate:"required"`
	// The score value of the tile.
	Score int `json:"score" validate:"min=0,required"`
	// Indicates if the tile is a joker tile.
	IsJoker bool `json:"isJoker" validate:"required"`
}

// Create a new Tile
func NewTile(letter rune, score int) Tile {
	return Tile{Letter: letter, Score: score, IsJoker: false}
}

// Get a new Joker tile
func Joker() Tile {
	return Tile{Letter: JokerTileLetter, Score: 0, IsJoker: true}
}

// Create a deep copy of the tile
func (t Tile) DeepCopy() Tile {
	return Tile{
		Letter:  t.Letter,
		Score:   t.Score,
		IsJoker: t.IsJoker,
	}
}

func (t Tile) Encode() string {
	if t.IsJoker {
		return fmt.Sprintf("%v_%d_%v", string(t.Letter), t.Score, string(JokerTileLetter))
	}
	return fmt.Sprintf("%v_%d", string(t.Letter), t.Score)
}

func (t *Tile) Decode(encoded string) error {
	parts := strings.Split(encoded, "_")
	// Length 2: normal tile, Length 3: joker tile
	if len(parts) < 2 || len(parts) > 3 {
		return fmt.Errorf("invalid tile encoding")
	}
	runes := []rune(parts[0])
	if len(runes) != 1 {
		return fmt.Errorf("invalid tile letter encoding")
	}
	letter := runes[0]
	score, err := strconv.Atoi(parts[1])
	if err != nil {
		// Handle error
		return fmt.Errorf("invalid tile encoding: %v", err)
	}

	isJoker := false
	if len(parts) == 3 {
		joker := parts[2]
		if joker != string(JokerTileLetter) {
			return fmt.Errorf("invalid joker tile encoding: %v", err)
		}
		isJoker = true
	}
	t.Letter = letter
	t.Score = score
	t.IsJoker = isJoker
	return nil
}

func (t Tile) MarshalJSON() ([]byte, error) {
	type Alias Tile
	return json.Marshal(&struct {
		Letter  string `json:"letter"`
		Score   int    `json:"score"`
		IsJoker bool   `json:"isJoker"`
	}{
		Letter:  string(t.Letter),
		Score:   t.Score,
		IsJoker: t.IsJoker,
	})
}

func (t *Tile) UnmarshalJSON(data []byte) error {
	aux := &struct {
		Letter  string `json:"letter"`
		Score   int    `json:"score"`
		IsJoker bool   `json:"isJoker"`
	}{}

	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}

	runes := []rune(aux.Letter)
	if len(runes) != 1 {
		return fmt.Errorf("invalid letter: must be single character, got %q", aux.Letter)
	}

	t.Letter = runes[0]
	t.Score = aux.Score
	t.IsJoker = aux.IsJoker

	return nil
}

func GetPossibleJokerTiles(language *language.Language) []Tile {
	tiles := []Tile{}
	for _, letter := range language.Alphabet {
		jokerTile := Joker()
		jokerTile.Letter = letter
		tiles = append(tiles, jokerTile)
	}
	return tiles
}
