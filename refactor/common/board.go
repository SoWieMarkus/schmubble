package common

type SchmubbleBoard struct {
	Cells [][]Cell
}

func Default() SchmubbleBoard {

}

func FromString(boardRepresentation string) SchmubbleBoard {

}

func (board *SchmubbleBoard) Width() int {
	if board == nil || len(board.Cells) == 0 {
		return 0
	}
	return len(board.Cells[0])
}

func (board *SchmubbleBoard) Height() int {
	if board == nil {
		return 0
	}
	return len(board.Cells)
}
