package progress

import "math"

// DailyMaxXP is paid for the best possible move of a daily challenge.
const DailyMaxXP = 50

// DailyXP is the XP a daily challenge pays for a best move of score when the
// best possible move scores solution: DailyMaxXP times the share reached,
// rounded. It is paid once the day is over, so it does not reveal the
// solution while the challenge runs.
func DailyXP(score, solution int) int {
	if solution <= 0 || score <= 0 {
		return 0
	}
	if score >= solution {
		return DailyMaxXP
	}
	return int(math.Round(DailyMaxXP * float64(score) / float64(solution)))
}
