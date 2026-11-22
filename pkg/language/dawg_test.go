package language

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func mustDAWG(t testing.TB, words ...string) *DAWG {
	t.Helper()
	d, err := NewDAWG(words...)
	if err != nil {
		t.Fatalf("NewDAWG(%q) failed: %v", words, err)
	}
	return d
}

func TestDAWG_Empty(t *testing.T) {
	d := NewBuilder().Build()
	if d.NodeCount() != 1 || d.EdgeCount() != 0 {
		t.Errorf("empty DAWG has %d nodes and %d edges; want 1 and 0", d.NodeCount(), d.EdgeCount())
	}
	if d.HasWord("") || d.HasWord("ab") {
		t.Errorf("empty DAWG reports words")
	}
	if !d.HasPrefix("") {
		t.Errorf("HasPrefix(\"\") = false; want true")
	}
	if d.HasPrefix("a") {
		t.Errorf("HasPrefix(\"a\") = true on empty DAWG")
	}
}

func TestDAWG_HasWord(t *testing.T) {
	d := mustDAWG(t, "fish", "fishing", "fist", "fit")

	tests := []struct {
		word     string
		expected bool
	}{
		{"fish", true},
		{"fishing", true},
		{"fist", true},
		{"fit", true},
		{"", false},
		{"f", false},
		{"fi", false},
		{"fishes", false},
		{"fitting", false},
		{"FISH", false},
	}
	for _, test := range tests {
		if got := d.HasWord(test.word); got != test.expected {
			t.Errorf("HasWord(%q) = %v; want %v", test.word, got, test.expected)
		}
	}
}

func TestDAWG_HasPrefix(t *testing.T) {
	d := mustDAWG(t, "apple", "app", "banana", "band")

	tests := []struct {
		prefix   string
		expected bool
	}{
		{"", true},
		{"a", true},
		{"app", true},
		{"apple", true},
		{"ban", true},
		{"bat", false},
		{"banda", false},
		{"apples", false},
		{"APP", false},
	}
	for _, test := range tests {
		if got := d.HasPrefix(test.prefix); got != test.expected {
			t.Errorf("HasPrefix(%q) = %v; want %v", test.prefix, got, test.expected)
		}
	}
}

func TestDAWG_Umlauts(t *testing.T) {
	words := []string{"ÄÄ", "ÖÖ", "ÜÜ", "ää", "öö", "üü", "aa", "ab", "abc", "BÄR", "BAR"}
	d := mustDAWG(t, words...)
	for _, word := range words {
		if !d.HasWord(word) {
			t.Errorf("HasWord(%q) = false; want true", word)
		}
	}
	if d.HasWord("BÖR") || d.HasPrefix("Bö") {
		t.Errorf("DAWG reports words that were not inserted")
	}
	slices.Sort(words)
	if got := slices.Collect(d.Words()); !slices.Equal(got, words) {
		t.Errorf("Words() = %q; want %q", got, words)
	}
}

func TestBuilder_InsertErrors(t *testing.T) {
	b := NewBuilder()
	for _, word := range []string{"", "a", "Ä"} {
		if err := b.Insert(word); !errors.Is(err, ErrWordTooShort) {
			t.Errorf("Insert(%q) error = %v; want %v", word, err, ErrWordTooShort)
		}
	}
	if err := b.Insert("a\xffb"); !errors.Is(err, ErrWordNotUTF8) {
		t.Errorf("Insert(invalid UTF-8) error = %v; want %v", err, ErrWordNotUTF8)
	}
	if _, err := NewDAWG("ok", "x"); !errors.Is(err, ErrWordTooShort) {
		t.Errorf("NewDAWG with short word error = %v; want %v", err, ErrWordTooShort)
	}
}

func TestBuilder_OrderAndDuplicates(t *testing.T) {
	d := mustDAWG(t, "hero", "her", "hello", "helium", "her", "hello")
	want := []string{"helium", "hello", "her", "hero"}
	if got := slices.Collect(d.Words()); !slices.Equal(got, want) {
		t.Errorf("Words() = %q; want %q", got, want)
	}
}

func TestBuilder_Minimal(t *testing.T) {
	tests := []struct {
		name  string
		words []string
		nodes int
		edges int
	}{
		// root -t-> T -a,o-> X -p-> P(final) -s-> S(final)
		{"shared suffix", []string{"tap", "taps", "top", "tops"}, 5, 5},
		// root -c,d,f-> A -a-> B -t-> C(final); "cat", "dat", "fat" share everything after the first letter
		{"shared tail", []string{"cat", "dat", "fat"}, 4, 5},
		// no sharing possible besides the final node
		{"chain", []string{"abc"}, 4, 3},
		// all words end in the same final node
		{"common end", []string{"ab", "cd"}, 4, 4},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			d := mustDAWG(t, test.words...)
			if d.NodeCount() != test.nodes || d.EdgeCount() != test.edges {
				t.Errorf("got %d nodes and %d edges; want %d and %d", d.NodeCount(), d.EdgeCount(), test.nodes, test.edges)
			}
		})
	}
}

func TestDAWG_TopologicalOrder(t *testing.T) {
	d := mustDAWG(t, "tap", "taps", "top", "tops", "stop", "stops", "pots", "spot")
	for i, n := range d.nodes {
		for _, e := range d.edges[n.firstEdge : n.firstEdge+n.numEdges] {
			if e.target <= uint32(i) {
				t.Errorf("edge %q from node %d points back to node %d", e.label, i, e.target)
			}
		}
	}
}

