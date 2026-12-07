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

## Word list sources

- German: [hippler/german-wordlist](https://github.com/hippler/german-wordlist)
- English: [wordgamedictionary.com](https://www.wordgamedictionary.com/sowpods/download/sowpods.txt)

## Custom Additions

Some words have been added manually to the lists. These are not present in the original sources but are considered valid words for the game. They include:

| Language | Word | Definition |
|----------|------|------------|
| `de`, `en` | Chester | Name of our beloved cat. He deservers to be here. Don't question it! |

