package level

import (
	"context"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/assets/languages/languagestest"
	"github.com/SoWieMarkus/schmubble/internal/platform/store/storetest"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	pkglevel "github.com/SoWieMarkus/schmubble/pkg/level"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
)

var syncNow = time.Date(2026, 11, 22, 12, 0, 0, 0, time.UTC)

type syncFixture struct {
	ctx   context.Context
	s     *Service
	me    int64
	level pkglevel.Level
	best  solver.SolverResult
	worst solver.SolverResult
	dict  string
}

func newSyncFixture(t *testing.T) *syncFixture {
	t.Helper()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st))
	s.now = func() time.Time { return syncNow }
	me := storetest.User(t, st, "anna").ID
	d, err := s.Get(ctx, me, "de", 1)
	if err != nil {
		t.Fatal(err)
	}
	moves := solvedMoves(t, d)
	lang, err := languages.GetLanguage(language.DE)
	if err != nil {
		t.Fatal(err)
	}
	return &syncFixture{ctx: ctx, s: s, me: me, level: d.Level, best: moves[0], worst: moves[len(moves)-1], dict: lang.DictionaryID}
}

func (f *syncFixture) attempt(id string, move solver.SolverResult, playedAt time.Time) OfflineAttempt {
	return OfflineAttempt{
		ID:           id,
		Language:     "de",
		Level:        1,
		PositionID:   f.level.PositionID,
		DictionaryID: f.dict,
		Placements:   inputOf(move),
		PlayedAt:     playedAt,
	}
}

func (f *syncFixture) sync(t *testing.T, attempts ...OfflineAttempt) []SyncResult {
	t.Helper()
	results, err := f.s.Sync(f.ctx, f.me, attempts)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != len(attempts) {
		t.Fatalf("expected %d results, got %d", len(attempts), len(results))
	}
	return results
}

func TestSyncMergesByMaximum(t *testing.T) {
	t.Parallel()
	f := newSyncFixture(t)
	early, late := syncNow.Add(-2*time.Hour), syncNow.Add(-time.Hour)

	// The phone synced the weak move, the tablet the best one, in any order.
	r := f.sync(t, f.attempt("tablet-1", f.best, late), f.attempt("phone-1", f.worst, early))
	if r[0].Status != SyncAccepted || r[0].Score != f.best.Score || r[0].Medal != string(pkglevel.MedalChampion) {
		t.Fatalf("best move: %+v", r[0])
	}
	if r[1].Status != SyncAccepted || r[1].Best == nil || r[1].Best.Score != f.best.Score || r[1].Best.Attempts != 2 {
		t.Fatalf("a weaker move must keep the best: %+v", r[1])
	}

	// Sent again after a lost response: counted once.
	r = f.sync(t, f.attempt("tablet-1", f.best, late))
	if r[0].Status != SyncDuplicate || r[0].Best == nil || r[0].Best.Attempts != 2 {
		t.Fatalf("expected a duplicate that changes nothing, got %+v", r[0])
	}

	// The same score played earlier wins the tie.
	r = f.sync(t, f.attempt("phone-2", f.best, early))
	if r[0].Status != SyncAccepted || !r[0].Best.AchievedAt.Equal(early) {
		t.Fatalf("the earlier move of equal score must be kept, got %+v", r[0].Best)
	}
	r = f.sync(t, f.attempt("phone-3", f.best, late))
	if !r[0].Best.AchievedAt.Equal(early) {
		t.Fatalf("a later move of equal score must not replace the earlier one, got %v", r[0].Best.AchievedAt)
	}
}

