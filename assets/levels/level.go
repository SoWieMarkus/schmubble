package levels

import "github.com/SoWieMarkus/schmubble/pkg/dictionary"

type Level struct {
	// Level number
	Number int `json:"number"`
	// Language used in the level
	Language dictionary.LanguageCode `json:"language"`
	// Board of the level
	Board string `json:"board"`
	// Tiles that are placed on the board at the start of the level
	Tiles string `json:"tiles"`
	// Initial rack for the player at the start of the level
	Rack string `json:"rack"`
	// Scores required to achieve different star ratings
	BronzeScore int `json:"bronze_score"`
	SilverScore int `json:"silver_score"`
	GoldScore   int `json:"gold_score"`
	// Best score that can be achieved in this level
	ChampionScore int `json:"champion_score"`
}
