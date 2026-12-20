package game

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/bots"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
)

// A bot shows its persona for the language of the game, its default name in
// other languages.
func TestPlayerResponseUsesBotPersona(t *testing.T) {
	bots.UsePersona(t, "bot-easy", "xx", bots.Persona{Name: "Bébé"})
	id, level := "bot-easy", string(BotEasy)
	p := &player{row: store.GamePlayer{BotID: &id, BotLevel: &level}}
	if got := toPlayerResponse(p, "xx").BotName; got != "Bébé" {
		t.Errorf("persona name: got %q", got)
	}
	if got := toPlayerResponse(p, "en").BotName; got != "Baby Girl" {
		t.Errorf("default name: got %q", got)
	}
}
