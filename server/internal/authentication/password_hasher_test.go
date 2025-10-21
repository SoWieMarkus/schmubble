package authentication

import "testing"

func TestBcryptHasher_NewBcryptHasher(t *testing.T) {
	hasher := NewBcryptHasher()
	if hasher == nil {
		t.Fatalf("expected generator not to be nil")
	}
}

func TestBcryptHasher_HashAndCompare(t *testing.T) {
	hasher := NewBcryptHasher()

	testPassword := "secret"
	hashed, err := hasher.Hash(testPassword)
	if err != nil {
		t.Fatalf("expected generator not to be nil")
	}

	if *hashed == testPassword {
		t.Fatalf("expected password to be hashed")
	}

	if !hasher.Compare(*hashed, testPassword) {
		t.Fatalf("expected passwords to match")
	}
}
