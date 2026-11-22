# Dictionary Generator

The `Dictionary Generator` compiles the word lists into the dictionaries the game uses. It reads every `assets/words/*.words` file (one word per line), converts the words to upper case and builds a DAWG (directed acyclic word graph) from them: a minimal automaton that shares common prefixes and suffixes, so it is much smaller than a trie and fast to query.

The DAWG is written as a binary `.dawg` file to `assets/languages/dictionaries/`, where it is embedded into the server and loaded at startup. Before saving, the tool loads the file again and checks that it contains exactly the input words.

## Usage

To run the Dictionary Generator, use the following command:

```bash
cd tools/dictionary_generator && go run .
```

## Dictionary ids and the archive

Every dictionary is named by its content id: the first 16 hex digits of the SHA-256 of the `.dawg` file (`content.ID`, also available as `Language.DictionaryID`). Games and levels record the id of the dictionary they were played or rated with.

When the generator replaces a dictionary with different content, it first copies the old file to `assets/languages/dictionaries/archive/<language>-<id>.dawg` and lists it in `archive/index.json` together with the day it was superseded. Moves played with an older dictionary stay valid: the server looks the dictionary up by id with `languages.GetLanguageWithDictionary`, which decodes archived dictionaries on first use and keeps a few of them cached.

After a dictionary changed, the levels must be rated again, see the [level generator](level_generator.md#after-a-dictionary-change).

## File format

All integers are unsigned varints.

```
magic "DAWG" | version | node count | edge count
per node: flags byte (bit 0 = final) | number of edges
per edge: label (Unicode code point) | target node index
```

Nodes are stored in topological order with the root first, and the edges of each node follow in ascending label order. See `pkg/language/dawg_encoding.go` for details.
