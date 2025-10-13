package dictionary

import (
	"fmt"
	"slices"
	"unicode/utf8"
)

const (
	OpeningParenthesis = '{'
	ClosingParenthesis = '}'
)

// Helper function to get sorted keys of a map
func getKeysOfMap(m map[rune]*Node) []rune {
	keys := make([]rune, 0, len(m))
	for letter := range m {
		keys = append(keys, letter)
	}
	slices.Sort(keys)
	return keys
}

// Node represents a single node in the Trie
type Node struct {
	// IsWord indicates if the node represents the end of a word
	IsWord bool
	// Edges maps characters to their corresponding child nodes
	Edges map[rune]*Node
}

type Trie struct {
	// Root node of the Trie
	Root Node
}

// Get a new Trie instance
func NewTrie() Trie {
	return Trie{
		Root: Node{
			Edges: make(map[rune]*Node),
		},
	}
}

// Insert a word into the Trie
func (t *Trie) Insert(word string) error {
	if utf8.RuneCountInString(word) < 2 {
		return fmt.Errorf("cannot insert word shorter than 2 characters")
	}

	currentNode := &t.Root
	for _, char := range word {
		if _, ok := currentNode.Edges[char]; !ok {
			currentNode.Edges[char] = &Node{Edges: make(map[rune]*Node)}
		}
		currentNode = currentNode.Edges[char]
	}
	currentNode.IsWord = true
	return nil
}

// Get the node corresponding to the end of the word starting from the given node
func (t *Trie) SearchFrom(node *Node, word string) *Node {
	currentNode := node
	for _, char := range word {
		nextNode, ok := currentNode.Edges[char]
		if !ok {
			return nil
		}
		currentNode = nextNode
	}
	return currentNode
}

// Get the node corresponding to the end of the word starting from the root
func (t *Trie) Search(word string) *Node {
	return t.SearchFrom(&t.Root, word)
}

// Check if the Trie contains any word with the given prefix
func (t *Trie) HasPrefix(prefix string) bool {
	node := t.SearchFrom(&t.Root, prefix)
	return node != nil
}

// Check if the Trie contains the exact word
func (t *Trie) HasWord(word string) bool {
	node := t.SearchFrom(&t.Root, word)
	return node != nil && node.IsWord
}

func exportNode(node *Node, character string) string {
	if node == nil {
		panic("Node is nil")
	}

	var dictionary string

	// If this node represents a word, add the character
	if node.IsWord {
		dictionary += string(character)
	}

	// Get all single character edges
	if len(node.Edges) > 0 {
		var edges string
		letters := getKeysOfMap(node.Edges)
		for _, letter := range letters {
			childNode := node.Edges[letter]
			edges += exportNode(childNode, string(letter))
		}
		addition := string(character) + string(OpeningParenthesis) + edges + string(ClosingParenthesis)
		dictionary += addition
	}
	return dictionary
}

// Export the Trie to a string representation
func (t *Trie) Export() string {
	return exportNode(&t.Root, "")
}

// Import a Trie from its string representation
func Import(dictionary string) (*Trie, error) {
	stack := []*Node{}
	trie := NewTrie()
	node := &trie.Root

	// Use rune slice to handle UTF-8 characters correctly
	runes := []rune(dictionary)
	i := 1

	for i < len(runes)-1 {
		character := runes[i]
		var nextCharacter rune
		nextCharacter = runes[i+1]

		i++

		if character == ClosingParenthesis {
			if len(stack) == 0 {
				return nil, fmt.Errorf("syntax error: misplaced \"%c\"", ClosingParenthesis)
			}

			nextNode := stack[len(stack)-1]
			stack = stack[:len(stack)-1] // pop
			node = nextNode
			continue
		}

		if nextCharacter == ClosingParenthesis {
			node.Edges[character] = &Node{IsWord: true, Edges: make(map[rune]*Node)}

			if len(stack) == 0 {
				return nil, fmt.Errorf("syntax error: misplaced \"%c\"", ClosingParenthesis)
			}

			nextNode := stack[len(stack)-1]
			stack = stack[:len(stack)-1] // pop
			node = nextNode
			i++
			continue
		}

		if nextCharacter == OpeningParenthesis {
			stack = append(stack, node) // push

			var newNode *Node
			existingNode, exists := node.Edges[character]

			if exists {
				newNode = existingNode
			} else {
				newNode = &Node{Edges: make(map[rune]*Node)}
			}

			node.Edges[character] = newNode
			node = newNode
			i++
			continue
		}

		node.Edges[character] = &Node{IsWord: true, Edges: make(map[rune]*Node)}
	}

	if len(stack) > 0 {
		return nil, fmt.Errorf("syntax error: misplaced \"%c\"", OpeningParenthesis)
	}
	return &trie, nil
}
