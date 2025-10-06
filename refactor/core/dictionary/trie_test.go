package dictionary

import (
	"reflect"
	"testing"
)

func TestTrie_NewTries(t *testing.T) {
	trie := NewTrie()
	if len(trie.Root.Edges) != 0 {
		t.Errorf("Expected Root Edges to be initialized as an empty map")
	}
}

func TestHelper_getKeysOfMap(t *testing.T) {
	tests := []struct {
		Name     string
		Input    map[rune]*Node
		Expected []rune
	}{
		{
			Name:     "Empty map",
			Input:    map[rune]*Node{},
			Expected: []rune{},
		},
		{
			Name: "Single key map",
			Input: map[rune]*Node{
				'a': {},
			},
			Expected: []rune{'a'},
		},
		{
			Name: "Multiple keys map",
			Input: map[rune]*Node{
				'b': {},
				'a': {},
				'c': {},
			},
			Expected: []rune{'a', 'b', 'c'},
		},
	}

	for _, test := range tests {
		result := getKeysOfMap(test.Input)
		if !reflect.DeepEqual(result, test.Expected) {
			t.Errorf("getKeysOfMap(%v) = %v; want %v", test.Input, result, test.Expected)
		}
	}
}

func TestTrie_SearchFrom(t *testing.T) {
	trie := NewTrie()
	words := []string{"hello", "helium", "hero", "her"}
	for _, word := range words {
		err := trie.Insert(word)
		if err != nil {
			t.Errorf("Failed to insert word %q: %v", word, err)
		}
	}

	tests := []struct {
		Name      string
		StartNode *Node
		Word      string
		Expected  *Node
	}{
		{
			Name:      "find existing'he' from root",
			StartNode: &trie.Root,
			Word:      "he",
			Expected:  trie.Root.Edges['h'].Edges['e'],
		},
		{
			Name:      "find existing 'he' from 'h'",
			StartNode: trie.Root.Edges['h'],
			Word:      "e",
			Expected:  trie.Root.Edges['h'].Edges['e'],
		},
		{
			Name:      "find existing 'hero' from root",
			StartNode: &trie.Root,
			Word:      "hero",
			Expected:  trie.Root.Edges['h'].Edges['e'].Edges['r'].Edges['o'],
		},
		{
			Name:      "find existing 'her' from root",
			StartNode: &trie.Root,
			Word:      "her",
			Expected:  trie.Root.Edges['h'].Edges['e'].Edges['r'],
		},
		{
			Name:      "find existing 'hello' from root",
			StartNode: &trie.Root,
			Word:      "hello",
			Expected:  trie.Root.Edges['h'].Edges['e'].Edges['l'].Edges['l'].Edges['o'],
		},
		{
			Name:      "find non-existing 'unknown' from root",
			StartNode: &trie.Root,
			Word:      "unknown",
		},
		{
			Name:      "find non-existing 'x' from existing node 'h'",
			StartNode: trie.Root.Edges['h'],
			Word:      "x",
		},
	}
	for _, test := range tests {
		result := trie.SearchFrom(test.StartNode, test.Word)
		if !reflect.DeepEqual(result, test.Expected) {
			t.Errorf("SearchFrom(%v, %q) = %v; want %v", test.StartNode, test.Word, result, test.Expected)
		}
	}
}

func TestTrie_Search(t *testing.T) {
	trie := NewTrie()
	words := []string{"cat", "car", "cart", "dog"}
	for _, word := range words {
		err := trie.Insert(word)
		if err != nil {
			t.Errorf("Failed to insert word %q: %v", word, err)
		}
	}

	tests := []struct {
		Name     string
		Word     string
		Expected *Node
	}{
		{
			Name:     "find existing 'cat'",
			Word:     "cat",
			Expected: trie.Root.Edges['c'].Edges['a'].Edges['t'],
		},
		{
			Name:     "find existing 'car'",
			Word:     "car",
			Expected: trie.Root.Edges['c'].Edges['a'].Edges['r'],
		},
		{
			Name:     "find existing 'cart'",
			Word:     "cart",
			Expected: trie.Root.Edges['c'].Edges['a'].Edges['r'].Edges['t'],
		},
		{
			Name:     "find existing 'dog'",
			Word:     "dog",
			Expected: trie.Root.Edges['d'].Edges['o'].Edges['g'],
		},
		{
			Name: "find non-existing 'bat'",
			Word: "bat",
		},
		{
			Name:     "find existing 'do'",
			Word:     "do",
			Expected: trie.Root.Edges['d'].Edges['o'],
		},
	}

	for _, test := range tests {
		result := trie.Search(test.Word)
		if !reflect.DeepEqual(result, test.Expected) {
			t.Errorf("Search(%q) = %v; want %v", test.Word, result, test.Expected)
		}
	}
}

func TestTrie_HasPrefix(t *testing.T) {
	trie := NewTrie()
	words := []string{"apple", "app", "banana", "band"}
	for _, word := range words {
		err := trie.Insert(word)
		if err != nil {
			t.Errorf("Failed to insert word %q: %v", word, err)
		}
	}

	tests := []struct {
		Name     string
		prefix   string
		expected bool
	}{
		{"existing prefix 'app'", "app", true},
		{"existing prefix 'ban'", "ban", true},
		{"non-existing prefix 'bat'", "bat", false},
		{"non-existing prefix 'a'", "a", true},
		{"non-existing prefix 'banda'", "banda", false},
	}

	for _, test := range tests {
		result := trie.HasPrefix(test.prefix)
		if result != test.expected {
			t.Errorf("HasPrefix(%q) = %v; want %v", test.prefix, result, test.expected)
		}
	}
}

