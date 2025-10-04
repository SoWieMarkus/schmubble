package trie

import (
	"reflect"
	"testing"
)

func TestTrie_NewTries(t *testing.T) {
	trie := NewTrie()
	if trie == nil {
		t.Errorf("Expected NewTrie() to return a non-nil Trie instance")
	}
	if trie.Root == nil {
		t.Errorf("Expected NewTrie() to return a Trie with a non-nil Root")
	}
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
		startNode *Node
		word      string
		expected  *Node
	}{
		{
			Name:      "find existing'he' from root",
			startNode: trie.Root,
			word:      "he",
			expected:  trie.Root.Edges['h'].Edges['e'],
		},
		{
			Name:      "find existing 'he' from 'h'",
			startNode: trie.Root.Edges['h'],
			word:      "e",
			expected:  trie.Root.Edges['h'].Edges['e'],
		},
		{
			Name:      "find existing 'hero' from root",
			startNode: trie.Root,
			word:      "hero",
			expected:  trie.Root.Edges['h'].Edges['e'].Edges['r'].Edges['o'],
		},
		{
			Name:      "find existing 'her' from root",
			startNode: trie.Root,
			word:      "her",
			expected:  trie.Root.Edges['h'].Edges['e'].Edges['r'],
		},
		{
			Name:      "find existing 'hello' from root",
			startNode: trie.Root,
			word:      "hello",
			expected:  trie.Root.Edges['h'].Edges['e'].Edges['l'].Edges['l'].Edges['o'],
		},
		{
			Name:      "find non-existing 'unknown' from root",
			startNode: trie.Root,
			word:      "unknown",
			expected:  nil,
		},
		{
			Name:      "find non-existing 'x' from existing node 'h'",
			startNode: trie.Root.Edges['h'],
			word:      "x",
			expected:  nil,
		},
	}
	for _, test := range tests {
		result := trie.SearchFrom(test.startNode, test.word)
		if result != test.expected {
			t.Errorf("SearchFrom(%v, %q) = %v; want %v", test.startNode, test.word, result, test.expected)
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
		word     string
		expected *Node
	}{
		{
			Name:     "find existing 'cat'",
			word:     "cat",
			expected: trie.Root.Edges['c'].Edges['a'].Edges['t'],
		},
		{
			Name:     "find existing 'car'",
			word:     "car",
			expected: trie.Root.Edges['c'].Edges['a'].Edges['r'],
		},
		{
			Name:     "find existing 'cart'",
			word:     "cart",
			expected: trie.Root.Edges['c'].Edges['a'].Edges['r'].Edges['t'],
		},
		{
			Name:     "find existing 'dog'",
			word:     "dog",
			expected: trie.Root.Edges['d'].Edges['o'].Edges['g'],
		},
		{
			Name:     "find non-existing 'bat'",
			word:     "bat",
			expected: nil,
		},
		{
			Name:     "find existing 'do'",
			word:     "do",
			expected: trie.Root.Edges['d'].Edges['o'],
		},
	}

	for _, test := range tests {
		result := trie.Search(test.word)
		if result != test.expected {
			t.Errorf("Search(%q) = %v; want %v", test.word, result, test.expected)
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

	expectedTrie := &Trie{
		Root: &Node{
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
