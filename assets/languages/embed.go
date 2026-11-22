// Package languages embeds the languages of the game: the JSON description
// of their tiles (<code>.json), their current dictionaries and the archive
// of replaced dictionaries (see Archive).
package languages

import (
	"embed"
	"errors"

	"github.com/SoWieMarkus/schmubble/pkg/language"
)

var ErrLanguageNotFound = errors.New("language not found")

//go:embed en.json
var englishMeta []byte

//go:embed de.json
var germanMeta []byte

//go:embed dictionaries/en.dawg
var englishDictionary []byte

//go:embed dictionaries/de.dawg
var germanDictionary []byte

//go:embed flags/*.jpg
var flagsFS embed.FS

//go:embed dictionaries/archive
var archiveFS embed.FS

var languages = map[language.Code]*language.Language{}

func init() {
	for _, l := range []struct {
		code       language.Code
		meta, dict []byte
	}{
		{language.EN, englishMeta, englishDictionary},
		{language.DE, germanMeta, germanDictionary},
	} {
		lang, err := language.New(l.meta, l.dict)
		if err != nil {
			panic("failed to load language " + string(l.code) + ": " + err.Error())
		}
		if lang.Code != l.code {
			panic("language file " + string(l.code) + " describes " + string(lang.Code))
		}
		languages[l.code] = lang
	}
}

// Meta returns the JSON description of a language (alphabet, scores, tile
// distribution, jokers), see language.Meta.
func Meta(code language.Code) ([]byte, error) {
	switch code {
	case language.EN:
		return englishMeta, nil
	case language.DE:
		return germanMeta, nil
	}
	return nil, ErrLanguageNotFound
}

// Dictionary returns the encoded dictionary of a language, see
// language.Load.
func Dictionary(code language.Code) ([]byte, error) {
	switch code {
	case language.EN:
		return englishDictionary, nil
	case language.DE:
		return germanDictionary, nil
	}
	return nil, ErrLanguageNotFound
}

func GetLanguage(code language.Code) (*language.Language, error) {
	lang, exists := languages[code]
	if !exists {
		return nil, ErrLanguageNotFound
	}
	return lang, nil
}

// GetAllLanguages returns all available languages
func GetAllLanguages() []*language.Language {
	var result []*language.Language
	for _, lang := range languages {
		result = append(result, lang)
	}
	return result
}

// GetAvailableLanguageCodes returns all available language codes
func GetAvailableLanguageCodes() []language.Code {
	var codes []language.Code
	for code := range languages {
		codes = append(codes, code)
	}
	return codes
}

func GetFlag(code language.Code) ([]byte, error) {
	flagPath := "flags/" + string(code) + ".jpg"
	data, err := flagsFS.ReadFile(flagPath)
	if err != nil {
		return nil, ErrLanguageNotFound
	}
	return data, nil
}
