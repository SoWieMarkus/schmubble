package content

import "testing"

func TestID(t *testing.T) {
	t.Parallel()
	// SHA-256 of "abc" starts with ba7816bf8f01cfea.
	if got := ID([]byte("abc")); got != "ba7816bf8f01cfea" {
		t.Fatalf("unexpected id %s", got)
	}
	if len(ID(nil)) != IDLength {
		t.Fatal("wrong id length")
	}
}

func TestIDOf(t *testing.T) {
	t.Parallel()
	if IDOf("ab", "c") == IDOf("a", "bc") {
		t.Fatal("parts must be separated")
	}
	if IDOf("a", "b") != IDOf("a", "b") {
		t.Fatal("ids must be stable")
	}
}
