package repository

import (
	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

type Language interface {
	GetLanguage(code language.Code) (*language.Language, error)
}

type languageRepository struct{}

func NewLanguageRepository() Language {
	return &languageRepository{}
}

func (r *languageRepository) GetLanguage(code language.Code) (*language.Language, error) {
	return languages.GetLanguage(code)
}
