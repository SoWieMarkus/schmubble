package game

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/SoWieMarkus/gokit/apperr"

	"github.com/SoWieMarkus/schmubble/internal/meta"
	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/internal/platform/store/storetest"
	"github.com/SoWieMarkus/schmubble/pkg/assist"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// everyoneIsFriends lets tests invite anybody.
type everyoneIsFriends struct{}

func (everyoneIsFriends) AreFriends(context.Context, int64, int64) (bool, error) { return true, nil }

type nobodyIsFriends struct{}

func (nobodyIsFriends) AreFriends(context.Context, int64, int64) (bool, error) { return false, nil }

type recorder struct {
	mu        sync.Mutex
	events    []Event
	recipient map[string][]int64
	scheduled []int64
}

func (r *recorder) GameEvent(ids []int64, e Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, e)
	if r.recipient == nil {
		r.recipient = map[string][]int64{}
	}
	r.recipient[e.Kind] = ids
}

func (r *recorder) Schedule(id int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.scheduled = append(r.scheduled, id)
}

func (r *recorder) kinds() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	kinds := make([]string, len(r.events))
	for i, e := range r.events {
		kinds[i] = e.Kind
	}
	return kinds
}

type fixture struct {
	t   *testing.T
	ctx context.Context
	st  *store.Store
	svc *Service
	rec *recorder
}

func newFixture(t *testing.T, friends FriendChecker) *fixture {
	t.Helper()
	st := storetest.New(t)
	svc := NewService(st, friends, metrics.New("test", nil))
	rec := &recorder{}
	svc.SetNotifier(rec)
	svc.SetBotScheduler(rec)
	svc.seed = func() int64 { return 42 }
	svc.first = func() uint64 { return 0 } // the creator moves first
	svc.now = func() time.Time { return time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC) }
	return &fixture{t: t, ctx: context.Background(), st: st, svc: svc, rec: rec}
}

func (f *fixture) user(name string) int64 {
	return storetest.User(f.t, f.st, name).ID
}

// setRack replaces the rack of a player and tops the bag up with the tiles
// taken from it, so tests can play known words.
func (f *fixture) setRack(gameID, userID int64, rack tiles.Rack) {
	f.t.Helper()
	rows, err := f.st.ListGamePlayers(f.ctx, gameID)
	if err != nil {
		f.t.Fatal(err)
	}
	for _, row := range rows {
		if row.UserID == nil || *row.UserID != userID {
			continue
		}
		row.Rack = rack.Encode()
		if err := f.st.UpdateGamePlayer(f.ctx, store.UpdateGamePlayerParams{
			ID: row.ID, InviteStatus: row.InviteStatus, Active: row.Active, TurnOrder: row.TurnOrder,
			Rack: row.Rack, Score: row.Score, FinalAdjustment: row.FinalAdjustment, Won: row.Won,
		}); err != nil {
			f.t.Fatal(err)
		}
		return
	}
	f.t.Fatalf("user %d is not in game %d", userID, gameID)
}

func (f *fixture) view(userID, gameID int64) GameResponse {
	f.t.Helper()
	v, err := f.svc.View(f.ctx, userID, gameID)
	if err != nil {
		f.t.Fatal(err)
	}
	return v.Response()
}

func word(letters string) tiles.Rack {
	scores := map[rune]int{'H': 2, 'A': 1, 'U': 1, 'S': 1, 'E': 1, 'N': 1, 'Q': 10, 'X': 8}
	rack := tiles.Rack{}
	for _, r := range letters {
		if r == '*' {
			rack = append(rack, tiles.Joker())
			continue
		}
		rack = append(rack, tiles.NewTile(r, scores[r]))
	}
	return rack
}

func row(r int, startColumn int, letters string) []PlacementInput {
	placements := []PlacementInput{}
	for i, l := range letters {
		placements = append(placements, PlacementInput{Row: r, Column: startColumn + i, Letter: string(l)})
	}
	return placements
}

