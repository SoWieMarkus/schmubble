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
	// Trie data structure for efficient word lookup in the language
	Trie *Trie `json:"-"` // Don't serialize trie
}

func (l *Language) HasWord(word string) bool {
	return l.Trie.HasWord(word)
}

func (l *Language) HasPrefix(word string) bool {
	return l.Trie.HasPrefix(word)
}
