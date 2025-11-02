package main

import (
	"fmt"
	"sort"
	"time"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/solver"
	"github.com/SoWieMarkus/schmubble/core/tiles"
	"github.com/SoWieMarkus/schmubble/core/visualizer"
)

func main() {
	defaultBoard, err := board.Default()
	if err != nil {
		panic(err)
	}

	initialState := []board.TilePlacement{
		{Tile: tiles.Tile{Letter: 'H', Score: 4}, Coordinate: board.Coordinate{Row: 7, Column: 5}},
		{Tile: tiles.Tile{Letter: 'E', Score: 1}, Coordinate: board.Coordinate{Row: 7, Column: 6}},
		{Tile: tiles.Tile{Letter: 'L', Score: 1}, Coordinate: board.Coordinate{Row: 7, Column: 7}},
		{Tile: tiles.Tile{Letter: 'L', Score: 1}, Coordinate: board.Coordinate{Row: 7, Column: 8}},
		{Tile: tiles.Tile{Letter: 'O', Score: 1}, Coordinate: board.Coordinate{Row: 7, Column: 9}},
		{Tile: tiles.Tile{Letter: 'H', Score: 4}, Coordinate: board.Coordinate{Column: 7, Row: 5}},
		{Tile: tiles.Tile{Letter: 'E', Score: 1}, Coordinate: board.Coordinate{Column: 7, Row: 6}},
		{Tile: tiles.Tile{Letter: 'L', Score: 1}, Coordinate: board.Coordinate{Column: 7, Row: 8}},
		{Tile: tiles.Tile{Letter: 'O', Score: 1}, Coordinate: board.Coordinate{Column: 7, Row: 9}},
	}

	// Place hello on the board
	if err := defaultBoard.SetTile(initialState...); err != nil {
		panic(err)
	}

	// Define a sample rack
	rack := []tiles.Tile{
		{Letter: 'A', Score: 1},
		{Letter: 'R', Score: 1},
		{Letter: 'E', Score: 1},
		{Letter: 'T', Score: 1},
		{Letter: 'S', Score: 1},
		tiles.Joker(),
		tiles.Joker(),
	}

	repo := dictionary.NewInMemoryLanguageRepository()
	languageDE, err := repo.GetLanguage("de")
	if err != nil {
		panic(err)
	}

	before := time.Now()
	solver := solver.NewSolver(defaultBoard, languageDE)
	results := solver.Solve(rack)

	// Sort results by score in ascending order (lowest score first)
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score < results[j].Score
	})

	totalTime := time.Since(before)

	visualizerOptions := visualizer.VisualizerOptions{
		ShowEffects: false,
		BorderCell:  '█',
		ColorTheme:  visualizer.DefaultColorTheme(),
	}

	for _, result := range results {
		visualizer := visualizer.NewConsoleRenderer(defaultBoard, result.Placements, visualizerOptions)
		renderedBoard, err := visualizer.Render()
		if err != nil {
			panic(err)
		}
		fmt.Println(renderedBoard)
		fmt.Printf("Score: %d\n", result.Score)
	}
	fmt.Printf("Total moves found: %d\n", len(results))
	fmt.Printf("Time taken: %s\n", totalTime)
}
