package bots

import "testing"

func Test_GetAllBots(t *testing.T) {
	// Check if all the bots can be retrieved without error
	bots, err := GetAllBots()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expectedLength := 1
	if len(bots) != expectedLength {
		t.Errorf("Expected %d bot(s), got %d", expectedLength, len(bots))
	}
}
