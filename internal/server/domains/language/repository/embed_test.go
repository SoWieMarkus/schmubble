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

func TestEmbedRepository_GetLanguage(t *testing.T) {
	repo := NewEmbedRepository()
	lang, err := repo.GetLanguage("en")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if lang.Code != "en" {
		t.Errorf("Expected language code 'en', got '%s'", lang.Code)
	}
}
