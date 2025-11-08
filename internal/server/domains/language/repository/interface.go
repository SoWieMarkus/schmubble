package repository

import "github.com/SoWieMarkus/schmubble/pkg/language"

type Repository interface {
	GetLanguage(code language.Code) (*language.Language, error)
}
