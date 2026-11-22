# Dictionary Generator

The `Dictionary Generator` compiles the word lists into the dictionaries the game uses. It reads every `assets/words/*.words` file (one word per line), converts the words to upper case and builds a DAWG (directed acyclic word graph) from them: a minimal automaton that shares common prefixes and suffixes, so it is much smaller than a trie and fast to query.

The DAWG is written as a binary `.dawg` file to `assets/languages/dictionaries/`, where it is embedded into the server and loaded at startup. Before saving, the tool loads the file again and checks that it contains exactly the input words.

## Usage

To run the Dictionary Generator, use the following command:

```bash
cd tools/dictionary_generator && go run .
```

## File format

All integers are unsigned varints.

```
magic "DAWG" | version | node count | edge count
per node: flags byte (bit 0 = final) | number of edges
per edge: label (Unicode code point) | target node index
```

Nodes are stored in topological order with the root first, and the edges of each node follow in ascending label order. See `pkg/language/dawg_encoding.go` for details.
