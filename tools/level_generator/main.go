package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/internal/server/models"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
	"github.com/SoWieMarkus/schmubble/pkg/visualizer"
)

func main() {
	de, err := languages.GetLanguage("de")
	if err != nil {
		panic(err)
	}

	bag, err := tiles.NewBagFromLanguage(de)
	if err != nil {
		panic(err)
	}

	b, err := board.Default()
	if err != nil {
		panic(err)
	}

	iterations := 7

	solver := solver.NewSolver(b, de)
	seed := time.Now().UnixNano()
	bag.Shuffle(seed)
	rack := tiles.Rack(bag.Draw(7))

	state := []board.TilePlacement{}
	for i := range iterations {
		results := solver.Solve(rack)
		println("Iteration", i+1, "found moves:", len(results))
		if len(results) == 0 {
			slog.Info("rack", "rack", rack)
			break
		}
		randIndex := rand.Intn(len(results))
		result := results[randIndex]
		if err := b.SetTile(result.Placements...); err != nil {
			panic(err)
		}
		state = append(state, result.Placements...)
		for _, placement := range result.Placements {
			if _, err := rack.Pop(placement.Tile); err != nil {
				panic(err)
			}
		}
		newTiles := bag.Draw(len(result.Placements))
		rack.Add(newTiles...)
	}

	visualizerOptions := visualizer.VisualizerOptions{
		ShowEffects: true,
		BorderCell:  '█',
		ColorTheme:  visualizer.DefaultColorTheme(),
	}

	solverResults := solver.Solve(rack)
	// Sort results by score in descending order (highest score first)
	sort.Slice(solverResults, func(i, j int) bool {
		return solverResults[i].Score > solverResults[j].Score
	})

	best := 0

	if len(solverResults) == 0 {
		fmt.Println("No moves found")
		return
	}
	if len(solverResults) > 0 {
		best = solverResults[0].Score
	}

	scoreHisto := map[int]int{}
	for _, result := range solverResults {
		scoreHisto[result.Score]++
	}
	fmt.Println("Score Histogram:")
	scores := []int{}
	for score := range scoreHisto {
		scores = append(scores, score)
	}
	sort.Ints(scores)
	for _, score := range scores {
		fmt.Printf("Score %3d: %d moves\n", score, scoreHisto[score])
	}
	fmt.Printf("Total moves found: %d\n", len(solverResults))
	fmt.Printf("Best move score: %d\n", best)

	visualizer := visualizer.NewConsoleRenderer(b, solverResults[0].Placements, visualizerOptions)
	renderedBoard, err := visualizer.Render()
	if err != nil {
		panic(err)
	}
	fmt.Println(renderedBoard)

	bronze, silver, gold, champion := calculateScores(scoreHisto)

	level := models.Level{
		Number:        1,
		Language:      language.DE,
		Board:         b.Encode(),
		Tiles:         board.EncodeTilePlacements(state),
		Rack:          rack.Encode(),
		BronzeScore:   bronze,
		SilverScore:   silver,
		GoldScore:     gold,
		ChampionScore: champion,
	}

	// Save the level to a file
	saveLevel(level, "assets/levels/de")
}

func saveLevel(level models.Level, dir string) {
	// Ensure the directory exists
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		panic(fmt.Sprintf("failed to create directory: %v", err))
	}

	// Generate a unique filename based on the current timestamp
	filename := fmt.Sprintf("level_%d.json", time.Now().Unix())
	filepath := filepath.Join(dir, filename)

	// Serialize the level to JSON
	data, err := json.MarshalIndent(level, "", "  ")
	if err != nil {
		panic(fmt.Sprintf("failed to serialize level: %v", err))
	}

	// Write the JSON to the file
	file, err := os.Create(filepath)
	if err != nil {
		panic(fmt.Sprintf("failed to create file: %v", err))
	}
	defer func() {
		if err := file.Close(); err != nil {
			panic(fmt.Sprintf("failed to close file: %v", err))
		}
	}()

	if _, err := file.Write(data); err != nil {
		panic(fmt.Sprintf("failed to write to file: %v", err))
	}

	fmt.Printf("Level saved to %s\n", filepath)
}

func calculateScores(scoreHisto map[int]int) (bronze, silver, gold, champion int) {
	if len(scoreHisto) < 4 {
		panic("Level is illegal: need at least 4 different scores")
	}

	// Get all scores and sort them
	scores := make([]int, 0, len(scoreHisto))
	for score := range scoreHisto {
		scores = append(scores, score)
	}
	sort.Ints(scores)

	maxScore := scores[len(scores)-1]

	// Calculate target scores (25%, 50%, 75%, 100%)
	bronzeTarget := int(float64(maxScore) * 0.25)
	silverTarget := int(float64(maxScore) * 0.50)
	goldTarget := int(float64(maxScore) * 0.75)
	championTarget := maxScore

	// Find closest scores to targets
	bronze = findClosestScore(scores, bronzeTarget)
	silver = findClosestScore(scores, silverTarget)
	gold = findClosestScore(scores, goldTarget)
	champion = championTarget

	// Ensure strict ordering: bronze < silver < gold < champion
	// If any scores are equal, adjust them
	if bronze >= silver {
		silver = findNextHigherScore(scores, bronze)
	}
	if silver >= gold {
		gold = findNextHigherScore(scores, silver)
	}
	if gold >= champion {
		gold = findNextLowerScore(scores, champion)
		// Re-check if this affects silver
		if silver >= gold {
			silver = findNextLowerScore(scores, gold)
			// Re-check if this affects bronze
			if bronze >= silver {
				bronze = findNextLowerScore(scores, silver)
			}
		}
	}

	// Final validation
	if bronze >= silver || silver >= gold || gold >= champion {
		panic("Cannot create valid score thresholds with strict ordering")
	}

	return bronze, silver, gold, champion
}

func findClosestScore(scores []int, target int) int {
	closest := scores[0]
	minDiff := abs(scores[0] - target)

	for _, score := range scores {
		diff := abs(score - target)
		if diff < minDiff {
			minDiff = diff
			closest = score
		}
	}

	return closest
}

func findNextHigherScore(scores []int, current int) int {
	for _, score := range scores {
		if score > current {
			return score
		}
	}
	panic("No higher score available")
}

func findNextLowerScore(scores []int, current int) int {
	for i := len(scores) - 1; i >= 0; i-- {
		if scores[i] < current {
			return scores[i]
		}
	}
	panic("No lower score available")
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
