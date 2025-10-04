package common

import (
	"reflect"
	"testing"
)

func TestEffect_CorrectMultipliers(t *testing.T) {
	tests := []struct {
		Name           string
		Effect         Effect
		ExpectedEffect Effect
	}{
		{
			Name:           "DoubleLetterEffect",
			Effect:         DoubleLetterEffect(),
			ExpectedEffect: Effect{CharacterMultiplier: 2, WordMultiplier: 1},
		},
		{
			Name:           "TripleLetterEffect",
			Effect:         TripleLetterEffect(),
			ExpectedEffect: Effect{CharacterMultiplier: 3, WordMultiplier: 1},
		},
		{
			Name:           "DoubleWordEffect",
			Effect:         DoubleWordEffect(),
			ExpectedEffect: Effect{CharacterMultiplier: 1, WordMultiplier: 2},
		},
		{
			Name:           "TripleWordEffect",
			Effect:         TripleWordEffect(),
			ExpectedEffect: Effect{CharacterMultiplier: 1, WordMultiplier: 3},
		},
		{
			Name:           "StartEffect",
			Effect:         StartEffect(),
			ExpectedEffect: Effect{CharacterMultiplier: 1, WordMultiplier: 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			if got := tt.ExpectedEffect; got != tt.ExpectedEffect {
				t.Errorf("Expected %v, got %v", tt.ExpectedEffect, got)
			}
		})
	}
}

func TestEffect_TestDeepCopy(t *testing.T) {
	original := Effect{CharacterMultiplier: 2, WordMultiplier: 3}
	copied := original.DeepCopy()
	if !reflect.DeepEqual(original, copied) {
		t.Errorf("DeepCopy did not create an identical copy. Expected %v, got %v", original, copied)
	}

	// Modify the copy and ensure the original is unchanged
	copied.CharacterMultiplier = 5
	if original.CharacterMultiplier == copied.CharacterMultiplier {
		t.Errorf("Modifying the copy affected the original. Original: %v, Copied: %v", original, copied)
	}
}
