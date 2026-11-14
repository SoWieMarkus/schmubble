# Solver Example

The `Solver Example` is a small command-line program that shows how to use the game engine in `pkg/`. It places a few words on the default board, hands a sample rack to `pkg/solver` and prints the best moves it finds together with the time the search took.

## Usage

To run the Solver Example, use the following command:

```bash
cd tools/solver_example && go run .
```

Change the tiles in `initialState` or the rack in `main.go` to try other positions.
