package dictionary

import (
	_ "embed"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/game"
)

type LanguageCode string

const (
	LanguageCodeEN LanguageCode = "en"
	LanguageCodeDE LanguageCode = "de"
)

type Language struct {
	// Unique code identifying the language, e.g., "en" for English
	code LanguageCode
	// The set of letters used in the language
	alphabet []rune
	// Points assigned to each letter of the alphabet
	letterScores map[rune]int
	// Default distribution of letters in the game
	letterDistribution map[rune]int
	// Number of blank tiles (jokers) in the game
	joker int
	// Trie data structure for efficient word lookup in the language
	trie *Trie
}

func (l *Language) HasWord(word string) bool {
	return l.trie.HasWord(word)
}

func (l *Language) HasPrefix(word string) bool {
	return l.trie.HasPrefix(word)
}

// Generate a bag of tiles based on the language's letter distribution and joker count
func (l *Language) GetBag() *game.Bag {
	bag := []board.Tile{}
	for letter, count := range l.letterDistribution {
		score, exists := l.letterScores[letter]
		if !exists {
			score = 0
		}
		for range count {
			bag = append(bag, board.Tile{Letter: letter, Score: score})
		}
	}
	for i := 0; i < l.joker; i++ {
		bag = append(bag, board.Tile{Letter: ' ', Score: 0})
	}
	return game.NewBag(bag)
}

//go:embed dictionaries/en.dict
var englishDictionary string

//go:embed dictionaries/de.dict
var germanDictionary string

var Languages = map[LanguageCode]Language{}

func init() {
	// Initialize english language
	englishTrie, err := Import(englishDictionary)
	if err != nil {
		panic(err)
	}

	Languages[LanguageCodeEN] = Language{
		code:     LanguageCodeEN,
		alphabet: []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ"),
		letterScores: map[rune]int{
			'A': 1, 'B': 3, 'C': 3, 'D': 2, 'E': 1,
			'F': 4, 'G': 2, 'H': 4, 'I': 1, 'J': 8,
			'K': 5, 'L': 1, 'M': 3, 'N': 1, 'O': 1,
			'P': 3, 'Q': 10, 'R': 1, 'S': 1, 'T': 1,
			'U': 1, 'V': 4, 'W': 4, 'X': 8, 'Y': 4,
			'Z': 10,
		},
		letterDistribution: map[rune]int{
			'A': 9, 'B': 2, 'C': 2, 'D': 4, 'E': 12,
			'F': 2, 'G': 3, 'H': 2, 'I': 9, 'J': 1,
			'K': 1, 'L': 4, 'M': 2, 'N': 6, 'O': 8,
			'P': 2, 'Q': 1, 'R': 6, 'S': 4, 'T': 6,
			'U': 4, 'V': 2, 'W': 2, 'X': 1, 'Y': 2,
			'Z': 1,
		},
		joker: 2,
		trie:  englishTrie,
	}

	// Initialize german language
	germanTrie, err := Import(germanDictionary)
	if err != nil {
		panic(err)
	}
	Languages[LanguageCodeDE] = Language{
		code:     LanguageCodeDE,
		alphabet: []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÜ"),
		letterScores: map[rune]int{
			'A': 1, 'B': 3, 'C': 4, 'D': 1, 'E': 1,
			'F': 4, 'G': 2, 'H': 2, 'I': 1, 'J': 6,
			'K': 4, 'L': 2, 'M': 3, 'N': 1, 'O': 2,
			'P': 4, 'Q': 10, 'R': 1, 'S': 1, 'T': 1,
			'U': 1, 'V': 6, 'W': 3, 'X': 8, 'Y': 10,
			'Z': 3, 'Ä': 6, 'Ö': 8, 'Ü': 6,
		},
		letterDistribution: map[rune]int{
			'A': 5, 'B': 2, 'C': 2, 'D': 4, 'E': 15,
			'F': 2, 'G': 3, 'H': 4, 'I': 6, 'J': 1,
			'K': 2, 'L': 3, 'M': 4, 'N': 9, 'O': 3,
			'P': 1, 'Q': 1, 'R': 6, 'S': 7, 'T': 6,
			'U': 6, 'V': 1, 'W': 1, 'X': 1, 'Y': 1,
			'Z': 1, 'Ä': 1, 'Ö': 1, 'Ü': 1,
		},
		joker: 2,
		trie:  germanTrie,
	}
}
