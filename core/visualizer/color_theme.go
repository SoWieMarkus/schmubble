package visualizer

const (
	YELLOW     = "\x1b[33m"
	RED        = "\x1b[31m"
	GREEN      = "\x1b[32m"
	BLUE       = "\x1b[34m"
	CYAN       = "\x1b[36m"
	BG_MAGENTA = "\x1b[45m"
	BG_RED     = "\x1b[41m"
	BG_GREEN   = "\x1b[42m"
	BG_BLUE    = "\x1b[44m"
	BG_CYAN    = "\x1b[46m"
	BG_GRAY    = "\x1b[47m"
)

type ColorTheme struct {
	BorderBackgroundColor  string
	JokerTileColor         string
	NewTileLetter          string
	NewTileBackground      string
	ExistingTileBackground string
	ExistingTileLetter     string
	StartEffect            string
	DoubleLetterEffect     string
	TripleLetterEffect     string
	DoubleWordEffect       string
	TripleWordEffect       string
	UnknownEffect          string
}

func DefaultColorTheme() ColorTheme {
	return ColorTheme{
		BorderBackgroundColor:  "",
		JokerTileColor:         BLUE,
		NewTileLetter:          YELLOW,
		NewTileBackground:      BG_MAGENTA,
		ExistingTileLetter:     "",
		ExistingTileBackground: BG_MAGENTA,
		StartEffect:            BG_MAGENTA,
		DoubleLetterEffect:     BG_CYAN,
		TripleLetterEffect:     BG_BLUE,
		DoubleWordEffect:       BG_RED,
		TripleWordEffect:       BG_GREEN,
		UnknownEffect:          BG_GRAY,
	}
}
