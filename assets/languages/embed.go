// assets/languages/language.go
package languages

import (
	"embed"
	"errors"

	"github.com/SoWieMarkus/schmubble/pkg/language"
)

var ErrLanguageNotFound = errors.New("language not found")

//go:embed dictionaries/en.dawg
var englishDictionary []byte

//go:embed dictionaries/de.dawg
var germanDictionary []byte

//go:embed flags/*.jpg
var flagsFS embed.FS

var languages = map[language.Code]*language.Language{}

func init() {
	// Initialize English
	englishWords, err := language.Load(englishDictionary)
	if err != nil {
		panic("failed to load English dictionary: " + err.Error())
	}

	languages[language.EN] = &language.Language{
		Code:     language.EN,
		Alphabet: []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ"),
		LetterScores: map[rune]int{
			'A': 1, 'B': 3, 'C': 3, 'D': 2, 'E': 1,
			'F': 4, 'G': 2, 'H': 4, 'I': 1, 'J': 8,
			'K': 5, 'L': 1, 'M': 3, 'N': 1, 'O': 1,
			'P': 3, 'Q': 10, 'R': 1, 'S': 1, 'T': 1,
			'U': 1, 'V': 4, 'W': 4, 'X': 8, 'Y': 4,
			'Z': 10,
		},
		LetterDistribution: map[rune]int{
			'A': 9, 'B': 2, 'C': 2, 'D': 4, 'E': 12,
			'F': 2, 'G': 3, 'H': 2, 'I': 9, 'J': 1,
			'K': 1, 'L': 4, 'M': 2, 'N': 6, 'O': 8,
			'P': 2, 'Q': 1, 'R': 6, 'S': 4, 'T': 6,
			'U': 4, 'V': 2, 'W': 2, 'X': 1, 'Y': 2,
			'Z': 1,
		},
		Joker:      2,
		Dictionary: englishWords,
	}

	// Initialize German
	germanWords, err := language.Load(germanDictionary)
	if err != nil {
		panic("failed to load German dictionary: " + err.Error())
	}

	languages[language.DE] = &language.Language{
		Code:     language.DE,
		Alphabet: []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÜ"),
		LetterScores: map[rune]int{
			'A': 1, 'B': 3, 'C': 4, 'D': 1, 'E': 1,
			'F': 4, 'G': 2, 'H': 2, 'I': 1, 'J': 6,
			'K': 4, 'L': 2, 'M': 3, 'N': 1, 'O': 2,
			'P': 4, 'Q': 10, 'R': 1, 'S': 1, 'T': 1,
			'U': 1, 'V': 6, 'W': 3, 'X': 8, 'Y': 10,
			'Z': 3, 'Ä': 6, 'Ö': 8, 'Ü': 6,
		},
		LetterDistribution: map[rune]int{
			'A': 5, 'B': 2, 'C': 2, 'D': 4, 'E': 15,
			'F': 2, 'G': 3, 'H': 4, 'I': 6, 'J': 1,
			'K': 2, 'L': 3, 'M': 4, 'N': 9, 'O': 3,
			'P': 1, 'Q': 1, 'R': 6, 'S': 7, 'T': 6,
			'U': 6, 'V': 1, 'W': 1, 'X': 1, 'Y': 1,
			'Z': 1, 'Ä': 1, 'Ö': 1, 'Ü': 1,
		},
		Joker:      2,
		Dictionary: germanWords,
	}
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
