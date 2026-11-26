package level

import "testing"

func TestReward(t *testing.T) {
	t.Parallel()
	tests := []struct {
		rewarded, current Medal
		want              Medal
		coins             int
	}{
		{MedalNone, MedalNone, MedalNone, 0},
		{MedalNone, MedalBronze, MedalBronze, 1},
		{MedalNone, MedalGold, MedalGold, 3},
		{MedalNone, MedalChampion, MedalChampion, 5},
		{MedalBronze, MedalGold, MedalGold, 2},
		{MedalGold, MedalChampion, MedalChampion, 2},
		{MedalGold, MedalGold, MedalGold, 0},
		{MedalGold, MedalBronze, MedalGold, 0},
		{Medal("unknown"), MedalSilver, MedalSilver, 2},
	}
	for _, tt := range tests {
		got, coins := Reward(tt.rewarded, tt.current)
		if got != tt.want || coins != tt.coins {
			t.Errorf("Reward(%s, %s) = %s, %d, want %s, %d", tt.rewarded, tt.current, got, coins, tt.want, tt.coins)
		}
	}
}
