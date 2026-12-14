package game

import (
	"context"
	"sync"
	"time"

	"github.com/SoWieMarkus/schmubble/pkg/match"
)

// Emotes are the reactions players can send each other in a running game,
// in the order the apps show them. The keys are part of the API, the apps
// map them to emojis. Usage is counted per key, see metrics.Emote, so rarely
// used ones can be swapped out.
var Emotes = []string{
	"clown",     // 🤡
	"skull",     // 💀
	"party",     // 🎉
	"smirk",     // 😏
	"fire",      // 🔥
	"thumbsup",  // 👍
	"mindblown", // 🤯
	"muscle",    // 💪
	"hearteyes", // 😍
}

// EmoteCooldown is how long a player waits between two emotes.
const EmoteCooldown = 3 * time.Second

// ValidEmote reports whether key is one of Emotes.
func ValidEmote(key string) bool {
	for _, e := range Emotes {
		if e == key {
			return true
		}
	}
	return false
}

// Emoter pushes emotes to users. Emotes are not stored, only players with
// a live connection see them.
type Emoter interface {
	GameEmote(userIDs []int64, gameID, playerID int64, emote string)
}

// SetEmoter connects the service to live emotes.
func (s *Service) SetEmoter(e Emoter) { s.emoter = e }

// emoteLimiter remembers when each player last sent an emote.
type emoteLimiter struct {
	mu   sync.Mutex
	last map[int64]time.Time
}

func newEmoteLimiter() *emoteLimiter {
	return &emoteLimiter{last: map[int64]time.Time{}}
}

// allow records an emote of playerID at now unless the last one was less
// than EmoteCooldown ago. Old entries are dropped on the way so the map
// stays small.
func (l *emoteLimiter) allow(playerID int64, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if last, ok := l.last[playerID]; ok && now.Sub(last) < EmoteCooldown {
		return false
	}
	for id, t := range l.last {
		if now.Sub(t) >= EmoteCooldown {
			delete(l.last, id)
		}
	}
	l.last[playerID] = now
	return true
}

// Emote sends a reaction of userID to the other human players of a
// running game.
func (s *Service) Emote(ctx context.Context, userID, gameID int64, emote string) error {
	if !ValidEmote(emote) {
		return ErrInvalidEmote
	}
	st, err := s.repo.load(ctx, s.repo.st.Queries, gameID)
	if err != nil {
		return err
	}
	p := st.playerByUser(userID)
	if p == nil {
		return ErrNotAPlayer
	}
	if st.game.State != string(match.GameStateInProgress) {
		return ErrNotInProgress
	}
	if !s.emoteLimit.allow(p.row.ID, s.now()) {
		return ErrEmoteTooFast
	}
	others := []int64{}
	for _, id := range st.humanUserIDs() {
		if id != userID {
			others = append(others, id)
		}
	}
	s.emoter.GameEmote(others, gameID, p.row.ID, emote)
	s.metrics.Emote(emote)
	return nil
}

type noEmotes struct{}

func (noEmotes) GameEmote([]int64, int64, int64, string) {}
