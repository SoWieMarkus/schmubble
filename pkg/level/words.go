package level

import (
	"strings"

	"github.com/SoWieMarkus/schmubble/pkg/board"
)

// Words returns every word on b after placing move on it: the horizontal and
// vertical runs of two or more tiles. Without a move it returns all words on
// the board, with one only the words the move forms.
func Words(b *board.Board, move []board.TilePlacement) []string {
	letters := map[board.Coordinate]rune{}
	for _, p := range b.GetState() {
		letters[p.Coordinate] = p.Tile.Letter
	}
	fresh := map[board.Coordinate]bool{}
	for _, p := range move {
		letters[p.Coordinate] = p.Tile.Letter
		fresh[p.Coordinate] = true
	}

	words := []string{}
	for _, horizontal := range []bool{true, false} {
		lines, length := b.Height(), b.Width()
		if !horizontal {
			lines, length = b.Width(), b.Height()
		}
		for line := range lines {
			var word []rune
			touched := false
			flush := func() {
				if len(word) >= 2 && (len(move) == 0 || touched) {
					words = append(words, string(word))
				}
				word, touched = word[:0], false
			}
			for i := range length {
				c := board.Coordinate{Row: line, Column: i}
				if !horizontal {
					c = board.Coordinate{Row: i, Column: line}
				}
				letter, ok := letters[c]
				if !ok {
					flush()
					continue
				}
				word = append(word, letter)
				touched = touched || fresh[c]
			}
			flush()
		}
	}
	return words
}

// Blocklist holds parts of words a level must not show, for example slurs or
// violence: a word is blocked when it contains one of them. An entry
// starting with ^ only blocks words starting with it, one starting with =
// only the word itself, for stems that are part of harmless words (RAPE in
// GRAPE). Blocking too much costs only another attempt of the generator.
type Blocklist []string

// ParseBlocklist reads one entry per line. Empty lines and lines starting
// with # are skipped, entries are compared in upper case.
func ParseBlocklist(raw string) Blocklist {
	list := Blocklist{}
	for line := range strings.Lines(raw) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		list = append(list, strings.ToUpper(line))
	}
	return list
}

// Blocked returns the first entry word contains and whether there is one.
func (l Blocklist) Blocked(word string) (string, bool) {
	word = strings.ToUpper(word)
	for _, entry := range l {
		var match bool
		switch {
		case strings.HasPrefix(entry, "^"):
			match = strings.HasPrefix(word, entry[1:])
		case strings.HasPrefix(entry, "="):
			match = word == entry[1:]
		default:
			match = strings.Contains(word, entry)
		}
		if match {
			return entry, true
		}
	}
	return "", false
}