func TestTrie_HasWord(t *testing.T) {
	trie := NewTrie()
	words := []string{"fish", "fishing", "fist", "fit"}
	for _, word := range words {
		err := trie.Insert(word)
		if err != nil {
			t.Errorf("Failed to insert word %q: %v", word, err)
		}
	}

	tests := []struct {
		Name     string
		word     string
		expected bool
	}{
		{"existing word 'fish'", "fish", true},
		{"existing word 'fishing'", "fishing", true},
		{"existing word 'fist'", "fist", true},
		{"existing word 'fit'", "fit", true},
		{"non-existing word 'fi'", "fi", false},
		{"non-existing word 'fishes'", "fishes", false},
		{"non-existing word 'fitting'", "fitting", false},
		{"different casing 'fish'", "FISH", false},
	}

	for _, test := range tests {
		result := trie.HasWord(test.word)
		if result != test.expected {
			t.Errorf("HasWord(%q) = %v; want %v", test.word, result, test.expected)
		}
	}
}

func TestTrie_Insert(t *testing.T) {
	trie := NewTrie()
	words := []string{"hello", "world", "trie", "test"}
	for _, word := range words {
		err := trie.Insert(word)
		if err != nil {
			t.Errorf("Failed to insert word %q: %v", word, err)
		}
	}
	for _, word := range words {
		if !trie.HasWord(word) {
			t.Errorf("Trie does not contain inserted word %q", word)
		}
	}

	wordsExpectedToFail := []string{"", "a", "b", "c", "Ä"}
	for _, word := range wordsExpectedToFail {
		err := trie.Insert(word)
		if err == nil {
			t.Errorf("Expected error when inserting word %q, but got none", word)
		}
	}

	if trie.HasWord("not-part-of-dictionary") {
		t.Errorf("Trie incorrectly contains non-inserted word 'not-part-of-dictionary'")
	}
}

func TestTrie_Export(t *testing.T) {
	tests := []struct {
		Name     string
		Words    []string
		Expected string
	}{
		{
			Name:     "Basic test",
			Words:    []string{"hello", "world"},
			Expected: "{h{e{l{l{o}}}}w{o{r{l{d}}}}}",
		},
		{
			Name:     "Single character words",
			Words:    []string{"aa", "bb", "cc"},
			Expected: "{a{a}b{b}c{c}}",
		},
		{
			Name:     "Overlapping prefixes",
			Words:    []string{"bat", "ball", "bald"},
			Expected: "{b{a{l{dl}t}}}",
		},
		{
			Name:     "Complex overlapping prefixes",
			Words:    []string{"ÄÄ", "ÖÖ", "ÜÜ", "ää", "öö", "üü", "aa", "ab", "abc"},
			Expected: "{a{abb{c}}Ä{Ä}Ö{Ö}Ü{Ü}ä{ä}ö{ö}ü{ü}}",
		},
	}

	for _, test := range tests {
		trie := NewTrie()
		for _, word := range test.Words {
			err := trie.Insert(word)
			if err != nil {
				t.Errorf("Failed to insert word %q: %v", word, err)
			}
		}
		result := trie.Export()
		if result != test.Expected {
			t.Errorf("Export() for words %v = %q; want %q", test.Words, result, test.Expected)
		}
	}
}

func TestTrie_Import(t *testing.T) {
	tests := []struct {
		Name          string
		Dictionary    string
		ExpectedWords []string
		ExpectError   bool
	}{
		{
			Name:          "Valid dictionary with multiple words",
			Dictionary:    "{a{bb{c{de}}c{e}}}",
			ExpectedWords: []string{"ab", "abcd", "abce", "ace"},
			ExpectError:   false,
		},
		{
			Name:          "Valid dictionary with single word",
			Dictionary:    "{h{e{l{l{o}}}}}",
			ExpectedWords: []string{"hello"},
			ExpectError:   false,
		},
		{
			Name:          "Empty string",
			Dictionary:    "",
			ExpectedWords: []string{},
			ExpectError:   false,
		},
		{
			Name:          "Empty dictionary",
			Dictionary:    "{}",
			ExpectedWords: []string{},
			ExpectError:   false,
		},
		{
			Name:        "Invalid dictionary with misplaced parenthesis",
			Dictionary:  "{a{b{c}}",
			ExpectError: true,
		},
		{
			Name:        "Invalid dictionary with extra closing parenthesis",
			Dictionary:  "{a{b{c}}}}",
			ExpectError: true,
		},
		{
			Name:          "Valid dictionary with special characters",
			Dictionary:    "{a{abb{c}}Ä{Ä}Ö{Ö}Ü{Ü}ä{ä}ö{ö}ü{ü}}",
			ExpectedWords: []string{"ÄÄ", "ÖÖ", "ÜÜ", "ää", "öö", "üü", "aa", "ab", "abc"},
			ExpectError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			trie, err := Import(tt.Dictionary)
			if (err != nil) != tt.ExpectError {
				t.Fatalf("Import(%q) error = %v; want error: %v", tt.Dictionary, err, tt.ExpectError)
			}
			if err != nil {
				return
			}

			for _, word := range tt.ExpectedWords {
				if !trie.HasWord(word) {
					t.Errorf("Imported trie does not contain expected word %q", word)
				}
			}
		})
	}
}
