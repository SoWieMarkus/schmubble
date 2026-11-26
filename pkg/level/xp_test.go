package level

import "testing"

func TestReward(t *testing.T) {
	t.Parallel()
	tests := []struct {
		rewarded, current Medal
		want              Medal
		xp                int
	}{
		{MedalNone, MedalNone, MedalNone, 0},
		{MedalNone, MedalBronze, MedalBronze, 20},
		{MedalNone, MedalGold, MedalGold, 60},
		{MedalNone, MedalChampion, MedalChampion, 100},
		{MedalBronze, MedalGold, MedalGold, 40},
		{MedalGold, MedalChampion, MedalChampion, 40},
		{MedalGold, MedalGold, MedalGold, 0},
		{MedalGold, MedalBronze, MedalGold, 0},
		{Medal("unknown"), MedalSilver, MedalSilver, 40},
	}
	for _, tt := range tests {
		got, xp := Reward(tt.rewarded, tt.current)
		if got != tt.want || xp != tt.xp {
			t.Errorf("Reward(%s, %s) = %s, %d, want %s, %d", tt.rewarded, tt.current, got, xp, tt.want, tt.xp)
		}
	}
}
