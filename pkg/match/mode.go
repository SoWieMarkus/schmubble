package match

import (
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// Mode is how long a game takes: the size of its board and of its bag. The
// board a game is created with decides its mode, see ModeOf.
type Mode string

const (
	// ModeClassic is the usual game with one bag of the language.
	ModeClassic Mode = "classic"
	// ModeBlitz is a short game on a small board with half a bag.
	ModeBlitz Mode = "blitz"
	// ModeMarathon is a long game on a huge board with two bags.
	ModeMarathon Mode = "marathon"
)

// ModeOf returns the mode of games on a board preset. Every mode but the
// classic one has a single board.
func ModeOf(preset string) Mode {
	switch preset {
	case "blitz":
		return ModeBlitz
	case "marathon":
		return ModeMarathon
	}
	return ModeClassic
}

// Percent is the length of a game compared to a classic one, which has 100.
// The bag and the XP of a game scale with it.
func (m Mode) Percent() int {
	switch m {
	case ModeBlitz:
		return 50
	case ModeMarathon:
		return 200
	}
	return 100
}

// NewBag fills the bag of a game in this mode, not shuffled yet.
func (m Mode) NewBag(lang *language.Language) (*tiles.Bag, error) {
	return tiles.NewScaledBag(lang, m.Percent())
}
