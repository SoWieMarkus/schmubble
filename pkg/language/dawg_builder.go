package language

import (
	"encoding/binary"
	"errors"
	"slices"
	"unicode/utf8"
)

const minimumWordRunes = 2

var (
	ErrWordTooShort = errors.New("cannot insert word shorter than 2 characters")
	ErrWordNotUTF8  = errors.New("cannot insert word that is not valid UTF-8")
)

// Builder collects words and builds a minimal DAWG from them. Words can be
// inserted in any order; duplicates are ignored.
type Builder struct {
	words []string
}

// NewBuilder returns an empty Builder.
func NewBuilder() *Builder {
	return &Builder{}
}

// Insert adds a word. Words must be valid UTF-8 and at least two characters long.
func (b *Builder) Insert(word string) error {
	if !utf8.ValidString(word) {
		return ErrWordNotUTF8
	}
	if utf8.RuneCountInString(word) < minimumWordRunes {
		return ErrWordTooShort
	}
	b.words = append(b.words, word)
	return nil
}

// buildNode is a mutable node used only while building.
type buildNode struct {
	final bool
	edges []buildEdge
	// id is set once the node is registered as a unique, finished node.
	id uint32
}

type buildEdge struct {
	label rune
	child *buildNode
}

type uncheckedEdge struct {
	parent *buildNode
	child  *buildNode
}

// Build returns the minimal DAWG accepting exactly the inserted words. It uses
// the incremental construction for sorted input by Daciuk et al.: after each
// word, the part of the previous word that no longer shares a prefix with the
// new one is final, so its nodes are merged with equivalent registered nodes.
func (b *Builder) Build() *DAWG {
	words := slices.Clone(b.words)
	// Byte order of UTF-8 strings equals code point order, so the edges of
	// each node are appended in ascending label order.
	slices.Sort(words)
	words = slices.Compact(words)

	root := &buildNode{}
	register := map[string]*buildNode{}
	var unchecked []uncheckedEdge
	var previous []rune

	minimize := func(downTo int) {
		for i := len(unchecked) - 1; i >= downTo; i-- {
			edge := unchecked[i]
			key := signature(edge.child)
			if existing, ok := register[key]; ok {
				edge.parent.edges[len(edge.parent.edges)-1].child = existing
			} else {
				edge.child.id = uint32(len(register)) + 1
				register[key] = edge.child
			}
		}
		unchecked = unchecked[:downTo]
	}

	for _, word := range words {
		current := []rune(word)
		common := 0
		for common < len(current) && common < len(previous) && current[common] == previous[common] {
			common++
		}
		minimize(common)

		node := root
		if len(unchecked) > 0 {
			node = unchecked[len(unchecked)-1].child
		}
		for _, r := range current[common:] {
			next := &buildNode{}
			node.edges = append(node.edges, buildEdge{label: r, child: next})
			unchecked = append(unchecked, uncheckedEdge{parent: node, child: next})
			node = next
		}
		node.final = true
		previous = current
	}
	minimize(0)

	return flatten(root)
}

// signature identifies a node by its finality and outgoing edges. Children are
// already registered, so two nodes with equal signatures accept the same suffixes.
func signature(node *buildNode) string {
	key := make([]byte, 0, 1+len(node.edges)*6)
	if node.final {
		key = append(key, 1)
	} else {
		key = append(key, 0)
	}
	for _, e := range node.edges {
		key = binary.AppendUvarint(key, uint64(e.label))
		key = binary.AppendUvarint(key, uint64(e.child.id))
	}
	return string(key)
}

// flatten numbers the nodes in reverse postorder, which is a topological order
// with the root first, and stores them in the compact array layout.
func flatten(root *buildNode) *DAWG {
	var order []*buildNode
	visited := map[*buildNode]bool{}
	var visit func(node *buildNode)
	visit = func(node *buildNode) {
		visited[node] = true
		for _, e := range node.edges {
			if !visited[e.child] {
				visit(e.child)
			}
		}
		order = append(order, node)
	}
	visit(root)
	slices.Reverse(order)

	index := make(map[*buildNode]uint32, len(order))
	edgeCount := 0
	for i, node := range order {
		index[node] = uint32(i)
		edgeCount += len(node.edges)
	}

	d := &DAWG{
		nodes: make([]dawgNode, len(order)),
		edges: make([]dawgEdge, 0, edgeCount),
	}
	for i, node := range order {
		d.nodes[i] = dawgNode{
			firstEdge: uint32(len(d.edges)),
			numEdges:  uint32(len(node.edges)),
			final:     node.final,
		}
		for _, e := range node.edges {
			d.edges = append(d.edges, dawgEdge{label: e.label, target: index[e.child]})
		}
	}
	return d
}
