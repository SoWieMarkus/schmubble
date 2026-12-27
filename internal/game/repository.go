package game

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/internal/user"
	"github.com/SoWieMarkus/schmubble/pkg/assist"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// repository loads and saves games. All methods take the queries of the
// surrounding transaction, so a whole request works on one consistent state.
type repository struct {
	st *store.Store
}

func newRepository(st *store.Store) *repository {
	return &repository{st: st}
}

func (r *repository) inTx(ctx context.Context, fn func(q *store.Queries) error) error {
	return r.st.InTx(ctx, fn)
}

// newPlayer describes a seat of a game to create.
type newPlayer struct {
	userID   *int64
	botLevel *BotLevel
	botID    *string
	accepted bool
}

// create stores a new game. It is played with the current dictionary of
// lang until it ends.
func (r *repository) create(ctx context.Context, q *store.Queries, lang *language.Language, layout string, mode match.Mode, createdBy int64, seats []newPlayer, opts assist.Options, now time.Time) (int64, error) {
	g, err := q.CreateGame(ctx, store.CreateGameParams{
		Language:         string(lang.Code),
		Dictionary:       lang.DictionaryID,
		Board:            layout,
		Mode:             string(mode),
		CreatedBy:        &createdBy,
		AssistMoveRating: boolInt(opts.MoveRating),
		AssistNoMove:     boolInt(opts.NoMove),
		Now:              now,
	})
	if err != nil {
		return 0, fmt.Errorf("create game: %w", err)
	}
	for seat, s := range seats {
		status := invitePending
		if s.accepted {
			status = inviteAccepted
		}
		var level *string
		if s.botLevel != nil {
			l := string(*s.botLevel)
			level = &l
		}
		if _, err := q.CreateGamePlayer(ctx, store.CreateGamePlayerParams{
			GameID:       g.ID,
			Seat:         int64(seat),
			UserID:       s.userID,
			BotLevel:     level,
			BotID:        s.botID,
			InviteStatus: status,
			Active:       1,
		}); err != nil {
			return 0, fmt.Errorf("create game player: %w", err)
		}
	}
	return g.ID, nil
}

// gameLanguage returns the language of g with the dictionary the game is
// played with. Games without a dictionary id predate dictionary ids and use
// the current dictionary, as do games whose dictionary is no longer in the
// archive.
func gameLanguage(g store.Game) (*language.Language, error) {
	code := language.Code(g.Language)
	if g.Dictionary == "" {
		lang, err := languages.GetLanguage(code)
		if err != nil {
			return nil, fmt.Errorf("game %d: %w", g.ID, err)
		}
		return lang, nil
	}
	lang, err := languages.GetLanguageWithDictionary(code, g.Dictionary)
	if errors.Is(err, languages.ErrDictionaryNotFound) {
		slog.Warn("dictionary of game not found, using the current one", "game", g.ID, "dictionary", g.Dictionary)
		lang, err = languages.GetLanguage(code)
	}
	if err != nil {
		return nil, fmt.Errorf("game %d: %w", g.ID, err)
	}
	return lang, nil
}

// load reads a game with players, users and moves.
func (r *repository) load(ctx context.Context, q *store.Queries, id int64) (*state, error) {
	g, err := q.GetGame(ctx, id)
	if store.IsNotFound(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get game: %w", err)
	}
	lang, err := gameLanguage(g)
	if err != nil {
		return nil, err
	}
	bag, err := tiles.DecodeBag(g.Bag)
	if err != nil {
		return nil, fmt.Errorf("game %d: %w", id, err)
	}
	st := &state{game: g, lang: lang, bag: bag}

	rows, err := q.ListGamePlayers(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list game players: %w", err)
	}
	users, err := r.users(ctx, q, rows)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		rack, err := tiles.DecodeRack(row.Rack)
		if err != nil {
			return nil, fmt.Errorf("game %d player %d: %w", id, row.ID, err)
		}
		p := &player{row: row, rack: rack}
		if row.UserID != nil {
			if u, ok := users[*row.UserID]; ok {
				p.user = &u
			}
		}
		st.players = append(st.players, p)
	}

	moves, err := q.ListMoves(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list moves: %w", err)
	}
	for _, row := range moves {
		m := &move{row: row}
		if err := json.Unmarshal([]byte(row.Words), &m.words); err != nil {
			return nil, fmt.Errorf("game %d move %d words: %w", id, row.TurnNumber, err)
		}
		st.moves = append(st.moves, m)
	}
	return st, nil
}

// users loads the accounts of the given players by id.
func (r *repository) users(ctx context.Context, q *store.Queries, rows []store.GamePlayer) (map[int64]user.User, error) {
	ids := []int64{}
	for _, row := range rows {
		if row.UserID != nil {
			ids = append(ids, *row.UserID)
		}
	}
	result := map[int64]user.User{}
	if len(ids) == 0 {
		return result, nil
	}
	users, err := q.ListUsersByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	for _, u := range users {
		result[u.ID] = user.FromStore(u)
	}
	return result, nil
}

