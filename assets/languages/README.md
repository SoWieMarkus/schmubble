# Schmubble languages

Every language has a folder named after its code:

| File | Content |
|------|---------|
| `language.json` | alphabet, letter scores, tile distribution, jokers |
| `words.txt` | word list, one word per line (not embedded) |
| `dictionary.dawg` | the word list compiled by `tools/dictionary_generator` |
| `flag.jpg` | flag shown next to the language |
| `levels.json` | single player levels, written by `tools/level_generator` |
| `blocklist.txt` | words levels must not show (not embedded) |

`archive/` keeps the dictionaries that were replaced, so moves played with them stay valid.

## Bot personas

A bot can appear differently in games of a language: give it a persona for the
language code in `assets/bots/bots.json`. The persona overrides the name and,
optionally, the avatar (a file in `assets/bots/images/`). Bots without a persona
for a language keep their default name and avatar.

```json
{ "id": "christmas", "name": "Santa Chester", "avatar": "christmas-cat.jpg", "...": "...",
  "personas": { "fr": { "name": "Père Noël Chester", "avatar": "christmas-cat-fr.jpg" } } }
```

A persona may only be given for a language of the game (checked by the tests of
`assets/bots`).

## Word list sources

- German: [hippler/german-wordlist](https://github.com/hippler/german-wordlist)
- English: [wordgamedictionary.com](https://www.wordgamedictionary.com/sowpods/download/sowpods.txt)

## Custom Additions

Some words have been added manually to the lists. These are not present in the original sources but are considered valid words for the game. They include:

| Language | Word | Definition |
|----------|------|------------|
| `de`, `en` | Chester | Name of our beloved cat. He deservers to be here. Don't question it! |

