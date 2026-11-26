package progress

import pkgprogress "github.com/SoWieMarkus/schmubble/pkg/progress"

type ItemResponse struct {
	Kind string `json:"kind" enums:"skin,avatar" example:"skin"`
	// Name of the skin (GET /skins/{name}) or avatar (GET /avatars/{name}).
	Name string `json:"name" example:"wood"`
	// Level that unlocks the item.
	Level int `json:"level" example:"12"`
	// Whether the logged in user reached that level.
	Unlocked bool `json:"unlocked"`
}

type ProgressResponse struct {
	// Total XP of the logged in user.
	XP int `json:"xp" example:"340"`
	// Level computed from XP.
	Level int `json:"level" example:"3"`
	// Total XP at which the current level started.
	LevelStartXP int `json:"levelStartXp" example:"220"`
	// Total XP needed for the next level, 0 at the highest level.
	NextLevelXP int `json:"nextLevelXp" example:"360"`
	// Highest level there is.
	MaxLevel int `json:"maxLevel" example:"50"`
	// Every unlockable skin and avatar by level. The default skin and avatar
	// are available from the start and not listed.
	Items []ItemResponse `json:"items"`
}

func toProgressResponse(p Progress) ProgressResponse {
	items := make([]ItemResponse, len(p.Items))
	for i, it := range p.Items {
		items[i] = ItemResponse{Kind: string(it.Kind), Name: it.Name, Level: it.Level, Unlocked: it.Unlocked}
	}
	return ProgressResponse{
		XP:           p.XP,
		Level:        p.Level,
		LevelStartXP: p.LevelStart,
		NextLevelXP:  p.NextLevel,
		MaxLevel:     pkgprogress.MaxLevel,
		Items:        items,
	}
}
