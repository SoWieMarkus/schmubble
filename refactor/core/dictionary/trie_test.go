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

func TestTrie_SearchFrom(t *testing.T) {
	trie := NewTrie()
	words := []string{"hello", "helium", "hero", "her"}
	for _, word := range words {
		trie.Insert(word)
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
		trie.Insert(word)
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
		trie.Insert(word)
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
		trie.Insert(word)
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
		trie.Insert(word)
	}

	expectedTrie := Trie{
		Root: Node{
			Edges: map[rune]*Node{
				'h': {Edges: map[rune]*Node{
					'e': {Edges: map[rune]*Node{
						'l': {Edges: map[rune]*Node{
							'l': {Edges: map[rune]*Node{
								'o': {IsWord: true, Edges: map[rune]*Node{}},
							}},
						}},
					}},
				}},
				'w': {Edges: map[rune]*Node{
					'o': {Edges: map[rune]*Node{
						'r': {Edges: map[rune]*Node{
							'l': {Edges: map[rune]*Node{
								'd': {IsWord: true, Edges: map[rune]*Node{}},
							}},
						}},
					}},
				}},
				't': {Edges: map[rune]*Node{
					'r': {Edges: map[rune]*Node{
						'i': {Edges: map[rune]*Node{
							'e': {IsWord: true, Edges: map[rune]*Node{}},
						}},
					}},
					'e': {Edges: map[rune]*Node{
						's': {Edges: map[rune]*Node{
							't': {IsWord: true, Edges: map[rune]*Node{}},
						}},
					}},
				}},
			},
		},
	}

	if !reflect.DeepEqual(trie, expectedTrie) {
		t.Errorf("Trie structure does not match expected structure.\nGot: %+v\nExpected: %+v", trie, expectedTrie)
	}
}