func TestDAWG_RoundTrip(t *testing.T) {
	words := []string{"tap", "taps", "top", "tops", "ÄRGER", "ÄRGERN", "ÖL", "ÜBER", "zz"}
	d := mustDAWG(t, words...)

	data, err := d.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary failed: %v", err)
	}
	loaded, err := Load(data)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if !slices.Equal(slices.Collect(loaded.Words()), slices.Collect(d.Words())) {
		t.Errorf("loaded DAWG has different words")
	}
	again, err := loaded.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary of loaded DAWG failed: %v", err)
	}
	if !bytes.Equal(data, again) {
		t.Errorf("re-encoding a loaded DAWG changed the bytes")
	}

	// Building the same words in a different order gives identical bytes.
	slices.Reverse(words)
	other, err := mustDAWG(t, words...).MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary failed: %v", err)
	}
	if !bytes.Equal(data, other) {
		t.Errorf("encoding depends on insertion order")
	}
}

// encode builds raw DAWG bytes from varints, for crafting invalid input.
func encode(header string, values ...uint64) []byte {
	data := []byte(header)
	for _, v := range values {
		data = binary.AppendUvarint(data, v)
	}
	return data
}

func TestLoad_Errors(t *testing.T) {
	valid, err := mustDAWG(t, "ab", "cd").MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary failed: %v", err)
	}

	tests := []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"bad magic", append([]byte("DAWX"), valid[4:]...)},
		{"wrong version", encode("DAWG", 2, 1, 0, 0, 0)},
		{"no root", encode("DAWG", 1, 0, 0)},
		{"truncated", valid[:len(valid)-1]},
		{"trailing bytes", append(slices.Clone(valid), 0)},
		{"counts exceed data", encode("DAWG", 1, 1000, 1000, 0, 0)},
		{"unknown flag", encode("DAWG", 1, 1, 0, 2, 0)},
		{"edges do not add up", encode("DAWG", 1, 2, 2, 0, 1, 1, 0, 'a', 1, 0, 0)},
		{"edges exceed count", encode("DAWG", 1, 2, 1, 0, 2, 1, 0, 'a', 1, 'b', 1)},
		// root -a-> node 1, node 1 -b-> root would be a cycle
		{"backward edge", encode("DAWG", 1, 2, 2, 0, 1, 1, 1, 'a', 1, 'b', 0)},
		{"self loop", encode("DAWG", 1, 2, 2, 0, 1, 1, 1, 'a', 1, 'b', 1)},
		{"target out of range", encode("DAWG", 1, 2, 1, 0, 1, 1, 0, 'a', 5)},
		{"unsorted labels", encode("DAWG", 1, 2, 2, 0, 2, 1, 0, 'b', 1, 'a', 1)},
		{"duplicate labels", encode("DAWG", 1, 2, 2, 0, 2, 1, 0, 'a', 1, 'a', 1)},
		// node 1 is neither final nor has edges, so HasPrefix("a") would lie
		{"dead end", encode("DAWG", 1, 2, 1, 0, 1, 0, 0, 'a', 1)},
		{"surrogate label", encode("DAWG", 1, 2, 1, 0, 1, 1, 0, 0xD800, 1)},
		{"label beyond max rune", encode("DAWG", 1, 2, 1, 0, 1, 1, 0, 0x110000, 1)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Load(test.data); !errors.Is(err, ErrInvalidDAWG) {
				t.Errorf("Load error = %v; want %v", err, ErrInvalidDAWG)
			}
		})
	}
}

// randomWords returns n random words over a small alphabet, so that prefixes
// and suffixes overlap a lot.
func randomWords(rng *rand.Rand, n int) []string {
	alphabet := []rune("abcÄÖ")
	words := make([]string, n)
	for i := range words {
		var sb strings.Builder
		for range 2 + rng.IntN(6) {
			sb.WriteRune(alphabet[rng.IntN(len(alphabet))])
		}
		words[i] = sb.String()
	}
	return words
}

func TestDAWG_MatchesReference(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for round := range 50 {
		words := randomWords(rng, 1+rng.IntN(300))
		d := mustDAWG(t, words...)

		wordSet := map[string]bool{}
		prefixSet := map[string]bool{"": true}
		for _, word := range words {
			wordSet[word] = true
			runes := []rune(word)
			for i := range runes {
				prefixSet[string(runes[:i+1])] = true
			}
		}

		for _, query := range randomWords(rng, 500) {
			runes := []rune(query)
			for i := range len(runes) + 1 {
				q := string(runes[:i])
				if got := d.HasWord(q); got != wordSet[q] {
					t.Fatalf("round %d: HasWord(%q) = %v; want %v", round, q, got, wordSet[q])
				}
				if got := d.HasPrefix(q); got != prefixSet[q] {
					t.Fatalf("round %d: HasPrefix(%q) = %v; want %v", round, q, got, prefixSet[q])
				}
			}
		}

		want := make([]string, 0, len(wordSet))
		for word := range wordSet {
			want = append(want, word)
		}
		slices.Sort(want)
		if got := slices.Collect(d.Words()); !slices.Equal(got, want) {
			t.Fatalf("round %d: Words() differs from inserted words", round)
		}
	}
}

func FuzzLoad(f *testing.F) {
	for _, words := range [][]string{{"ab"}, {"tap", "taps", "top", "tops"}, {"ÄÖ", "ÖÜ"}} {
		data, err := mustDAWG(f, words...).MarshalBinary()
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		d, err := Load(data)
		if err != nil {
			return
		}
		// A successfully loaded DAWG must be safe to query.
		d.HasPrefix("ab")
		d.HasWord("ab")
		// The number of paths can grow exponentially with the node count, so
		// only small graphs are enumerated.
		if d.NodeCount() > 16 {
			return
		}
		for word := range d.Words() {
			if !d.HasWord(word) || !d.HasPrefix(word) {
				t.Fatalf("enumerated word %q is not found", word)
			}
		}
	})
}
