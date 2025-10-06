package game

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
			if !reflect.DeepEqual(tt.Effect, tt.ExpectedEffect) {
				t.Errorf("Expected %v, got %v", tt.ExpectedEffect, tt.Effect)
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

func TestEffect_EffectFromCode(t *testing.T) {
	tests := []struct {
		Name           string
		Code           rune
		ExpectedEffect *Effect
		ExpectError    bool
	}{
		{
			Name:           "Empty effect code",
			Code:           EmptyEffectCode,
			ExpectedEffect: nil,
			ExpectError:    false,
		},
		{
			Name:           "Start effect code",
			Code:           StartEffectCode,
			ExpectedEffect: &Effect{CharacterMultiplier: 1, WordMultiplier: 2},
			ExpectError:    false,
		},
		{
			Name:           "Double letter effect code",
			Code:           DoubleLetterEffectCode,
			ExpectedEffect: &Effect{CharacterMultiplier: 2, WordMultiplier: 1},
			ExpectError:    false,
		},
		{
			Name:           "Triple letter effect code",
			Code:           TripleLetterEffectCode,
			ExpectedEffect: &Effect{CharacterMultiplier: 3, WordMultiplier: 1},
			ExpectError:    false,
		},
		{
			Name:           "Double word effect code",
			Code:           DoubleWordEffectCode,
			ExpectedEffect: &Effect{CharacterMultiplier: 1, WordMultiplier: 2},
			ExpectError:    false,
		},
		{
			Name:           "Triple word effect code",
			Code:           TripleWordEffectCode,
			ExpectedEffect: &Effect{CharacterMultiplier: 1, WordMultiplier: 3},
			ExpectError:    false,
		},
		{
			Name:           "Invalid code",
			Code:           'i',
			ExpectedEffect: nil,
			ExpectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			effect, err := EffectFromCode(tt.Code)
			if (err != nil) != tt.ExpectError {
				t.Errorf("EffectFromCode(%q) error = %v, expect error %v", tt.Code, err, tt.ExpectError)
				return
			}
			if !reflect.DeepEqual(effect, tt.ExpectedEffect) {
				t.Errorf("EffectFromCode(%q) = %v, expect %v", tt.Code, effect, tt.ExpectedEffect)
			}
		})
	}
}
