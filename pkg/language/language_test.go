package language

import (
	"testing"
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
		Code: EN,
		Trie: &trie,
		Alphabet: []rune{
			'A', 'B', 'C', 'D', 'E', 'Ö', 'Ü', 'Ä',
		},
		LetterScores: map[rune]int{
			'A': 1,
			'B': 1,
			'C': 1,
			'D': 1,
			'E': 1,
			'Ö': 1,
			'Ü': 1,
			'Ä': 1,
		},
		LetterDistribution: map[rune]int{
			'A': 1,
			'B': 1,
			'C': 1,
			'D': 1,
			'E': 1,
			'Ö': 1,
			'Ü': 1,
			'Ä': 1,
		},
		Joker: 2,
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
