// Package bot plays the turns of computer players. The strategy lives in
// pkg/bot, this package runs it for the games of the server.
package bot

import (
	"math/rand/v2"

	"github.com/SoWieMarkus/schmubble/internal/game"
	pkgbot "github.com/SoWieMarkus/schmubble/pkg/bot"
)

// Decide chooses the move of the bot on turn, see pkg/bot.Decide.
func Decide(turn *game.BotTurn, rng *rand.Rand) game.MoveInput {
	return pkgbot.Decide(pkgbot.Turn{
		Level:    turn.Level,
		Board:    turn.Board,
		Rack:     turn.Rack,
		Language: turn.Language,
		BagCount: turn.BagCount,
	}, rng)
}

// pass is the move of last resort when a chosen move turns out invalid.
func pass() game.MoveInput {
	return pkgbot.Pass()
}
