package language

type Code string

const (
	EN Code = "en"
	DE Code = "de"
)

type Language struct {
	// Unique code identifying the language, e.g., "en" for English
	Code Code `json:"code"`
	// The set of letters used in the language
	Alphabet []rune `json:"alphabet"`
	// Points assigned to each letter of the alphabet
	LetterScores map[rune]int `json:"letter_scores"`
	// Default distribution of letters in the game
	LetterDistribution map[rune]int `json:"letter_distribution"`
	// Number of blank tiles (jokers) in the game
	Joker int `json:"joker"`
	// Dictionary of all valid words, stored as a DAWG for compact and fast lookup
	Dictionary *DAWG `json:"-"` // Don't serialize the dictionary
	// Content id of the encoded dictionary (see content.ID). Empty when the
	// language was not loaded from an encoded dictionary.
	DictionaryID string `json:"-"`
}

func (l *Language) HasWord(word string) bool {
	return l.Dictionary.HasWord(word)
}

func (l *Language) HasPrefix(word string) bool {
	return l.Dictionary.HasPrefix(word)
}
