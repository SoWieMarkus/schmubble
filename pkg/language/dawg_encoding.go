package language

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"unicode/utf8"
)

// Binary layout of a serialized DAWG (all integers are unsigned varints):
//
//	magic "DAWG" | version | nodeCount | edgeCount
//	per node: flags byte (bit 0 = final) | number of edges
//	per edge: label (rune) | target node index
//
// Nodes are stored in index order (root first) and edges in node order, so
// the first edge of each node follows from the running sum of edge counts.
const (
	dawgMagic   = "DAWG"
	dawgVersion = 1
	flagFinal   = 1 << 0
)

var ErrInvalidDAWG = errors.New("invalid DAWG data")

// MarshalBinary encodes the DAWG in the binary format described above.
func (d *DAWG) MarshalBinary() ([]byte, error) {
	data := make([]byte, 0, len(dawgMagic)+len(d.nodes)*2+len(d.edges)*4)
	data = append(data, dawgMagic...)
	data = binary.AppendUvarint(data, dawgVersion)
	data = binary.AppendUvarint(data, uint64(len(d.nodes)))
	data = binary.AppendUvarint(data, uint64(len(d.edges)))
	for _, n := range d.nodes {
		var flags byte
		if n.final {
			flags |= flagFinal
		}
		data = append(data, flags)
		data = binary.AppendUvarint(data, uint64(n.numEdges))
	}
	for _, e := range d.edges {
		data = binary.AppendUvarint(data, uint64(e.label))
		data = binary.AppendUvarint(data, uint64(e.target))
	}
	return data, nil
}

// Load decodes a DAWG produced by MarshalBinary.
func Load(data []byte) (*DAWG, error) {
	d := &DAWG{}
	if err := d.UnmarshalBinary(data); err != nil {
		return nil, err
	}
	return d, nil
}

type dawgReader struct {
	data []byte
}

func (r *dawgReader) uvarint() (uint64, error) {
	value, n := binary.Uvarint(r.data)
	if n <= 0 {
		return 0, fmt.Errorf("%w: truncated or malformed varint", ErrInvalidDAWG)
	}
	r.data = r.data[n:]
	return value, nil
}

// count reads a varint that must fit into a uint32 index.
func (r *dawgReader) count(what string) (uint32, error) {
	value, err := r.uvarint()
	if err != nil {
		return 0, err
	}
	if value > math.MaxUint32 {
		return 0, fmt.Errorf("%w: %s %d out of range", ErrInvalidDAWG, what, value)
	}
	return uint32(value), nil
}

// UnmarshalBinary decodes data into d. It validates the structure so that a
// successfully decoded DAWG is safe to query: every edge target exists and
// points to a higher node index (so the graph is acyclic), every node leads to
// at least one word, and the labels of each node are valid runes in strictly
// ascending order.
func (d *DAWG) UnmarshalBinary(data []byte) error {
	if len(data) < len(dawgMagic) || string(data[:len(dawgMagic)]) != dawgMagic {
		return fmt.Errorf("%w: missing magic header", ErrInvalidDAWG)
	}
	r := &dawgReader{data: data[len(dawgMagic):]}

	version, err := r.uvarint()
	if err != nil {
		return err
	}
	if version != dawgVersion {
		return fmt.Errorf("%w: unsupported version %d", ErrInvalidDAWG, version)
	}
	nodeCount, err := r.count("node count")
	if err != nil {
		return err
	}
	edgeCount, err := r.count("edge count")
	if err != nil {
		return err
	}
	if nodeCount == 0 {
		return fmt.Errorf("%w: no root node", ErrInvalidDAWG)
	}
	// Every node and every edge takes at least two bytes. Checking this up
	// front keeps corrupt counts from triggering huge allocations.
	if 2*(uint64(nodeCount)+uint64(edgeCount)) > uint64(len(r.data)) {
		return fmt.Errorf("%w: counts exceed data length", ErrInvalidDAWG)
	}

	nodes := make([]dawgNode, nodeCount)
	var firstEdge uint64
	for i := range nodes {
		if len(r.data) == 0 {
			return fmt.Errorf("%w: truncated node data", ErrInvalidDAWG)
		}
		flags := r.data[0]
		r.data = r.data[1:]
		if flags&^flagFinal != 0 {
			return fmt.Errorf("%w: unknown flags %#x on node %d", ErrInvalidDAWG, flags, i)
		}
		numEdges, err := r.count("edge count of node")
		if err != nil {
			return err
		}
		// Every node except an empty root must lead to a word, otherwise
		// HasPrefix would report prefixes that no word starts with.
		if i > 0 && numEdges == 0 && flags&flagFinal == 0 {
			return fmt.Errorf("%w: node %d is a dead end", ErrInvalidDAWG, i)
		}
		if firstEdge+uint64(numEdges) > uint64(edgeCount) {
			return fmt.Errorf("%w: node edges exceed edge count", ErrInvalidDAWG)
		}
		nodes[i] = dawgNode{firstEdge: uint32(firstEdge), numEdges: numEdges, final: flags&flagFinal != 0}
		firstEdge += uint64(numEdges)
	}
	if firstEdge != uint64(edgeCount) {
		return fmt.Errorf("%w: node edges do not add up to edge count", ErrInvalidDAWG)
	}

	edges := make([]dawgEdge, edgeCount)
	for i, n := range nodes {
		for j := n.firstEdge; j < n.firstEdge+n.numEdges; j++ {
			label, err := r.uvarint()
			if err != nil {
				return err
			}
			if label > utf8.MaxRune || !utf8.ValidRune(rune(label)) {
				return fmt.Errorf("%w: invalid label %d", ErrInvalidDAWG, label)
			}
			if j > n.firstEdge && rune(label) <= edges[j-1].label {
				return fmt.Errorf("%w: labels of node %d not strictly ascending", ErrInvalidDAWG, i)
			}
			target, err := r.count("edge target")
			if err != nil {
				return err
			}
			if target <= uint32(i) || target >= nodeCount {
				return fmt.Errorf("%w: edge target %d of node %d out of order", ErrInvalidDAWG, target, i)
			}
			edges[j] = dawgEdge{label: rune(label), target: target}
		}
	}
	if len(r.data) != 0 {
		return fmt.Errorf("%w: %d trailing bytes", ErrInvalidDAWG, len(r.data))
	}

	d.nodes = nodes
	d.edges = edges
	return nil
}
