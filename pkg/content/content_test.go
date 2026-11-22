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
	// Each part ends with a zero byte: SHA-256 of "a", 0, "b", 0 starts with
	// 8fb20ef63ced4145.
	if got := IDOf("a", "b"); got != "8fb20ef63ced4145" {
		t.Fatalf("unexpected id %s", got)
	}
}
