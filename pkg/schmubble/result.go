package schmubble

type Result struct {
	Winner []Player
	Score  int
}

func (r Result) IsDraw() bool {
	return len(r.Winner) > 1
}
