# Schmubble

## Commands

### Create Dictionaries From Word Lists

```bash
cd commands && go run create_dictionary.go
```

This command reads word list files from the `assets/words` directory, constructs a trie for each list, and saves the serialized trie to a `.dict` file in the `core/dictionary/dictionaries` directory. Ensure that your word list files have the `.words` extension.
