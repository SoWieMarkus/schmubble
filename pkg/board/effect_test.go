package board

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
			Effect:         DoubleLetterEffect,
			ExpectedEffect: Effect{Type: EffectTypeDoubleLetter, CharacterMultiplier: 2, WordMultiplier: 1},
		},
		{
			Name:           "TripleLetterEffect",
			Effect:         TripleLetterEffect,
			ExpectedEffect: Effect{Type: EffectTypeTripleLetter, CharacterMultiplier: 3, WordMultiplier: 1},
		},
		{
			Name:           "DoubleWordEffect",
			Effect:         DoubleWordEffect,
			ExpectedEffect: Effect{Type: EffectTypeDoubleWord, CharacterMultiplier: 1, WordMultiplier: 2},
		},
		{
			Name:           "TripleWordEffect",
			Effect:         TripleWordEffect,
			ExpectedEffect: Effect{Type: EffectTypeTripleWord, CharacterMultiplier: 1, WordMultiplier: 3},
		},
		{
			Name:           "StartEffect",
			Effect:         StartEffect,
			ExpectedEffect: Effect{Type: EffectTypeStart, CharacterMultiplier: 1, WordMultiplier: 2},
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
			Code:           EffectCodeEmpty,
			ExpectedEffect: nil,
			ExpectError:    false,
		},
		{
			Name:           "Start effect code",
			Code:           EffectCodeStart,
			ExpectedEffect: &StartEffect,
			ExpectError:    false,
		},
		{
			Name:           "Double letter effect code",
			Code:           EffectCodeDoubleLetter,
			ExpectedEffect: &DoubleLetterEffect,
			ExpectError:    false,
		},
		{
			Name:           "Triple letter effect code",
			Code:           EffectCodeTripleLetter,
			ExpectedEffect: &TripleLetterEffect,
			ExpectError:    false,
		},
		{
			Name:           "Double word effect code",
			Code:           EffectCodeDoubleWord,
			ExpectedEffect: &DoubleWordEffect,
			ExpectError:    false,
		},
		{
			Name:           "Triple word effect code",
			Code:           EffectCodeTripleWord,
			ExpectedEffect: &TripleWordEffect,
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

func Test_CodeFromEffect(t *testing.T) {
	tests := []struct {
		Name     string
		Effect   *Effect
		Expected rune
	}{
		{"StartEffect", &StartEffect, EffectCodeStart},
		{"DoubleLetterEffect", &DoubleLetterEffect, EffectCodeDoubleLetter},
		{"TripleLetterEffect", &TripleLetterEffect, EffectCodeTripleLetter},
		{"DoubleWordEffect", &DoubleWordEffect, EffectCodeDoubleWord},
		{"TripleWordEffect", &TripleWordEffect, EffectCodeTripleWord},
		{"NilEffect", nil, EffectCodeEmpty},
		{"UnknownEffect", &Effect{Type: EffectType(999), CharacterMultiplier: 1, WordMultiplier: 1}, '?'},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			code := CodeFromEffect(tt.Effect)
			if code != tt.Expected {
				t.Errorf("CodeFromEffect(%v) = %q; want %q", tt.Effect, code, tt.Expected)
			}
		})
	}
}
