package language

import (
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/SoWieMarkus/schmubble/pkg/content"
)

// Meta describes the tiles of a language: its alphabet, the points and
// number of tiles per letter and the number of jokers. It is stored as JSON
// next to the dictionary, so clients receive both as data.
type Meta struct {
	Code     Code                  `json:"code"`
	Alphabet string                `json:"alphabet"`
	Joker    int                   `json:"joker"`
	Letters  map[string]LetterMeta `json:"letters"`
}

// LetterMeta holds the points of a letter and how many tiles of it a bag has.
type LetterMeta struct {
	Score int `json:"score"`
	Count int `json:"count"`
}

var ErrInvalidMeta = errors.New("invalid language meta")

// ParseMeta decodes and checks the JSON description of a language. Every
// letter of the alphabet needs an entry and there must be no others.
func ParseMeta(data []byte) (*Meta, error) {
	var m Meta
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidMeta, err)
	}
	if m.Code == "" {
		return nil, fmt.Errorf("%w: missing code", ErrInvalidMeta)
	}
	if m.Alphabet == "" {
		return nil, fmt.Errorf("%w: empty alphabet", ErrInvalidMeta)
	}
	if m.Joker < 0 {
		return nil, fmt.Errorf("%w: negative number of jokers", ErrInvalidMeta)
	}
	seen := map[rune]bool{}
	for _, r := range m.Alphabet {
		if seen[r] {
			return nil, fmt.Errorf("%w: letter %q appears twice", ErrInvalidMeta, r)
		}
		seen[r] = true
		l, ok := m.Letters[string(r)]
		if !ok {
			return nil, fmt.Errorf("%w: letter %q has no score", ErrInvalidMeta, r)
		}
		if l.Score < 0 || l.Count < 0 {
			return nil, fmt.Errorf("%w: letter %q has a negative score or count", ErrInvalidMeta, r)
		}
	}
	for k := range m.Letters {
		if utf8.RuneCountInString(k) != 1 || !seen[[]rune(k)[0]] {
			return nil, fmt.Errorf("%w: %q is not a letter of the alphabet", ErrInvalidMeta, k)
		}
	}
	return &m, nil
}

// New builds a language from its JSON description and its encoded
// dictionary (see DAWG.MarshalBinary). DictionaryID is set to the content id
// of the encoded dictionary.
func New(meta, dictionary []byte) (*Language, error) {
	m, err := ParseMeta(meta)
	if err != nil {
		return nil, err
	}
	dict, err := Load(dictionary)
	if err != nil {
		return nil, fmt.Errorf("load dictionary of %s: %w", m.Code, err)
	}
	lang := m.Language(dict)
	lang.DictionaryID = content.ID(dictionary)
	return lang, nil
}

// Language builds the language described by m with dict as its dictionary.
func (m *Meta) Language(dict *DAWG) *Language {
	lang := &Language{
		Code:               m.Code,
		Alphabet:           []rune(m.Alphabet),
		LetterScores:       make(map[rune]int, len(m.Letters)),
		LetterDistribution: make(map[rune]int, len(m.Letters)),
		Joker:              m.Joker,
		Dictionary:         dict,
	}
	for k, l := range m.Letters {
		r := []rune(k)[0]
		lang.LetterScores[r] = l.Score
		lang.LetterDistribution[r] = l.Count
	}
	return lang
}
