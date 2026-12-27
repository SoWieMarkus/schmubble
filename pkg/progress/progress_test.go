package progress

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/pkg/match"
)

func TestTotalFor(t *testing.T) {
	t.Parallel()
	tests := map[int]int{0: 0, 1: 0, 2: 100, 3: 220, 4: 360, 50: 28420}
	for level, want := range tests {
		if got := TotalFor(level); got != want {
			t.Errorf("TotalFor(%d) = %d, want %d", level, got, want)
		}
	}
	for level := 1; level < MaxLevel; level++ {
		if TotalFor(level+1)-TotalFor(level) != Step(level) {
			t.Errorf("step %d does not match the totals", level)
		}
	}
}

func TestLevel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		xp   int
		want Info
	}{
		{0, Info{XP: 0, Level: 1, LevelStart: 0, NextLevel: 100}},
		{99, Info{XP: 99, Level: 1, LevelStart: 0, NextLevel: 100}},
		{100, Info{XP: 100, Level: 2, LevelStart: 100, NextLevel: 220}},
		{219, Info{XP: 219, Level: 2, LevelStart: 100, NextLevel: 220}},
		{28419, Info{XP: 28419, Level: 49, LevelStart: TotalFor(49), NextLevel: 28420}},
		{28420, Info{XP: 28420, Level: 50, LevelStart: 28420, NextLevel: 0}},
		{1_000_000, Info{XP: 1_000_000, Level: 50, LevelStart: 28420, NextLevel: 0}},
	}
	for _, tt := range tests {
		if got := Level(tt.xp); got != tt.want {
			t.Errorf("Level(%d) = %+v, want %+v", tt.xp, got, tt.want)
		}
	}
}

func TestGameXP(t *testing.T) {
	t.Parallel()
	human := Opponent{}
	easy, medium, hard, expert := Opponent{BotLevel: "easy"}, Opponent{BotLevel: "medium"}, Opponent{BotLevel: "hard"}, Opponent{BotLevel: "expert"}
	tests := []struct {
		name      string
		won       bool
		finished  bool
		opponents []Opponent
		bingos    int
		assisted  bool
		want      int
	}{
		{"lost", false, true, []Opponent{hard}, 0, false, 10},
		{"gave up", false, false, []Opponent{hard}, 0, false, 0},
		{"won vs easy", true, true, []Opponent{easy}, 0, false, 30},
		{"won vs medium", true, true, []Opponent{medium}, 0, false, 50},
		{"won vs hard", true, true, []Opponent{hard}, 0, false, 70},
		{"won vs expert", true, true, []Opponent{expert}, 0, false, 110},
		{"won vs human", true, true, []Opponent{human}, 0, false, 70},
		{"strongest counts", true, true, []Opponent{easy, human, expert}, 0, false, 110},
		{"assisted win", true, true, []Opponent{easy}, 0, true, 15},
		{"assisted loss", false, true, []Opponent{easy}, 0, true, 5},
		{"bingo", false, true, []Opponent{easy}, 1, false, 20},
		{"two bingos and a win", true, true, []Opponent{human}, 2, false, 90},
		{"assisted bingo", false, true, []Opponent{easy}, 1, true, 10},
		{"bingo but gave up", false, false, []Opponent{easy}, 1, false, 0},
	}
	for _, tt := range tests {
		if got := GameXP(match.ModeClassic, tt.won, tt.finished, tt.opponents, tt.bingos, tt.assisted); got != tt.want {
			t.Errorf("%s: GameXP = %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestGameXPByMode(t *testing.T) {
	t.Parallel()
	expert := []Opponent{{BotLevel: "expert"}}
	tests := []struct {
		mode     match.Mode
		won      bool
		bingos   int
		assisted bool
		want     int
	}{
		{match.ModeBlitz, false, 0, false, 5},
		{match.ModeBlitz, true, 0, false, 55},
		{match.ModeBlitz, true, 1, false, 65},
		{match.ModeMarathon, false, 0, false, 20},
		{match.ModeMarathon, true, 0, false, 220},
		{match.ModeMarathon, true, 1, true, 115},
	}
	for _, tt := range tests {
		if got := GameXP(tt.mode, tt.won, true, expert, tt.bingos, tt.assisted); got != tt.want {
			t.Errorf("%+v: GameXP = %d", tt, got)
		}
	}
}

func TestDailyXP(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ score, solution, want int }{
		{64, 64, 50},
		{32, 64, 25},
		{63, 64, 49},
		{1, 64, 1},
		{0, 64, 0},
		{10, 0, 0},
		{70, 64, 50},
	} {
		if got := DailyXP(c.score, c.solution); got != c.want {
			t.Errorf("DailyXP(%d, %d) = %d, want %d", c.score, c.solution, got, c.want)
		}
	}
}
