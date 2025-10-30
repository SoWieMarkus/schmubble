package board

type WordCell struct {
	Coordinate Coordinate `json:"coordinate"`
	Tile       Tile       `json:"tile"`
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

type Word struct {
	Cells []WordCell
}

func (w Word) Score() int {
	score := 0

	wordMultiplier := 1

	for _, cell := range w.Cells {
		characterMultiplier := 1

		if !cell.Locked && cell.Effect != nil {
			characterMultiplier = cell.Effect.CharacterMultiplier
			wordMultiplier *= cell.Effect.WordMultiplier
		}

		score += cell.Tile.Score * characterMultiplier
	}
	return score * wordMultiplier
}

func (w Word) String() string {
	runes := make([]rune, len(w.Cells))
	for i, cell := range w.Cells {
		runes[i] = cell.Tile.Letter
	}
	return string(runes)
}
