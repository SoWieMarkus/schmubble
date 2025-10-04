package common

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
