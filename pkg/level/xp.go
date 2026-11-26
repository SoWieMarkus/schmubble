package level

// XP is how much experience the medal is worth in total. A better medal in
// the same level pays the difference to the medal paid before.
func (m Medal) XP() int {
	switch m {
	case MedalBronze:
		return 20
	case MedalSilver:
		return 40
	case MedalGold:
		return 60
	case MedalChampion:
		return 100
	}
	return 0
}

// Rank is the position of m in Medals, 0 for none and for unknown medals.
func (m Medal) Rank() int {
	for i, medal := range Medals() {
		if medal == m {
			return i
		}
	}
	return 0
}

// Reward compares the medal paid out before with the current medal of a
// level. It returns the medal paid out from now on, the better of both, and
// the XP to pay for the difference.
func Reward(rewarded, current Medal) (Medal, int) {
	if current.Rank() <= rewarded.Rank() {
		return rewarded, 0
	}
	return current, current.XP() - rewarded.XP()
}
