package main

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/core/game/board"
	"github.com/SoWieMarkus/schmubble/core/game/visualizer"
	"github.com/SoWieMarkus/schmubble/services/solver"
)

// Show case how to use the solver package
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
		{Letter: 'X', Score: 8},
		{Letter: 'Z', Score: 10},
	}

	solver := solver.Solver{
		Board: *defaultBoard,
	}

	results, err := solver.Solve(rack)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Total moves found: %d\n", len(results))

	visualizerOptions := visualizer.VisualizerOptions{
		ShowEffects: true,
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
}
