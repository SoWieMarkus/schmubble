package repository

import (
	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

type Language interface {
	GetLanguage(code language.Code) (*language.Language, error)
	GetFlag(code language.Code) ([]byte, error)
}

type languageRepository struct{}

func NewLanguageRepository() Language {
	return &languageRepository{}
}

func (r *languageRepository) GetLanguage(code language.Code) (*language.Language, error) {
	return languages.GetLanguage(code)
}

func (r *languageRepository) GetFlag(code language.Code) ([]byte, error) {
	return languages.GetFlag(code)
}
