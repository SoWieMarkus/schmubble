// Package progress turns experience points (XP) into player levels and
// decides how much XP a finished game is worth.
//
// Only the total XP of a player is stored. The level is computed from it
// with the curve below, so the curve can be changed or extended without
// touching stored data: raising MaxLevel just adds levels on top, and a
// gentler curve moves players up right away.
package progress

// MaxLevel is the highest level a player can reach.
const MaxLevel = 50

// Curve: going from level n to n+1 takes stepBase + stepGrowth*(n-1) XP.
const (
	stepBase   = 100
	stepGrowth = 20
)

// Step is the XP needed to go from level to level+1.
func Step(level int) int {
	return stepBase + stepGrowth*(level-1)
}

// TotalFor is the total XP needed to reach level. Level 1 needs none.
func TotalFor(level int) int {
	if level <= 1 {
		return 0
	}
	n := level - 1 // steps from level 1
	return stepBase*n + stepGrowth*n*(n-1)/2
}

// Info is where a player stands.
type Info struct {
	// Total XP of the player.
	XP    int
	Level int
	// Total XP at which the current level started.
	LevelStart int
	// Total XP needed for the next level, 0 at MaxLevel.
	NextLevel int
}

// Level computes the level of a player with xp total XP.
func Level(xp int) Info {
	level := 1
	for level < MaxLevel && xp >= TotalFor(level+1) {
		level++
	}
	info := Info{XP: xp, Level: level, LevelStart: TotalFor(level)}
	if level < MaxLevel {
		info.NextLevel = TotalFor(level + 1)
	}
	return info
}
