package dictionary

import (
	_ "embed"
	"errors"

	"github.com/SoWieMarkus/schmubble/core/board"
)

var ErrLanguageNotFound = errors.New("language not found")

type LanguageCode string

const (
	LanguageCodeEN LanguageCode = "en"
	LanguageCodeDE LanguageCode = "de"
)

type Language struct {
	// Unique code identifying the language, e.g., "en" for English
	Code LanguageCode
	// The set of letters used in the language
	Alphabet []rune
	// Points assigned to each letter of the alphabet
	LetterScores map[rune]int
	// Default distribution of letters in the game
	LetterDistribution map[rune]int
	// Number of blank tiles (jokers) in the game
	Joker int
	// Trie data structure for efficient word lookup in the language
	trie *Trie
}

func (l *Language) HasWord(word string) bool {
	return l.trie.HasWord(word)
}

func (l *Language) HasPrefix(word string) bool {
	return l.trie.HasPrefix(word)
}

func (l *Language) GetPossibleJokerTiles() []board.Tile {
	tiles := []board.Tile{}
	for _, letter := range l.Alphabet {
		jokerTile := board.Joker()
		jokerTile.Letter = letter
		tiles = append(tiles, jokerTile)
	}
	return tiles
}

//go:embed dictionaries/en.dict
var englishDictionary string

//go:embed dictionaries/de.dict
var germanDictionary string

type LanguageRepository interface {
	GetLanguage(code LanguageCode) (*Language, error)
}

type InMemoryLanguageRepository struct {
	languages map[LanguageCode]*Language
}

func NewInMemoryLanguageRepository() *InMemoryLanguageRepository {
	languages := make(map[LanguageCode]*Language)

	// Initialize english language
	englishTrie, err := Import(englishDictionary)
	if err != nil {
		panic(err)
	}

	languages[LanguageCodeEN] = &Language{
		Code:     LanguageCodeEN,
		Alphabet: []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ"),
		LetterScores: map[rune]int{
			'A': 1, 'B': 3, 'C': 3, 'D': 2, 'E': 1,
			'F': 4, 'G': 2, 'H': 4, 'I': 1, 'J': 8,
			'K': 5, 'L': 1, 'M': 3, 'N': 1, 'O': 1,
			'P': 3, 'Q': 10, 'R': 1, 'S': 1, 'T': 1,
			'U': 1, 'V': 4, 'W': 4, 'X': 8, 'Y': 4,
			'Z': 10,
		},
		LetterDistribution: map[rune]int{
			'A': 9, 'B': 2, 'C': 2, 'D': 4, 'E': 12,
			'F': 2, 'G': 3, 'H': 2, 'I': 9, 'J': 1,
			'K': 1, 'L': 4, 'M': 2, 'N': 6, 'O': 8,
			'P': 2, 'Q': 1, 'R': 6, 'S': 4, 'T': 6,
			'U': 4, 'V': 2, 'W': 2, 'X': 1, 'Y': 2,
			'Z': 1,
		},
		Joker: 2,
		trie:  englishTrie,
	}

	// Initialize german language
	germanTrie, err := Import(germanDictionary)
	if err != nil {
		panic(err)
	}

	languages[LanguageCodeDE] = &Language{
		Code:     LanguageCodeDE,
		Alphabet: []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÜ"),
		LetterScores: map[rune]int{
			'A': 1, 'B': 3, 'C': 4, 'D': 1, 'E': 1,
			'F': 4, 'G': 2, 'H': 2, 'I': 1, 'J': 6,
			'K': 4, 'L': 2, 'M': 3, 'N': 1, 'O': 2,
			'P': 4, 'Q': 10, 'R': 1, 'S': 1, 'T': 1,
			'U': 1, 'V': 6, 'W': 3, 'X': 8, 'Y': 10,
			'Z': 3, 'Ä': 6, 'Ö': 8, 'Ü': 6,
		},
		LetterDistribution: map[rune]int{
			'A': 5, 'B': 2, 'C': 2, 'D': 4, 'E': 15,
			'F': 2, 'G': 3, 'H': 4, 'I': 6, 'J': 1,
			'K': 2, 'L': 3, 'M': 4, 'N': 9, 'O': 3,
			'P': 1, 'Q': 1, 'R': 6, 'S': 7, 'T': 6,
			'U': 6, 'V': 1, 'W': 1, 'X': 1, 'Y': 1,
			'Z': 1, 'Ä': 1, 'Ö': 1, 'Ü': 1,
		},
		Joker: 2,
		trie:  germanTrie,
	}

	return &InMemoryLanguageRepository{
		languages: languages,
	}
}

func (r *InMemoryLanguageRepository) GetLanguage(code LanguageCode) (*Language, error) {
	lang, exists := r.languages[code]
	if !exists {
		return nil, ErrLanguageNotFound
	}
	return lang, nil
}