func TestSyncRejections(t *testing.T) {
	t.Parallel()
	f := newSyncFixture(t)
	played := syncNow.Add(-time.Hour)

	wrongPosition := f.attempt("a", f.best, played)
	wrongPosition.PositionID = "0000000000000000"
	unknownDict := f.attempt("b", f.best, played)
	unknownDict.DictionaryID = "0000000000000000"
	future := f.attempt("c", f.best, syncNow.Add(time.Hour))
	noLevel := f.attempt("d", f.best, played)
	noLevel.Level = 100000
	noLanguage := f.attempt("e", f.best, played)
	noLanguage.Language = "xx"
	invalid := f.attempt("f", f.best, played)
	invalid.Placements = invalid.Placements[:1]

	results := f.sync(t, wrongPosition, unknownDict, future, noLevel, noLanguage, invalid)
	for i, want := range []string{CodePositionChanged, CodeDictionaryUnknown, CodeInvalidAttemptTime, CodeLevelNotFound, CodeLanguageNotFound} {
		if results[i].Status != SyncRejected || results[i].Code != want {
			t.Errorf("attempt %d: expected %s, got %+v", i, want, results[i])
		}
	}
	if results[5].Status != SyncRejected || results[5].Code == "" {
		t.Errorf("an invalid move must be rejected with a placement code, got %+v", results[5])
	}

	// Rejected attempts are not recorded.
	page, err := f.s.ScoresSince(f.ctx, f.me, time.Time{})
	if err != nil || len(page.Changes) != 0 {
		t.Fatalf("expected no scores, got %+v, %v", page, err)
	}

	if _, err := f.s.Sync(f.ctx, f.me, make([]OfflineAttempt, MaxSyncAttempts+1)); err == nil {
		t.Fatal("expected an error for too many attempts")
	}
}

// TestSyncWithReplacedDictionary is not parallel: it replaces the archive of
// dictionaries.
func TestSyncWithReplacedDictionary(t *testing.T) {
	f := newSyncFixture(t)
	lang, err := languages.GetLanguage(language.DE)
	if err != nil {
		t.Fatal(err)
	}
	b, rack, err := f.level.Position()
	if err != nil {
		t.Fatal(err)
	}
	_, result, err := rules.Evaluate(lang, b, rack, inputOf(f.best))
	if err != nil {
		t.Fatal(err)
	}
	// The old dictionaries know only the words of the best move.
	words := []string{}
	for _, w := range rules.WordsOf(result) {
		words = append(words, w.Word)
	}
	ids := languagestest.Archive(t,
		languagestest.Dictionary{Language: language.DE, Words: words, SupersededAt: syncNow.Add(-30 * 24 * time.Hour)},
		languagestest.Dictionary{Language: language.DE, Words: append(words, "ZZZ"), SupersededAt: syncNow.Add(-100 * 24 * time.Hour)},
	)
	recent, expired := ids[0], ids[1]
	played := syncNow.Add(-40 * 24 * time.Hour)

	withRecent := f.attempt("a", f.best, played)
	withRecent.DictionaryID = recent
	weakWithRecent := f.attempt("b", f.worst, played)
	weakWithRecent.DictionaryID = recent
	withExpired := f.attempt("c", f.best, played)
	withExpired.DictionaryID = expired

	r := f.sync(t, withRecent, weakWithRecent, withExpired)
	if r[0].Status != SyncAccepted || r[0].Score != f.best.Score {
		t.Fatalf("a move valid with the dictionary it was played with must be accepted, got %+v", r[0])
	}
	if r[1].Status != SyncRejected || r[1].Code != rules.CodeInvalidWord {
		t.Fatalf("a move with words the old dictionary did not know must be rejected, got %+v", r[1])
	}
	if r[2].Status != SyncRejected || r[2].Code != CodeDictionaryExpired {
		t.Fatalf("expected an expired dictionary, got %+v", r[2])
	}
}

func TestScoresSince(t *testing.T) {
	t.Parallel()
	f := newSyncFixture(t)
	f.sync(t, f.attempt("a", f.worst, syncNow.Add(-time.Hour)))

	page, err := f.s.ScoresSince(f.ctx, f.me, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Changes) != 1 || page.More || page.Changes[0].Best.Score != f.worst.Score || !page.Cursor.Equal(syncNow) {
		t.Fatalf("expected the one score, got %+v", page)
	}

	// Nothing changed since the cursor.
	again, err := f.s.ScoresSince(f.ctx, f.me, page.Cursor)
	if err != nil || len(again.Changes) != 0 || !again.Cursor.Equal(page.Cursor) {
		t.Fatalf("expected no changes, got %+v, %v", again, err)
	}

	// A weaker attempt later still counts as a change: the attempts went up.
	f.s.now = func() time.Time { return syncNow.Add(time.Minute) }
	f.sync(t, f.attempt("b", f.worst, syncNow))
	changed, err := f.s.ScoresSince(f.ctx, f.me, page.Cursor)
	if err != nil || len(changed.Changes) != 1 || changed.Changes[0].Best.Attempts != 2 {
		t.Fatalf("expected the changed attempts, got %+v, %v", changed, err)
	}
}
