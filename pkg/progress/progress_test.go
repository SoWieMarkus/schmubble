package progress

import "testing"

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
	easy, medium, hard := Opponent{BotLevel: "easy"}, Opponent{BotLevel: "medium"}, Opponent{BotLevel: "hard"}
	tests := []struct {
		name      string
		won       bool
		finished  bool
		opponents []Opponent
		assisted  bool
		want      int
	}{
		{"lost", false, true, []Opponent{hard}, false, 10},
		{"gave up", false, false, []Opponent{hard}, false, 0},
		{"won vs easy", true, true, []Opponent{easy}, false, 30},
		{"won vs medium", true, true, []Opponent{medium}, false, 50},
		{"won vs hard", true, true, []Opponent{hard}, false, 90},
		{"won vs human", true, true, []Opponent{human}, false, 70},
		{"strongest counts", true, true, []Opponent{easy, human, hard}, false, 90},
		{"assisted win", true, true, []Opponent{easy}, true, 15},
		{"assisted loss", false, true, []Opponent{easy}, true, 5},
	}
	for _, tt := range tests {
		if got := GameXP(tt.won, tt.finished, tt.opponents, tt.assisted); got != tt.want {
			t.Errorf("%s: GameXP = %d, want %d", tt.name, got, tt.want)
		}
	}
}
