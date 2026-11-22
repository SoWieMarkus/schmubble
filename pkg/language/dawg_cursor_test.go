package language

import (
	"slices"
	"testing"
)

func TestDAWGCursor(t *testing.T) {
	t.Parallel()
	d, err := NewDAWG("CAR", "CART", "CAT", "DOG")
	if err != nil {
		t.Fatal(err)
	}
	walk := func(s string) (Node, bool) {
		n := d.Root()
		for _, r := range s {
			var ok bool
			if n, ok = d.Child(n, r); !ok {
				return 0, false
			}
		}
		return n, true
	}
	for _, tt := range []struct {
		prefix string
		ok     bool
		final  bool
	}{{"", true, false}, {"CA", true, false}, {"CAR", true, true}, {"CART", true, true}, {"CAX", false, false}, {"DOG", true, true}} {
		n, ok := walk(tt.prefix)
		if ok != tt.ok || (ok && d.Final(n) != tt.final) {
			t.Errorf("%q: ok %v final %v, want %v %v", tt.prefix, ok, ok && d.Final(n), tt.ok, tt.final)
		}
		if ok != d.HasPrefix(tt.prefix) || (ok && d.Final(n) != d.HasWord(tt.prefix)) {
			t.Errorf("%q: cursor and lookups disagree", tt.prefix)
		}
	}
	ca, _ := walk("CA")
	letters := []rune{}
	for r, child := range d.Children(ca) {
		letters = append(letters, r)
		if next, ok := d.Child(ca, r); !ok || next != child {
			t.Errorf("child %q differs", r)
		}
	}
	if !slices.Equal(letters, []rune{'R', 'T'}) {
		t.Fatalf("expected R and T after CA, got %q", letters)
	}
	for range d.Children(d.Root()) {
		break // stopping early must work
	}
}
