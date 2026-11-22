package language

import "iter"

// Node is a state of a DAWG: the node reached after reading a prefix. It
// lets callers that build words letter by letter, like the solver, step
// down the graph instead of looking every prefix up from the root.
type Node uint32

// Root returns the node of the empty prefix.
func (d *DAWG) Root() Node {
	return 0
}

// Child returns the node reached from n by reading label. ok is false when
// no word continues with label.
func (d *DAWG) Child(n Node, label rune) (child Node, ok bool) {
	c, ok := d.child(uint32(n), label)
	return Node(c), ok
}

// Final reports whether the prefix of n is a word.
func (d *DAWG) Final(n Node) bool {
	return d.nodes[n].final
}

// Children returns the letters words continue with after n, in ascending
// order, with the node each one leads to.
func (d *DAWG) Children(n Node) iter.Seq2[rune, Node] {
	return func(yield func(rune, Node) bool) {
		node := d.nodes[n]
		for _, e := range d.edges[node.firstEdge : node.firstEdge+node.numEdges] {
			if !yield(e.label, Node(e.target)) {
				return
			}
		}
	}
}
