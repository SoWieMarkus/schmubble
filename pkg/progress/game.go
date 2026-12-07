package progress

// XP for finished games.
const (
	// FinishXP is paid to every player still in the game when it ends.
	FinishXP = 10
	// WinHumanXP is paid for a win when the strongest opponent is a human.
	WinHumanXP = 60
	// BingoXP is paid for every bingo, a move that places all seven tiles of a full rack.
	BingoXP = 10
)

// winBotXP is paid for a win against a bot, by the level of the bot.
var winBotXP = map[string]int{
	"easy":   20,
	"medium": 40,
	"hard":   60,
	"expert": 100,
}

// Opponent is another player of a game. BotLevel is empty for humans.
type Opponent struct {
	BotLevel string
}

func (o Opponent) winXP() int {
	if o.BotLevel == "" {
		return WinHumanXP
	}
	return winBotXP[o.BotLevel]
}

// GameXP is the XP a player earns with a completed game. finished is false
// when the player gave up. A win pays by the strongest opponent, and every
// bingo of the player pays BingoXP. With assists turned on the XP is halved.
func GameXP(won, finished bool, opponents []Opponent, bingos int, assisted bool) int {
	if !finished {
		return 0
	}
	xp := FinishXP + bingos*BingoXP
	if won {
		best := 0
		for _, o := range opponents {
			best = max(best, o.winXP())
		}
		xp += best
	}
	if assisted {
		xp /= 2
	}
	return xp
}
