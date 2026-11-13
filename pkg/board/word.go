package board

import "github.com/SoWieMarkus/schmubble/pkg/tiles"

type WordCell struct {
	Coordinate Coordinate `json:"coordinate"`
	Tile       tiles.Tile `json:"tile"`
	Effect     *Effect    `json:"effect"`
	Locked     bool       `json:"locked"`
}

func NewWordCell(cell Cell, locked bool) WordCell {
	copiedCell := cell.DeepCopy()
	return WordCell{
		Coordinate: copiedCell.Coordinate,
		Tile:       *copiedCell.Tile,
		Effect:     copiedCell.Effect,
		Locked:     locked,
	}
}

const BingoBonus = 50
const BingoTileCount = 7

type Word []WordCell

func (w Word) Score() int {
	score := 0

	wordMultiplier := 1

	usedTiles := 0
	for _, cell := range w {
		characterMultiplier := 1

		if !cell.Locked && cell.Effect != nil {
			characterMultiplier = cell.Effect.CharacterMultiplier
			wordMultiplier *= cell.Effect.WordMultiplier
		}
		if !cell.Locked {
			usedTiles++
		}

		score += cell.Tile.Score * characterMultiplier
	}
	score *= wordMultiplier
	// The bingo bonus is added after the word multiplier has been applied.
	if usedTiles == BingoTileCount {
		score += BingoBonus
	}
	return score
}

func (w Word) String() string {
	runes := make([]rune, len(w))
	for i, cell := range w {
		runes[i] = cell.Tile.Letter
	}
	return string(runes)
}