func TestCreateValidation(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nobodyIsFriends{})
	me, other := f.user("markus"), f.user("anna")

	cases := []struct {
		name      string
		lang      string
		opponents []Opponent
		want      error
	}{
		{"unknown language", "xx", []Opponent{{Bot: "bot-easy"}}, meta.ErrLanguageNotFound},
		{"no opponent", "de", nil, ErrNotEnoughPlayers},
		{"too many", "de", []Opponent{{Bot: "bot-easy"}, {Bot: "bot-easy"}, {Bot: "bot-easy"}, {Bot: "bot-easy"}}, ErrTooManyPlayers},
		{"not a friend", "de", []Opponent{{UserID: other}}, ErrInviteNotFriend},
		{"myself", "de", []Opponent{{UserID: me}}, ErrDuplicatePlayer},
		{"same bot twice", "de", []Opponent{{Bot: "bot-easy"}, {Bot: "bot-easy"}}, ErrDuplicatePlayer},
	}
	for _, c := range cases {
		if _, err := f.svc.Create(f.ctx, me, c.lang, "", c.opponents, assist.Options{}); !errors.Is(err, c.want) {
			t.Errorf("%s: expected %v, got %v", c.name, c.want, err)
		}
	}
	var domainErr *apperr.Error
	if _, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{Bot: "genius"}}, assist.Options{}); !errors.As(err, &domainErr) || domainErr.Code != "unknown_bot" {
		t.Errorf("unknown bot: got %v", err)
	}
	if _, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{Bot: "pip"}}, assist.Options{}); !errors.As(err, &domainErr) || domainErr.Code != "bot_unavailable" {
		t.Errorf("retired bot: got %v", err)
	}
	f.svc.now = func() time.Time { return time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC) }
	if _, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{Bot: "christmas"}}, assist.Options{}); !errors.As(err, &domainErr) || domainErr.Code != "bot_unavailable" {
		t.Errorf("bot out of season: got %v", err)
	}
	f.svc.now = func() time.Time { return time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC) }
	if _, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{Bot: "christmas"}}, assist.Options{}); err != nil {
		t.Errorf("bot in season: got %v", err)
	}
}

func TestCreateOnBoardPreset(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nobodyIsFriends{})
	me := f.user("markus")

	var domainErr *apperr.Error
	if _, err := f.svc.Create(f.ctx, me, "en", "nowhere", []Opponent{{Bot: "bot-easy"}}, assist.Options{}); !errors.As(err, &domainErr) || domainErr.Code != "unknown_board" {
		t.Fatalf("unknown board: got %v", err)
	}
	id, err := f.svc.Create(f.ctx, me, "en", "duel", []Opponent{{Bot: "bot-easy"}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}
	g := f.view(me, id)
	if g.Board.Width != 19 || g.Board.Height != 11 || g.Board.Layout[5][4] != 'S' {
		t.Fatalf("expected the duel board, got %+v", g.Board)
	}
}

func TestGameWithBotsStartsRightAway(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nobodyIsFriends{})
	me := f.user("markus")

	id, err := f.svc.Create(f.ctx, me, "en", "", []Opponent{{Bot: "bot-hard"}, {Bot: "bot-easy"}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}
	g := f.view(me, id)
	if g.State != string(match.GameStateInProgress) || len(g.Players) != 3 {
		t.Fatalf("expected a running game with three players, got %s with %d", g.State, len(g.Players))
	}
	if len(g.Rack) != match.RackSize || g.BagCount != 100-3*match.RackSize {
		t.Fatalf("expected a full rack and 79 tiles in the bag, got %d and %d", len(g.Rack), g.BagCount)
	}
	if g.CurrentPlayerID == nil || *g.CurrentPlayerID != g.MyPlayerID {
		t.Fatalf("the creator moves first")
	}
	if g.Board.Width != 15 || len(g.Board.Layout) != 15 || g.Board.Layout[7][7] != 'S' {
		t.Fatalf("expected the default board, got %+v", g.Board)
	}
	for _, p := range g.Players[1:] {
		if p.Bot == "" || p.User != nil || p.RackCount != match.RackSize {
			t.Fatalf("unexpected bot player %+v", p)
		}
	}
	if p := g.Players[1]; p.Bot != BotHard || p.BotID != "bot-hard" || p.BotName != "Hard Bot" {
		t.Fatalf("expected Hard Bot playing hard, got %+v", p)
	}
}

