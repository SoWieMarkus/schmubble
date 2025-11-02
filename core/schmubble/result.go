package schmubble

type SchmubbleResult struct {
	Winner []Player
	Score  int
}

func (r SchmubbleResult) IsDraw() bool {
	return len(r.Winner) > 1
}