// save writes the changed state back. It fails with ErrGameChanged when the
// game was changed since it was loaded.
func (r *repository) save(ctx context.Context, q *store.Queries, st *state, now time.Time) error {
	n, err := q.UpdateGame(ctx, store.UpdateGameParams{
		ID:               st.game.ID,
		Version:          st.game.Version,
		Bag:              st.bag.Encode(),
		State:            st.game.State,
		CurrentTurnOrder: st.game.CurrentTurnOrder,
		StartedAt:        st.game.StartedAt,
		TurnStartedAt:    st.game.TurnStartedAt,
		FinishedAt:       st.game.FinishedAt,
		Now:              now,
	})
	if err != nil {
		return fmt.Errorf("update game: %w", err)
	}
	if n == 0 {
		return ErrChanged
	}
	st.game.Version++
	st.game.UpdatedAt = now

	for _, p := range st.players {
		p.row.Rack = p.rack.Encode()
		if err := q.UpdateGamePlayer(ctx, store.UpdateGamePlayerParams{
			ID:              p.row.ID,
			InviteStatus:    p.row.InviteStatus,
			Active:          p.row.Active,
			TurnOrder:       p.row.TurnOrder,
			Rack:            p.row.Rack,
			Score:           p.row.Score,
			FinalAdjustment: p.row.FinalAdjustment,
			Won:             p.row.Won,
		}); err != nil {
			return fmt.Errorf("update game player: %w", err)
		}
	}
	if err := awardXP(ctx, q, st); err != nil {
		return err
	}

	for _, m := range st.newMoves {
		words, err := json.Marshal(m.words)
		if err != nil {
			return fmt.Errorf("encode words: %w", err)
		}
		m.row.Words = string(words)
		if err := q.CreateMove(ctx, store.CreateMoveParams{
			GameID:       m.row.GameID,
			GamePlayerID: m.row.GamePlayerID,
			TurnNumber:   m.row.TurnNumber,
			Type:         m.row.Type,
			Payload:      m.row.Payload,
			Score:        m.row.Score,
			Words:        m.row.Words,
			Rack:         m.row.Rack,
			Now:          now,
		}); err != nil {
			return fmt.Errorf("create move: %w", err)
		}
	}
	st.moves = append(st.moves, st.newMoves...)
	st.newMoves = nil
	return nil
}

// summaries loads the games of a user with their players for list views.
func (r *repository) summaries(ctx context.Context, userID int64, states []string) ([]*state, error) {
	games, err := r.st.ListGamesOfUser(ctx, store.ListGamesOfUserParams{UserID: &userID, States: states})
	if err != nil {
		return nil, fmt.Errorf("list games: %w", err)
	}
	if len(games) == 0 {
		return []*state{}, nil
	}
	ids := make([]int64, len(games))
	byID := make(map[int64]*state, len(games))
	result := make([]*state, len(games))
	for i, g := range games {
		ids[i] = g.ID
		st := &state{game: g}
		byID[g.ID] = st
		result[i] = st
	}
	rows, err := r.st.ListPlayersOfGames(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list players: %w", err)
	}
	users, err := r.users(ctx, r.st.Queries, rows)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		rack, err := tiles.DecodeRack(row.Rack)
		if err != nil {
			return nil, fmt.Errorf("game %d player %d: %w", row.GameID, row.ID, err)
		}
		p := &player{row: row, rack: rack}
		if row.UserID != nil {
			if u, ok := users[*row.UserID]; ok {
				p.user = &u
			}
		}
		byID[row.GameID].players = append(byID[row.GameID].players, p)
	}
	return result, nil
}

func (r *repository) gamesWaitingForBot(ctx context.Context) ([]int64, error) {
	ids, err := r.st.ListGamesWaitingForBot(ctx)
	if err != nil {
		return nil, fmt.Errorf("list games waiting for bot: %w", err)
	}
	return ids, nil
}

func (r *repository) activeGameIDs(ctx context.Context, userID int64) ([]int64, error) {
	ids, err := r.st.ListActiveGameIDsOfUser(ctx, &userID)
	if err != nil {
		return nil, fmt.Errorf("list active games: %w", err)
	}
	return ids, nil
}

func (r *repository) coPlayerIDs(ctx context.Context, userID int64) ([]int64, error) {
	ids, err := r.st.ListCoPlayerIDsOfUser(ctx, &userID)
	if err != nil {
		return nil, fmt.Errorf("list co-players: %w", err)
	}
	return ids, nil
}

// activeGameCount counts the waiting and running games userID takes part in,
// pending invitations included.
func (r *repository) activeGameCount(ctx context.Context, q *store.Queries, userID int64) (int64, error) {
	n, err := q.CountActiveGamesOfUser(ctx, &userID)
	if err != nil {
		return 0, fmt.Errorf("count active games: %w", err)
	}
	return n, nil
}

func (r *repository) overdueGameIDs(ctx context.Context, cutoff time.Time) ([]int64, error) {
	ids, err := r.st.ListOverdueGames(ctx, &cutoff)
	if err != nil {
		return nil, fmt.Errorf("list overdue games: %w", err)
	}
	return ids, nil
}
