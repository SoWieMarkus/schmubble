// Package languages embeds the languages of the game. Every language has its
// own folder named after its code:
//
//	<code>/language.json    alphabet, scores, tile distribution, jokers
//	<code>/dictionary.dawg  current dictionary, compiled from words.txt
//	<code>/flag.jpg         flag shown next to the language
//	<code>/levels.json      single player levels (see Levels)
//	<code>/words.txt        word list, source of the dictionary (not embedded)
//	<code>/blocklist.txt    words levels must not show (not embedded)
//
// Replaced dictionaries of every language are kept in archive/ (see Archive).
package languages

import (
	"embed"
	"errors"

	"github.com/SoWieMarkus/schmubble/pkg/language"
)

var ErrLanguageNotFound = errors.New("language not found")

// The word lists and blocklists are left out on purpose: they are only read
// by the tools and tests.
//
//go:embed */language.json */dictionary.dawg */flag.jpg */levels.json archive
var files embed.FS

// codes are the languages of the game, each with a folder of that name.
var codes = []language.Code{language.EN, language.DE}

var languages = map[language.Code]*language.Language{}

func init() {
	for _, code := range codes {
		meta, err := Meta(code)
		if err != nil {
			panic("failed to load language " + string(code) + ": " + err.Error())
		}
		dict, err := Dictionary(code)
		if err != nil {
			panic("failed to load dictionary " + string(code) + ": " + err.Error())
		}
		lang, err := language.New(meta, dict)
		if err != nil {
			panic("failed to load language " + string(code) + ": " + err.Error())
		}
		if lang.Code != code {
			panic("language file " + string(code) + " describes " + string(lang.Code))
		}
		languages[code] = lang
	}
}

// file reads a file of the folder of a language.
func file(code language.Code, name string) ([]byte, error) {
	data, err := files.ReadFile(string(code) + "/" + name)
	if err != nil {
		return nil, ErrLanguageNotFound
	}
	return data, nil
}

// Meta returns the JSON description of a language (alphabet, scores, tile
// distribution, jokers), see language.Meta.
func Meta(code language.Code) ([]byte, error) {
	return file(code, "language.json")
}

// Dictionary returns the encoded dictionary of a language, see
// language.Load.
func Dictionary(code language.Code) ([]byte, error) {
	return file(code, "dictionary.dawg")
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
	return file(code, "flag.jpg")
}
