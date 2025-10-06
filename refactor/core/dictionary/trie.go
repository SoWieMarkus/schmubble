package dictionary

const (
	OpeningParenthesis = '{'
	ClosingParenthesis = '}'
)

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
		Root: Node{Edges: make(map[rune]*Node)},
	}
}

// Insert a word into the Trie
func (t *Trie) Insert(word string) {
	currentNode := &t.Root
	for _, char := range word {
		if _, ok := currentNode.Edges[char]; !ok {
			currentNode.Edges[char] = &Node{Edges: make(map[rune]*Node)}
		}
		currentNode = currentNode.Edges[char]
	}
	currentNode.IsWord = true
}

// Get the node corresponding to the end of the word starting from the given node
func (t Trie) SearchFrom(node *Node, word string) *Node {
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
func (t Trie) Search(word string) *Node {
	return t.SearchFrom(&t.Root, word)
}

// Check if the Trie contains any word with the given prefix
func (t Trie) HasPrefix(prefix string) bool {
	node := t.SearchFrom(&t.Root, prefix)
	return node != nil
}

// Check if the Trie contains the exact word
func (t *Trie) HasWord(word string) bool {
	node := t.SearchFrom(&t.Root, word)
	return node != nil && node.IsWord
}

func (t *Trie) Export() string {
	return ""
}
