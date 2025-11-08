package repository

import (
	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

type EmbedRepository struct{}

func NewEmbedRepository() *EmbedRepository {
	return &EmbedRepository{}
}

func (r *EmbedRepository) GetLanguage(code language.Code) (*language.Language, error) {
	return languages.GetLanguage(code)
}