func TestInvitations(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna, ben := f.user("markus"), f.user("anna"), f.user("ben")

	id, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{UserID: anna}, {UserID: ben}, {Bot: "bot-medium"}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.rec.recipient[EventInvited]; len(got) != 2 {
		t.Fatalf("anna and ben must be invited, got %v", got)
	}
	if g := f.view(anna, id); g.State != string(match.GameStateWaitingForPlayers) || len(g.Rack) != 0 {
		t.Fatalf("game must wait for answers, got %s", g.State)
	}
	if err := f.svc.Decline(f.ctx, me, id); !errors.Is(err, ErrInviteNotPending) {
		t.Fatalf("creator has no pending invitation, got %v", err)
	}
	if _, err := f.svc.Preview(f.ctx, anna, id, row(7, 7, "AB")); !errors.Is(err, ErrNotInProgress) {
		t.Fatalf("preview before start: %v", err)
	}

	if err := f.svc.Accept(f.ctx, anna, id); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Accept(f.ctx, anna, id); !errors.Is(err, ErrInviteNotPending) {
		t.Fatalf("second answer: %v", err)
	}
	if err := f.svc.Decline(f.ctx, ben, id); err != nil {
		t.Fatal(err)
	}

	g := f.view(me, id)
	if g.State != string(match.GameStateInProgress) {
		t.Fatalf("game must start once everybody answered, got %s", g.State)
	}
	if g.Players[2].Active || g.Players[2].RackCount != 0 || g.BagCount != 102-3*7 {
		t.Fatalf("ben declined and gets no tiles: %+v, bag %d", g.Players[2], g.BagCount)
	}
	if kinds := f.rec.kinds(); kinds[len(kinds)-1] != EventStarted {
		t.Fatalf("expected a started event last, got %v", kinds)
	}
	if err := f.svc.Cancel(f.ctx, me, id); !errors.Is(err, ErrNotWaiting) {
		t.Fatalf("cancel after start: %v", err)
	}
	if _, err := f.svc.View(f.ctx, f.user("stranger"), id); !errors.Is(err, ErrNotAPlayer) {
		t.Fatalf("strangers must not see the game: %v", err)
	}
}

type presence map[int64]bool

func (p presence) IsOnline(id int64) bool { return p[id] }

func TestPresenceOfPlayers(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna, ben := f.user("markus"), f.user("anna"), f.user("ben")
	f.svc.SetPresence(presence{anna: true})

	id, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{UserID: anna}, {UserID: ben}, {Bot: "bot-medium"}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Decline(f.ctx, ben, id); err != nil {
		t.Fatal(err)
	}
	// A cancelled game does not make ben a co-player.
	other, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{UserID: ben}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Cancel(f.ctx, me, other); err != nil {
		t.Fatal(err)
	}

	g := f.view(me, id)
	online := map[int64]*bool{}
	for _, p := range g.Players {
		if p.User != nil {
			online[p.User.ID] = p.Online
		} else if p.Online != nil {
			t.Fatalf("bots have no online flag, got %+v", p)
		}
	}
	if o := online[anna]; o == nil || !*o {
		t.Fatalf("anna must be online, got %v", o)
	}
	if o := online[ben]; o == nil || *o {
		t.Fatalf("ben must be offline, got %v", o)
	}

	if ids, err := f.svc.CoPlayerIDs(f.ctx, me); err != nil || len(ids) != 1 || ids[0] != anna {
		t.Fatalf("only anna plays with markus, got %v %v", ids, err)
	}
	if ids, err := f.svc.CoPlayerIDs(f.ctx, anna); err != nil || len(ids) != 1 || ids[0] != me {
		t.Fatalf("only markus plays with anna, got %v %v", ids, err)
	}
	if ids, err := f.svc.CoPlayerIDs(f.ctx, ben); err != nil || len(ids) != 0 {
		t.Fatalf("ben declined and has no co-players, got %v %v", ids, err)
	}
}

