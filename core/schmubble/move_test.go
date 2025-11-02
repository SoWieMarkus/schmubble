package schmubble

import "testing"

func TestMove_GetType(t *testing.T) {
	move := &move{moveType: MoveTypePlace}
	if got := move.GetType(); got != MoveTypePlace {
		t.Errorf("Move.GetType() = %v, want %v", got, MoveTypePlace)
	}
}

func TestMove_GetPayload(t *testing.T) {
	move := &move{payload: "test_payload"}
	if got := move.GetPayload(); got != "test_payload" {
		t.Errorf("Move.GetPayload() = %v, want %v", got, "test_payload")
	}
}

func TestMove_SetTurnNumber_GetTurnNumber(t *testing.T) {
	move := &move{}
	turnNumber := 5
	move.SetTurnNumber(turnNumber)
	if got := move.GetTurnNumber(); got != turnNumber {
		t.Errorf("Move.GetTurnNumber() = %v, want %v", got, turnNumber)
	}
}
