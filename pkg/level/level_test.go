package level

import (
	"errors"
	"testing"

)

func TestMedal(t *testing.T) {
	th := Thresholds{Bronze: 10, Silver: 20, Gold: 30, Champion: 40}
	cases := map[int]Medal{
		0: MedalNone, 9: MedalNone, 10: MedalBronze, 19: MedalBronze, 20: MedalSilver,
		30: MedalGold, 39: MedalGold, 40: MedalChampion, 99: MedalChampion,
	}
	for score, want := range cases {
		if got := th.Medal(score); got != want {
			t.Errorf("score %d: got %s, want %s", score, got, want)
		}
	}
}

func TestRate(t *testing.T) {
	opts := DefaultOptions()
	opts.MinMoves = 10
	opts.MinDistinctScores = 5
	opts.MinBestScore = 10

	scores := []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 15, 18, 20, 25, 30, 4, 4, 5, 6, 3, 2}
	th, err := Rate(scores, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !th.Valid() || th.Champion != 30 {
		t.Fatalf("unexpected thresholds %+v", th)
	}

	if _, err := Rate(scores[:5], opts); !errors.Is(err, ErrRejected) {
		t.Fatalf("too few moves must be rejected, got %v", err)
	}
	// Bronze and silver both land on the many moves worth 5.
	same := []int{6, 7, 8, 9, 30}
	for range 20 {
		same = append(same, 5)
	}
	if _, err := Rate(same, opts); !errors.Is(err, ErrRejected) {
		t.Fatalf("equal thresholds must be rejected, got %v", err)
	}
}

