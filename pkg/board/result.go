package board

type Result struct {
	MainWord      Word   `json:"main_word"`
	AdjacentWords []Word `json:"adjacent_words"`
	Score         int    `json:"score"`
}

func NewResult(mainWord Word, adjacentWords []Word) *Result {
	score := mainWord.Score()
	for _, w := range adjacentWords {
		score += w.Score()
	}

	return &Result{
		MainWord:      mainWord,
		AdjacentWords: adjacentWords,
		Score:         score,
	}
}
