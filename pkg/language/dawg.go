package language

import (
	"iter"
	"unicode/utf8"
)

// DAWG is a directed acyclic word graph: a minimal acyclic automaton that
// accepts exactly the words of a dictionary. Unlike a trie it shares common
// suffixes as well as common prefixes, so it needs only a fraction of the
// nodes. It is immutable once built; create one with a Builder or Load.
//
// Nodes are numbered in topological order with the root at index 0, so every
// edge points from a lower to a higher node index.
type DAWG struct {
	nodes []dawgNode
	// Edges of a node are stored contiguously and sorted by label.
	edges []dawgEdge
}

type dawgNode struct {
	firstEdge uint32
	numEdges  uint32
	final     bool
}

type dawgEdge struct {
	label  rune
	target uint32
}

// NewDAWG builds a DAWG from the given words. It fails if a word is invalid,
// see Builder.Insert.
func NewDAWG(words ...string) (*DAWG, error) {
	b := NewBuilder()
	for _, word := range words {
		if err := b.Insert(word); err != nil {
			return nil, err
		}
	}
	return b.Build(), nil
}

// child returns the node reached from node via an edge labelled with label.
func (d *DAWG) child(node uint32, label rune) (uint32, bool) {
	n := d.nodes[node]
	for _, e := range d.edges[n.firstEdge : n.firstEdge+n.numEdges] {
		if e.label == label {
			return e.target, true
		}
		if e.label > label {
			break
		}
	}
	return 0, false
}

// walk follows the path of s from the root and returns the node it ends in.
func (d *DAWG) walk(s string) (uint32, bool) {
	var node uint32
	for _, r := range s {
		next, ok := d.child(node, r)
		if !ok {
			return 0, false
		}
		node = next
	}
	return node, true
}

// HasWord reports whether word is in the dictionary.
func (d *DAWG) HasWord(word string) bool {
	node, ok := d.walk(word)
	return ok && d.nodes[node].final
}

// HasPrefix reports whether at least one word in the dictionary starts with
// prefix. The empty prefix is always reported as present.
func (d *DAWG) HasPrefix(prefix string) bool {
	_, ok := d.walk(prefix)
	return ok
}

// Words returns all words of the dictionary in ascending order.
func (d *DAWG) Words() iter.Seq[string] {
	return func(yield func(string) bool) {
		var buf []byte
		var visit func(node uint32) bool
		visit = func(node uint32) bool {
			n := d.nodes[node]
			if n.final && !yield(string(buf)) {
				return false
			}
			for _, e := range d.edges[n.firstEdge : n.firstEdge+n.numEdges] {
				length := len(buf)
				buf = utf8.AppendRune(buf, e.label)
				if !visit(e.target) {
					return false
				}
				buf = buf[:length]
			}
			return true
		}
		visit(0)
	}
}

// NodeCount returns the number of nodes, including the root.
func (d *DAWG) NodeCount() int {
	return len(d.nodes)
}

// EdgeCount returns the number of edges.
func (d *DAWG) EdgeCount() int {
	return len(d.edges)
}