func TestDeclinedByEveryoneIsAbandoned(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna := f.user("markus"), f.user("anna")

	id, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{UserID: anna}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Decline(f.ctx, anna, id); err != nil {
		t.Fatal(err)
	}
	if g := f.view(me, id); g.State != string(match.GameStateAbandoned) || g.FinishedAt == nil {
		t.Fatalf("expected an abandoned game, got %s", g.State)
	}

	id, err = f.svc.Create(f.ctx, me, "de", "", []Opponent{{UserID: anna}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Cancel(f.ctx, anna, id); !errors.Is(err, ErrOnlyCreatorCanCancel) {
		t.Fatalf("only the creator may cancel: %v", err)
	}
	if err := f.svc.Cancel(f.ctx, me, id); err != nil {
		t.Fatal(err)
	}
	if g := f.view(anna, id); g.State != string(match.GameStateAbandoned) {
		t.Fatalf("expected a cancelled game, got %s", g.State)
	}
}

func TestActiveGameLimit(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna := f.user("markus"), f.user("anna")

	ids := []int64{}
	for range MaxActiveGames {
		id, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{Bot: "bot-easy"}}, assist.Options{})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if _, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{Bot: "bot-easy"}}, assist.Options{}); !errors.Is(err, ErrTooManyGames) {
		t.Fatalf("creator over the limit: %v", err)
	}
	if _, err := f.svc.Create(f.ctx, anna, "de", "", []Opponent{{UserID: me}}, assist.Options{}); !errors.Is(err, ErrOpponentTooManyGames) {
		t.Fatalf("inviting a player over the limit: %v", err)
	}

	// A finished game frees a slot, a pending invitation takes it again.
	if err := f.svc.Play(f.ctx, me, ids[0], MoveInput{Type: match.MoveTypeForfeit}); err != nil {
		t.Fatal(err)
	}
	invite, err := f.svc.Create(f.ctx, anna, "de", "", []Opponent{{UserID: me}}, assist.Options{})
	if err != nil {
		t.Fatalf("a finished game must free a slot: %v", err)
	}
	if _, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{Bot: "bot-easy"}}, assist.Options{}); !errors.Is(err, ErrTooManyGames) {
		t.Fatalf("a pending invitation counts: %v", err)
	}

	// A declined invitation frees the slot again.
	if err := f.svc.Decline(f.ctx, me, invite); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{Bot: "bot-easy"}}, assist.Options{}); err != nil {
		t.Fatalf("a declined invitation must not count: %v", err)
	}
}

// startDuel creates a running game of markus against anna, markus moves first.
func startDuel(f *fixture) (me, anna, id int64) {
	f.t.Helper()
	me, anna = f.user("markus"), f.user("anna")
	id, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{UserID: anna}}, assist.Options{})
	if err != nil {
		f.t.Fatal(err)
	}
	if err := f.svc.Accept(f.ctx, anna, id); err != nil {
		f.t.Fatal(err)
	}
	return me, anna, id
}

func TestPreviewCodes(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, _, id := startDuel(f)
	f.setRack(id, me, word("HAUSNE*"))

	cases := []struct {
		name  string
		input []PlacementInput
		code  string
	}{
		{"nothing", nil, CodeNoTiles},
		{"letter not on rack", row(7, 7, "QX"), CodeTileNotInRack},
		{"unknown letter", []PlacementInput{{Row: 7, Column: 7, Letter: "ß"}}, CodeUnknownLetter},
		{"outside", []PlacementInput{{Row: 7, Column: 15, Letter: "H"}}, CodeOutsideBoard},
		{"same cell", []PlacementInput{{Row: 7, Column: 7, Letter: "H"}, {Row: 7, Column: 7, Letter: "A"}}, CodeDuplicateCell},
		{"diagonal", []PlacementInput{{Row: 7, Column: 7, Letter: "H"}, {Row: 8, Column: 8, Letter: "A"}}, CodeNotInLine},
		{"gap", []PlacementInput{{Row: 7, Column: 7, Letter: "H"}, {Row: 7, Column: 9, Letter: "A"}}, CodeNotContiguous},
		{"away from start", row(0, 0, "HAUS"), CodeNotConnected},
		{"single tile", []PlacementInput{{Row: 7, Column: 7, Letter: "H"}}, CodeWordTooShort},
		{"no word", row(7, 7, "SUAH"), CodeInvalidWord},
	}
	for _, c := range cases {
		p, err := f.svc.Preview(f.ctx, me, id, c.input)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if p.Valid || p.Error == nil || p.Error.Code != c.code {
			t.Errorf("%s: expected %s, got %+v", c.name, c.code, p.Error)
		}
	}
	if p, _ := f.svc.Preview(f.ctx, me, id, row(7, 7, "SUAH")); p.Error.Word != "SUAH" {
		t.Errorf("invalid word must be named, got %q", p.Error.Word)
	}

	// HAUS on the start cell (double word): (2+1+1+1)*2.
	p, err := f.svc.Preview(f.ctx, me, id, row(7, 7, "haus"))
	if err != nil || !p.Valid || p.Score != 10 || len(p.Words) != 1 || p.Words[0].Word != "HAUS" {
		t.Fatalf("expected HAUS for 10 points, got %+v %v", p, err)
	}
	// The joker scores nothing: H(2) + joker as A + U + S = 4, doubled.
	joker := row(7, 7, "HAUS")
	joker[1].IsJoker = true
	if p, err := f.svc.Preview(f.ctx, me, id, joker); err != nil || !p.Valid || p.Score != 8 {
		t.Fatalf("expected 8 points with joker, got %+v %v", p, err)
	}
}

