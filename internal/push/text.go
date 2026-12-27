package push

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/pkg/match"
)

// The texts are written here and not on the devices: a browser shows a
// notification without the website and its translations running.

func turnText(locale string, turn game.WaitingTurn) (title, body string) {
	de := locale == "de"
	title = "It's your turn"
	if de {
		title = "Du bist dran"
	}
	last := turn.Last
	if last == nil {
		if de {
			return title, "Ein neues Spiel hat begonnen."
		}
		return title, "A new game has started."
	}
	player := last.Player
	if player == "" {
		player = "Your opponent"
		if de {
			player = "Dein Gegner"
		}
	}
	switch last.Type {
	case match.MoveTypePlace:
		if de {
			return title, fmt.Sprintf("%s hat %s gelegt (%s).", player, last.Word, count(last.Score, "Punkt", "Punkte"))
		}
		return title, fmt.Sprintf("%s played %s (%s).", player, last.Word, count(last.Score, "point", "points"))
	case match.MoveTypeExchange:
		if de {
			return title, player + " hat Steine getauscht."
		}
		return title, player + " exchanged tiles."
	case match.MoveTypePass:
		if de {
			return title, player + " hat gepasst."
		}
		return title, player + " passed."
	default:
		if de {
			return title, player + " hat aufgegeben."
		}
		return title, player + " gave up."
	}
}

func inviteText(locale string, invite game.WaitingInvite) (title, body string) {
	if locale == "de" {
		kind := "Spiel"
		switch invite.Mode {
		case match.ModeBlitz:
			kind = "Blitz-Spiel"
		case match.ModeMarathon:
			kind = "Marathon-Spiel"
		}
		if invite.From == "" {
			return "Neue Einladung", "Du bist zu einem " + kind + " eingeladen."
		}
		return "Neue Einladung", invite.From + " lädt dich zu einem " + kind + " ein."
	}
	kind := "game"
	switch invite.Mode {
	case match.ModeBlitz:
		kind = "blitz game"
	case match.ModeMarathon:
		kind = "marathon game"
	}
	if invite.From == "" {
		return "New invitation", "You are invited to a " + kind + "."
	}
	return "New invitation", invite.From + " invites you to a " + kind + "."
}

func dailyText(locale string, streak int) (title, body string) {
	if locale == "de" {
		if streak > 0 {
			return "Die Tageschallenge wartet", fmt.Sprintf("Spiele heute noch und halte deine Serie von %s am Leben.", count(streak, "Tag", "Tagen"))
		}
		return "Die Tageschallenge wartet", "Du hast sie heute noch nicht gespielt."
	}
	if streak > 0 {
		return "The daily challenge is waiting", fmt.Sprintf("Play today to keep your streak of %s alive.", count(streak, "day", "days"))
	}
	return "The daily challenge is waiting", "You have not played it today."
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
