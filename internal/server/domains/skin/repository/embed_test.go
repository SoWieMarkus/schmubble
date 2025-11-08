package repository

import "testing"

func Test_NewEmbedRepository(t *testing.T) {
	repo := NewEmbedRepository()
	if repo == nil {
		t.Error("Expected non-nil repository")
	}
}

func Test_EmbedRepository_ImplementsInterface(t *testing.T) {
	var _ Repository = NewEmbedRepository()
}