func TestPlayMoves(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna, id := startDuel(f)
	f.setRack(id, me, word("HAUSNE*"))

	if err := f.svc.Play(f.ctx, anna, id, MoveInput{Type: match.MoveTypePass}); !errors.Is(err, ErrNotYourTurn) {
		t.Fatalf("anna is not on turn: %v", err)
	}
	var invalid *rules.InvalidMove
	if err := f.svc.Play(f.ctx, me, id, MoveInput{Type: match.MoveTypePlace, Placements: row(0, 0, "HAUS")}); !errors.As(err, &invalid) || invalid.Code != CodeNotConnected {
		t.Fatalf("expected not connected, got %v", err)
	}

	before := f.view(me, id)
	if err := f.svc.Play(f.ctx, me, id, MoveInput{Type: match.MoveTypePlace, Placements: row(7, 7, "HAUS")}); err != nil {
		t.Fatal(err)
	}
	g := f.view(me, id)
	if g.Version != before.Version+1 || g.Players[0].Score != 10 || len(g.Rack) != 7 || g.BagCount != before.BagCount-4 {
		t.Fatalf("unexpected state after HAUS: score %d rack %d bag %d", g.Players[0].Score, len(g.Rack), g.BagCount)
	}
	if len(g.Board.Tiles) != 4 || g.LastMove == nil || g.LastMove.Score != 10 || g.LastMove.Words[0].Word != "HAUS" {
		t.Fatalf("unexpected board or last move: %+v %+v", g.Board.Tiles, g.LastMove)
	}
	if g.CurrentPlayerID == nil || *g.CurrentPlayerID != g.Players[1].ID {
		t.Fatalf("anna must be on turn now")
	}
	if kinds := f.rec.kinds(); kinds[len(kinds)-1] != EventMove {
		t.Fatalf("expected a move event, got %v", kinds)
	}

	// Anna swaps two tiles. Others only learn how many.
	annaRack := f.view(anna, id).Rack
	swap := []TileInput{{Letter: annaRack[0].Letter, IsJoker: annaRack[0].IsJoker}, {Letter: annaRack[1].Letter, IsJoker: annaRack[1].IsJoker}}
	if err := f.svc.Play(f.ctx, anna, id, MoveInput{Type: match.MoveTypeExchange, Exchange: swap}); err != nil {
		t.Fatal(err)
	}
	g = f.view(me, id)
	if g.LastMove.Type != "exchange" || g.LastMove.ExchangedCount != 2 || g.Players[1].RackCount != 7 {
		t.Fatalf("unexpected exchange %+v", g.LastMove)
	}

	if err := f.svc.Play(f.ctx, me, id, MoveInput{Type: match.MoveTypeExchange, Exchange: []TileInput{{Letter: "Q"}}}); !errors.Is(err, ErrTileNotInRack) {
		t.Fatalf("swapping a tile I do not have: %v", err)
	}
	if err := f.svc.Play(f.ctx, me, id, MoveInput{Type: match.MoveTypePass}); err != nil {
		t.Fatal(err)
	}

	v, err := f.svc.View(f.ctx, me, id)
	if err != nil {
		t.Fatal(err)
	}
	if moves := v.Moves(); len(moves) != 3 || moves[0].Type != "place" || moves[2].Type != "pass" {
		t.Fatalf("unexpected history %+v", moves)
	}
}

