package dictionary

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/core/board"
)

func createMockLanguage() Language {
	words := []string{"AB", "ABC", "ABC", "ABCDE"}
	trie := NewTrie()
	for _, word := range words {
		if err := trie.Insert(word); err != nil {
			panic(err)
		}
	}

	return Language{
		code: LanguageCodeEN,
		trie: &trie,
		alphabet: []rune{
			'A', 'B', 'C', 'D', 'E',
		},
		letterScores: map[rune]int{
			'A': 1,
			'B': 1,
			'C': 1,
			'D': 1,
			'E': 1,
		},
		letterDistribution: map[rune]int{
			'A': 1,
			'B': 1,
			'C': 1,
			'D': 1,
			'E': 1,
		},
		joker: 2,
	}

}

func TestLanguages(t *testing.T) {
	tests := []struct {
		name           string
		code           LanguageCode
		expectedLetter map[rune]struct{ score, distribution int }
	}{
		{
			name: "English",
			code: LanguageCodeEN,
			expectedLetter: map[rune]struct{ score, distribution int }{
				'A': {score: 1, distribution: 9},
				'B': {score: 3, distribution: 2},
				'C': {score: 3, distribution: 2},
				'D': {score: 2, distribution: 4},
				'E': {score: 1, distribution: 12},
				'F': {score: 4, distribution: 2},
				'G': {score: 2, distribution: 3},
				'H': {score: 4, distribution: 2},
				'I': {score: 1, distribution: 9},
				'J': {score: 8, distribution: 1},
				'K': {score: 5, distribution: 1},
				'L': {score: 1, distribution: 4},
				'M': {score: 3, distribution: 2},
				'N': {score: 1, distribution: 6},
				'O': {score: 1, distribution: 8},
				'P': {score: 3, distribution: 2},
				'Q': {score: 10, distribution: 1},
				'R': {score: 1, distribution: 6},
				'S': {score: 1, distribution: 4},
				'T': {score: 1, distribution: 6},
				'U': {score: 1, distribution: 4},
				'V': {score: 4, distribution: 2},
				'W': {score: 4, distribution: 2},
				'X': {score: 8, distribution: 1},
				'Y': {score: 4, distribution: 2},
				'Z': {score: 10, distribution: 1},
			},
		},
		{
			name: "German",
			code: LanguageCodeDE,
			expectedLetter: map[rune]struct{ score, distribution int }{
				'A': {score: 1, distribution: 5},
				'B': {score: 3, distribution: 2},
				'C': {score: 4, distribution: 2},
				'D': {score: 1, distribution: 4},
				'E': {score: 1, distribution: 15},
				'F': {score: 4, distribution: 2},
				'G': {score: 2, distribution: 3},
				'H': {score: 2, distribution: 4},
				'I': {score: 1, distribution: 6},
				'J': {score: 6, distribution: 1},
				'K': {score: 4, distribution: 2},
				'L': {score: 2, distribution: 3},
				'M': {score: 3, distribution: 4},
				'N': {score: 1, distribution: 9},
				'O': {score: 2, distribution: 3},
				'P': {score: 4, distribution: 1},
				'Q': {score: 10, distribution: 1},
				'R': {score: 1, distribution: 6},
				'S': {score: 1, distribution: 7},
				'T': {score: 1, distribution: 6},
				'U': {score: 1, distribution: 6},
				'V': {score: 6, distribution: 1},
				'W': {score: 3, distribution: 1},
				'X': {score: 8, distribution: 1},
				'Y': {score: 10, distribution: 1},
				'Z': {score: 3, distribution: 1},
				'Ä': {score: 6, distribution: 1},
				'Ö': {score: 8, distribution: 1},
				'Ü': {score: 6, distribution: 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			language, exists := Languages[tt.code]
			if !exists {
				t.Fatalf("Language with code %s not found", tt.code)
			}

			if len(language.alphabet) != len(tt.expectedLetter) {
				t.Errorf("Expected alphabet length %d, got %d", len(tt.expectedLetter), len(language.alphabet))
			}

			for idx, letter := range language.alphabet {
				defaultScore, exists := language.letterScores[letter]
				if !exists {
					t.Errorf("Letter %c at index %d not found in DefaultPoints", letter, idx)
				}
				if defaultScore < 0 {
					t.Errorf("Letter %c has invalid score %d", letter, defaultScore)
				}

				defaultDistribution, exists := language.letterDistribution[letter]
				if !exists {
					t.Errorf("Letter %c at index %d not found in LetterDistribution", letter, idx)
				}

				expected, exists := tt.expectedLetter[letter]
				if !exists {
					t.Errorf("Letter %c at index %d not found in expectedLetters", letter, idx)
					continue
				}
				if defaultScore != expected.score {
					t.Errorf("Letter %c has score %d; want %d", letter, defaultScore, expected.score)
				}
				if defaultDistribution != expected.distribution {
					t.Errorf("Letter %c has distribution %d; want %d", letter, defaultDistribution, expected.distribution)
				}
			}
			if len(tt.expectedLetter) != len(language.alphabet) {
				t.Errorf("Expected %d letters in expectedLetter, got %d", len(language.alphabet), len(tt.expectedLetter))
			}

			bag := language.GetBag()
			for letter, expected := range tt.expectedLetter {
				count := 0
				for _, tile := range bag.Tiles {
					if tile.Letter != letter {
						continue
					}
					count++
					if tile.Score != expected.score {
						t.Errorf("Tile %c has score %d; want %d", letter, tile.Score, expected.score)
					}
				}
			}
			for i := 0; i < language.joker; i++ {
				count := 0
				for _, tile := range bag.Tiles {
					if !tile.IsJoker {
						continue
					}
					count++
					if tile.Score != 0 {
						t.Errorf("Joker tile has score %d; want 0", tile.Score)
					}
					if tile.Letter != board.JokerTileLetter {
						t.Errorf("Joker tile has letter %c; want ' '", tile.Letter)
					}
				}
			}
		})
	}
}

func TestLanguage_HasWord(t *testing.T) {
	language := createMockLanguage()
	tests := []struct {
		Name     string
		word     string
		expected bool
	}{
		{"existing word 'AB'", "AB", true},
		{"existing word 'ABC'", "ABC", true},
		{"existing word 'ABCDE'", "ABCDE", true},
		{"non-existing word 'A' (but prefix)", "A", false},
		{"non-existing word 'ABCD' (but prefix)", "ABCD", false},
		{"different casing 'ab'", "ab", false},
	}

	for _, test := range tests {
		result := language.HasWord(test.word)
		if result != test.expected {
			t.Errorf("HasWord(%q) = %v; want %v", test.word, result, test.expected)
		}
	}
}

func TestLanguage_HasPrefix(t *testing.T) {
	language := createMockLanguage()
	tests := []struct {
		Name     string
		prefix   string
		expected bool
	}{
		{"existing prefix 'A'", "A", true},
		{"existing prefix 'AB'", "AB", true},
		{"existing prefix 'ABC'", "ABC", true},
		{"existing prefix 'ABCD'", "ABCD", true},
		{"non-existing prefix 'B'", "B", false},
	}

	for _, test := range tests {
		result := language.HasPrefix(test.prefix)
		if result != test.expected {
			t.Errorf("HasPrefix(%q) = %v; want %v", test.prefix, result, test.expected)
		}
	}
}
