# Schmubble

## Commands

### Create Dictionaries From Word Lists

```bash
cd commands/create_dictionary && go run main.go
```

This command reads word list files from the `assets/words` directory, constructs a trie for each list, and saves the serialized trie to a `.dict` file in the `core/dictionary/dictionaries` directory. Ensure that your word list files have the `.words` extension.

### Solver Example

```bash
cd commands/solve && go run main.go
```

This command demonstrates how to use the solver with a sample board and rack. It sets up a board with specific tiles and effects, defines a rack of letters, and then finds and prints the best possible moves. You can modify the board setup and rack to test different scenarios.