func TestForfeitOutOfTurnEndsGame(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna, id := startDuel(f)
	f.setRack(id, me, word("HAUSNE*"))
	if err := f.svc.Play(f.ctx, me, id, MoveInput{Type: match.MoveTypePlace, Placements: row(7, 7, "HAUS")}); err != nil {
		t.Fatal(err)
	}

	// Anna is on turn, but markus gives up.
	if err := f.svc.Play(f.ctx, me, id, MoveInput{Type: match.MoveTypeForfeit}); err != nil {
		t.Fatal(err)
	}
	g := f.view(anna, id)
	if g.State != string(match.GameStateCompleted) || !g.Players[1].Won || g.Players[0].Won || g.Players[0].Active {
		t.Fatalf("anna must win after markus forfeits: %+v", g.Players)
	}
	if g.Players[0].FinalAdjustment != 0 {
		t.Fatalf("no rack settlement after a forfeit, got %d", g.Players[0].FinalAdjustment)
	}
	if err := f.svc.Play(f.ctx, anna, id, MoveInput{Type: match.MoveTypePass}); !errors.Is(err, ErrNotInProgress) {
		t.Fatalf("finished game: %v", err)
	}
	if kinds := f.rec.kinds(); kinds[len(kinds)-1] != EventFinished {
		t.Fatalf("expected a finished event, got %v", kinds)
	}
}

func TestConsecutivePassesEndGameWithSettlement(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna, id := startDuel(f)
	for range 2 {
		for _, u := range []int64{me, anna} {
			if err := f.svc.Play(f.ctx, u, id, MoveInput{Type: match.MoveTypePass}); err != nil {
				t.Fatal(err)
			}
		}
	}
	g := f.view(me, id)
	if g.State != string(match.GameStateCompleted) {
		t.Fatalf("four passes end a duel, got %s", g.State)
	}
	for _, p := range g.Players {
		if p.FinalAdjustment >= 0 || p.Score != p.FinalAdjustment {
			t.Fatalf("everybody loses the value of their rack: %+v", p)
		}
	}
}

func TestLeaveAll(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna, running := startDuel(f)
	waitingOwn, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{UserID: anna}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}
	invitedTo, err := f.svc.Create(f.ctx, anna, "de", "", []Opponent{{UserID: me}, {Bot: "bot-easy"}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}

	if err := f.svc.LeaveAll(f.ctx, me); err != nil {
		t.Fatal(err)
	}
	if g := f.view(anna, running); g.State != string(match.GameStateCompleted) || !g.Players[1].Won {
		t.Fatalf("running game must be forfeited: %s", g.State)
	}
	if g := f.view(anna, waitingOwn); g.State != string(match.GameStateAbandoned) {
		t.Fatalf("own waiting game must be cancelled: %s", g.State)
	}
	if g := f.view(anna, invitedTo); g.State != string(match.GameStateInProgress) || g.Players[1].InviteStatus != inviteDeclined {
		t.Fatalf("invitation must be declined and the game start with the bot: %s %+v", g.State, g.Players[1])
	}

	list, err := f.svc.List(f.ctx, anna, FilterFinished)
	if err != nil || len(list) != 2 {
		t.Fatalf("anna has two finished games, got %d %v", len(list), err)
	}
	list, err = f.svc.List(f.ctx, me, FilterActive)
	if err != nil || len(list) != 0 {
		t.Fatalf("markus has no active games left, got %d %v", len(list), err)
	}
}

