package game

import "fmt"

const (
	EmptyEffectCode        = '.'
	StartEffectCode        = 'S'
	DoubleLetterEffectCode = '1'
	TripleLetterEffectCode = '2'
	DoubleWordEffectCode   = '3'
	TripleWordEffectCode   = '4'
)

// Represents an effect on a cell that modifies scoring
type Effect struct {
	CharacterMultiplier int
	WordMultiplier      int
}

// DeepCopy creates a deep copy of the Effect struct.
func (e Effect) DeepCopy() Effect {
	return Effect{
		CharacterMultiplier: e.CharacterMultiplier,
		WordMultiplier:      e.WordMultiplier,
	}
}

func DoubleLetterEffect() Effect {
	return Effect{CharacterMultiplier: 2, WordMultiplier: 1}
}

func TripleLetterEffect() Effect {
	return Effect{CharacterMultiplier: 3, WordMultiplier: 1}
}

func DoubleWordEffect() Effect {
	return Effect{CharacterMultiplier: 1, WordMultiplier: 2}
}

func TripleWordEffect() Effect {
	return Effect{CharacterMultiplier: 1, WordMultiplier: 3}
}

func StartEffect() Effect {
	return Effect{CharacterMultiplier: 1, WordMultiplier: 2}
}

func EffectFromCode(code rune) (*Effect, error) {
	switch code {
	case EmptyEffectCode:
		return nil, nil
	case StartEffectCode:
		effect := StartEffect()
		return &effect, nil
	case DoubleLetterEffectCode:
		effect := DoubleLetterEffect()
		return &effect, nil
	case TripleLetterEffectCode:
		effect := TripleLetterEffect()
		return &effect, nil
	case DoubleWordEffectCode:
		effect := DoubleWordEffect()
		return &effect, nil
	case TripleWordEffectCode:
		effect := TripleWordEffect()
		return &effect, nil
	default:
		return nil, fmt.Errorf("unknown effect code: %v", code)
	}
}
