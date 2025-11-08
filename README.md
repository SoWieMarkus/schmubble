# ![Header](docs/header.svg)

## To Do's

- [ ] Unify error handling across the project
- [ ] Unify capitalization of logs and test names
- [ ] Unify points at the end of comments
- [ ] Implement String method for core types for better logging
- [ ] Better naming for repositories and services in handlers (e.g., `avatarsRepository` instead of `avatars`)

## Commands

### Create Dictionaries From Word Lists

```bash
cd tools/dictionary && go run cmd/dictionary/main.go
```

This command reads word list files from the `assets/words` directory, constructs a trie for each list, and saves the serialized trie to a `.dict` file in the `pkg/dictionary/dictionaries` directory. Ensure that your word list files have the `.words` extension.