func TestForfeitOverdueEndsDuel(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna, id := startDuel(f)
	start := f.svc.now()

	g := f.view(me, id)
	if g.ForfeitAt == nil || !g.ForfeitAt.Equal(start.Add(TurnTimeout)) {
		t.Fatalf("expected a deadline %v, got %v", start.Add(TurnTimeout), g.ForfeitAt)
	}
	list, err := f.svc.List(f.ctx, anna, FilterActive)
	if err != nil || len(list) != 1 || list[0].Summary().ForfeitAt == nil {
		t.Fatalf("summary must carry the deadline: %v %v", err, list)
	}

	// Just before the deadline nothing happens.
	f.svc.now = func() time.Time { return start.Add(TurnTimeout - time.Minute) }
	if n, err := f.svc.ForfeitOverdue(f.ctx); err != nil || n != 0 {
		t.Fatalf("too early: n=%d err=%v", n, err)
	}

	f.svc.now = func() time.Time { return start.Add(TurnTimeout + time.Minute) }
	if n, err := f.svc.ForfeitOverdue(f.ctx); err != nil || n != 1 {
		t.Fatalf("expected one forfeited game: n=%d err=%v", n, err)
	}
	g = f.view(anna, id)
	if g.State != string(match.GameStateCompleted) || !g.Players[1].Won || g.Players[0].Active {
		t.Fatalf("anna must win after markus timed out: %+v", g.Players)
	}
	if g.LastMove == nil || g.LastMove.Type != string(match.MoveTypeForfeit) || !g.LastMove.TimedOut {
		t.Fatalf("expected a timed out forfeit, got %+v", g.LastMove)
	}
	if g.ForfeitAt != nil {
		t.Fatalf("finished game has no deadline, got %v", g.ForfeitAt)
	}
	if kinds := f.rec.kinds(); kinds[len(kinds)-1] != EventFinished {
		t.Fatalf("expected a finished event, got %v", kinds)
	}
	// Running it again finds nothing.
	if n, err := f.svc.ForfeitOverdue(f.ctx); err != nil || n != 0 {
		t.Fatalf("second run: n=%d err=%v", n, err)
	}
}

func TestForfeitOverdueKeepsBiggerGameGoing(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna, ben := f.user("markus"), f.user("anna"), f.user("ben")
	id, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{UserID: anna}, {UserID: ben}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []int64{anna, ben} {
		if err := f.svc.Accept(f.ctx, u, id); err != nil {
			t.Fatal(err)
		}
	}
	start := f.svc.now()
	f.svc.now = func() time.Time { return start.Add(TurnTimeout + time.Minute) }
	if n, err := f.svc.ForfeitOverdue(f.ctx); err != nil || n != 1 {
		t.Fatalf("expected one forfeited game: n=%d err=%v", n, err)
	}
	g := f.view(anna, id)
	if g.State != string(match.GameStateInProgress) || g.Players[0].Active {
		t.Fatalf("game must go on without markus: state=%s players=%+v", g.State, g.Players)
	}
	if g.CurrentPlayerID == nil || *g.CurrentPlayerID == g.Players[0].ID {
		t.Fatalf("the turn must pass on, got %v", g.CurrentPlayerID)
	}
	if g.ForfeitAt == nil || !g.ForfeitAt.Equal(f.svc.now().Add(TurnTimeout)) {
		t.Fatalf("the next player gets a fresh deadline, got %v", g.ForfeitAt)
	}
}

// A timed out forfeit once got a turn number one too high, so the next move
// of the game collided with it and the game got stuck.
func TestMoveAfterForfeitOverdue(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nobodyIsFriends{})
	me := f.user("markus")
	id, err := f.svc.Create(f.ctx, me, "en", "", []Opponent{{Bot: "bot-hard"}, {Bot: "bot-easy"}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}
	start := f.svc.now()
	f.svc.now = func() time.Time { return start.Add(TurnTimeout + time.Minute) }
	if n, err := f.svc.ForfeitOverdue(f.ctx); err != nil || n != 1 {
		t.Fatalf("expected one forfeited game: n=%d err=%v", n, err)
	}

	turn, err := f.svc.BotTurn(f.ctx, id)
	if err != nil || turn == nil {
		t.Fatalf("a bot must be on turn: %v %v", turn, err)
	}
	if err := f.svc.PlayBot(f.ctx, turn, MoveInput{Type: match.MoveTypePass}); err != nil {
		t.Fatalf("the bot must be able to move after the forfeit: %v", err)
	}

	moves, err := f.st.ListMoves(f.ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(moves) != 2 {
		t.Fatalf("expected two moves, got %d", len(moves))
	}
	for i, m := range moves {
		if m.TurnNumber != int64(i) {
			t.Fatalf("move %d has turn number %d", i, m.TurnNumber)
		}
	}
}
