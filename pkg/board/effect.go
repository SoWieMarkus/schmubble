package board

import "fmt"

const (
	EffectCodeEmpty        = '.'
	EffectCodeStart        = 'S'
	EffectCodeDoubleLetter = '1'
	EffectCodeTripleLetter = '2'
	EffectCodeDoubleWord   = '3'
	EffectCodeTripleWord   = '4'
)

type EffectType int

const (
	EffectTypeNone EffectType = iota
	EffectTypeStart
	EffectTypeDoubleLetter
	EffectTypeTripleLetter
	EffectTypeDoubleWord
	EffectTypeTripleWord
)

// Represents an effect on a cell that modifies scoring
type Effect struct {
	Type                EffectType `json:"type"`
	CharacterMultiplier int        `json:"character_multiplier"`
	WordMultiplier      int        `json:"word_multiplier"`
}

// DeepCopy creates a deep copy of the Effect struct.
func (e Effect) DeepCopy() Effect {
	return Effect{
		Type:                e.Type,
		CharacterMultiplier: e.CharacterMultiplier,
		WordMultiplier:      e.WordMultiplier,
	}
}

var DoubleLetterEffect = Effect{Type: EffectTypeDoubleLetter, CharacterMultiplier: 2, WordMultiplier: 1}
var TripleLetterEffect = Effect{Type: EffectTypeTripleLetter, CharacterMultiplier: 3, WordMultiplier: 1}
var DoubleWordEffect = Effect{Type: EffectTypeDoubleWord, CharacterMultiplier: 1, WordMultiplier: 2}
var TripleWordEffect = Effect{Type: EffectTypeTripleWord, CharacterMultiplier: 1, WordMultiplier: 3}
var StartEffect = Effect{Type: EffectTypeStart, CharacterMultiplier: 1, WordMultiplier: 2}

func EffectFromCode(code rune) (*Effect, error) {
	switch code {
	case EffectCodeEmpty:
		return nil, nil
	case EffectCodeStart:
		effect := StartEffect
		return &effect, nil
	case EffectCodeDoubleLetter:
		effect := DoubleLetterEffect
		return &effect, nil
	case EffectCodeTripleLetter:
		effect := TripleLetterEffect
		return &effect, nil
	case EffectCodeDoubleWord:
		effect := DoubleWordEffect
		return &effect, nil
	case EffectCodeTripleWord:
		effect := TripleWordEffect
		return &effect, nil
	default:
		return nil, fmt.Errorf("unknown effect code: %v", code)
	}
}

func CodeFromEffect(effect *Effect) rune {
	if effect == nil {
		return EffectCodeEmpty
	}
	switch effect.Type {
	case EffectTypeStart:
		return EffectCodeStart
	case EffectTypeDoubleLetter:
		return EffectCodeDoubleLetter
	case EffectTypeTripleLetter:
		return EffectCodeTripleLetter
	case EffectTypeDoubleWord:
		return EffectCodeDoubleWord
	case EffectTypeTripleWord:
		return EffectCodeTripleWord
	default:
		return '?'
	}
}
