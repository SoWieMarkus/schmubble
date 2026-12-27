package push

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/pkg/match"
)

func TestInviteTextNamesTheMode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		locale string
		mode   match.Mode
		want   string
	}{
		{"de", match.ModeClassic, "Anna lädt dich zu einem Spiel ein."},
		{"de", match.ModeBlitz, "Anna lädt dich zu einem Blitz-Spiel ein."},
		{"de", match.ModeMarathon, "Anna lädt dich zu einem Marathon-Spiel ein."},
		{"en", match.ModeClassic, "Anna invites you to a game."},
		{"en", match.ModeBlitz, "Anna invites you to a blitz game."},
		{"en", match.ModeMarathon, "Anna invites you to a marathon game."},
	}
	for _, tt := range tests {
		if _, body := inviteText(tt.locale, game.WaitingInvite{From: "Anna", Mode: tt.mode}); body != tt.want {
			t.Errorf("got %q, want %q", body, tt.want)
		}
	}
}
