package main

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/visualizer"
	"github.com/SoWieMarkus/schmubble/solver/internal/solver"
)

func main() {
	defaultBoard, err := board.Default()
	if err != nil {
		panic(err)
	}

	initialState := []board.TilePlacement{
		{Tile: board.Tile{Letter: 'H', Score: 4}, Coordinate: board.Coordinate{Row: 7, Column: 5}},
		{Tile: board.Tile{Letter: 'E', Score: 1}, Coordinate: board.Coordinate{Row: 7, Column: 6}},
		{Tile: board.Tile{Letter: 'L', Score: 1}, Coordinate: board.Coordinate{Row: 7, Column: 7}},
		{Tile: board.Tile{Letter: 'L', Score: 1}, Coordinate: board.Coordinate{Row: 7, Column: 8}},
		{Tile: board.Tile{Letter: 'O', Score: 1}, Coordinate: board.Coordinate{Row: 7, Column: 9}},
		{Tile: board.Tile{Letter: 'H', Score: 4}, Coordinate: board.Coordinate{Column: 7, Row: 5}},
		{Tile: board.Tile{Letter: 'E', Score: 1}, Coordinate: board.Coordinate{Column: 7, Row: 6}},
		{Tile: board.Tile{Letter: 'L', Score: 1}, Coordinate: board.Coordinate{Column: 7, Row: 8}},
		{Tile: board.Tile{Letter: 'O', Score: 1}, Coordinate: board.Coordinate{Column: 7, Row: 9}},
	}

	// Place hello on the board
	if err := defaultBoard.SetTile(initialState...); err != nil {
		panic(err)
	}

	// Define a sample rack
	rack := []board.Tile{
		{Letter: 'A', Score: 1},
		{Letter: 'R', Score: 1},
		{Letter: 'E', Score: 1},
		{Letter: 'T', Score: 1},
		{Letter: 'S', Score: 1},
		board.Joker(),
		board.Joker(),
	}

	repo := dictionary.NewInMemoryLanguageRepository()
	languageDE, err := repo.GetLanguage("de")
	if err != nil {
		panic(err)
	}

	before := time.Now()
	solver := solver.NewSolver(defaultBoard, rack, languageDE)
	results := solver.Solve()

	totalTime := time.Since(before)
	fmt.Printf("Total moves found: %d\n", len(results))
	fmt.Printf("Time taken: %s\n", totalTime)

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
		time.Sleep(1 * time.Second)
		fmt.Println(renderedBoard)
		fmt.Printf("Score: %d\n", result.Score)
		slog.Info("test", "result", result)
	}
	fmt.Printf("Total moves found: %d\n", len(results))
	fmt.Printf("Time taken: %s\n", totalTime)
}
