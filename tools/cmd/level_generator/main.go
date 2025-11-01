package main

import (
	"fmt"
	"log/slog"
	"math/rand"
	"sort"
	"time"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/game"
	"github.com/SoWieMarkus/schmubble/core/solver"
	"github.com/SoWieMarkus/schmubble/core/visualizer"
)

func main() {
	languages := dictionary.NewInMemoryLanguageRepository()
	de, err := languages.GetLanguage("de")
	if err != nil {
		panic(err)
	}

	bag, err := game.NewBagFromLanguage(de)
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
	rack := game.NewRack(bag.Draw(7))
	for i := 0; i < iterations; i++ {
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

}
