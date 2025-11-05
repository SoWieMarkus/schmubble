package schmubble

type MoveType string

const (
	MoveTypePlace    MoveType = "place"
	MoveTypeExchange MoveType = "exchange"
	MoveTypePass     MoveType = "pass"
	MoveTypeForfeit  MoveType = "forfeit"
)

type Move interface {
	GetType() MoveType
	GetPayload() string
	GetTurnNumber() int
	SetTurnNumber(turnNumber int)
}

type move struct {
	moveType   MoveType
	payload    string
	turnNumber int
}

func (m move) GetType() MoveType {
	return m.moveType
}

func (m move) GetPayload() string {
	return m.payload
}

func (m *move) SetTurnNumber(turnNumber int) {
	m.turnNumber = turnNumber
}

func (m move) GetTurnNumber() int {
	return m.turnNumber
}
