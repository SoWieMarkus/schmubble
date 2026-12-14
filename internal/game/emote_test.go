package game

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/pkg/assist"
	"github.com/SoWieMarkus/schmubble/pkg/match"
)

type sentEmote struct {
	to       []int64
	gameID   int64
	playerID int64
	emote    string
}

type emoteRecorder struct {
	mu   sync.Mutex
	sent []sentEmote
}

func (r *emoteRecorder) GameEmote(to []int64, gameID, playerID int64, emote string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sent = append(r.sent, sentEmote{to: to, gameID: gameID, playerID: playerID, emote: emote})
}

// emoteCount reads schmubble_games_emotes_total for one emote.
func emoteCount(t *testing.T, f *fixture, emote string) float64 {
	t.Helper()
	families, err := f.svc.metrics.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, fam := range families {
		if fam.GetName() != "schmubble_games_emotes_total" {
			continue
		}
		for _, m := range fam.GetMetric() {
			for _, l := range m.GetLabel() {
				if l.GetName() == "emote" && l.GetValue() == emote {
					return m.GetCounter().GetValue()
				}
			}
		}
	}
	return 0
}

func TestEmotes(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	rec := &emoteRecorder{}
	f.svc.SetEmoter(rec)
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	f.svc.now = func() time.Time { return now }

	me, anna, id := startDuel(f)
	stranger := f.user("ben")
	myPlayer := f.view(me, id).MyPlayerID

	if err := f.svc.Emote(f.ctx, me, id, "fire"); err != nil {
		t.Fatal(err)
	}
	if len(rec.sent) != 1 {
		t.Fatalf("expected one emote, got %+v", rec.sent)
	}
	got := rec.sent[0]
	if got.gameID != id || got.playerID != myPlayer || got.emote != "fire" || len(got.to) != 1 || got.to[0] != anna {
		t.Fatalf("the emote must go to anna only, got %+v", got)
	}

	// Too fast, then fine again after the cooldown. Anna has her own.
	if err := f.svc.Emote(f.ctx, me, id, "clown"); !errors.Is(err, ErrEmoteTooFast) {
		t.Fatalf("second emote right away: %v", err)
	}
	if err := f.svc.Emote(f.ctx, anna, id, "clown"); err != nil {
		t.Fatalf("anna has her own cooldown: %v", err)
	}
	now = now.Add(EmoteCooldown)
	if err := f.svc.Emote(f.ctx, me, id, "clown"); err != nil {
		t.Fatalf("after the cooldown: %v", err)
	}

	if err := f.svc.Emote(f.ctx, me, id, "poop"); !errors.Is(err, ErrInvalidEmote) {
		t.Fatalf("unknown emote: %v", err)
	}
	if err := f.svc.Emote(f.ctx, stranger, id, "fire"); !errors.Is(err, ErrNotAPlayer) {
		t.Fatalf("stranger: %v", err)
	}

	// Only sent emotes count.
	if n := emoteCount(t, f, "fire"); n != 1 {
		t.Fatalf("fire counted %v times", n)
	}
	if n := emoteCount(t, f, "clown"); n != 2 {
		t.Fatalf("clown counted %v times", n)
	}
	if n := emoteCount(t, f, "poop"); n != 0 {
		t.Fatalf("invalid emotes must not be counted, got %v", n)
	}

	// Waiting and finished games take no emotes.
	waiting, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{UserID: stranger}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(EmoteCooldown)
	if err := f.svc.Emote(f.ctx, me, waiting, "fire"); !errors.Is(err, ErrNotInProgress) {
		t.Fatalf("waiting game: %v", err)
	}
	if err := f.svc.Play(f.ctx, me, id, MoveInput{Type: match.MoveTypeForfeit}); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Emote(f.ctx, anna, id, "party"); !errors.Is(err, ErrNotInProgress) {
		t.Fatalf("finished game: %v", err)
	}
}

func TestValidEmote(t *testing.T) {
	t.Parallel()
	if len(Emotes) != 9 {
		t.Fatalf("expected 9 emotes, got %d", len(Emotes))
	}
	seen := map[string]bool{}
	for _, e := range Emotes {
		if !ValidEmote(e) || seen[e] {
			t.Fatalf("emote %q invalid or duplicate", e)
		}
		seen[e] = true
	}
	if ValidEmote("") || ValidEmote("FIRE") {
		t.Fatal("only the exact keys are valid")
	}
}
