# Level Generator

The `Level Generator` creates single player levels and appends them to `assets/languages/<language>/levels.json`, which the server embeds and serves under `/levels/{language}`.

A level is one move. For each level the tool:

1. picks a board preset at random,
2. plays a short opening (2 to 6 moves) with `pkg/solver`, each time one of the better moves, so the board gets a few words to build on,
3. deals the player a fresh rack of 7 tiles (at most one joker by default),
4. solves the position: every legal move is computed and scored,
5. derives the medal thresholds from the scores of all those moves:
   - **Bronze**: better than half of all legal moves (50th percentile)
   - **Silver**: 80th percentile
   - **Gold**: 95th percentile
   - **Champion**: the best possible move

A position is rejected and replaced when it has fewer than 40 legal moves, fewer than 10 different scores, a best move below 20 points or medals that would not need strictly more points than the one below. Every level stores the seed it was built from, `level.Generate` with the same seed rebuilds it exactly.

Every level also stores two content ids (the first 16 hex digits of a SHA-256, see `pkg/content`):

- `positionId` names the position: board, tiles on it and rack. It never changes.
- `dictionaryId` names the dictionary `moves` and `thresholds` were computed with.

## Blocked words

A level shows its board to every player and its best move as the solution, so neither may contain slurs, violence, sexual or drug words, even when the dictionary knows them. `assets/languages/<language>/blocklist.txt` lists parts of such words: a word is blocked when it contains an entry, an entry starting with `^` blocks only words starting with it, one starting with `=` only the word itself. A position with a blocked word on the board or in any move with the champion score is rejected like any other bad position. Blocking too much only costs another attempt, so the lists are generous.

No list catches everything. After generating, read the new levels with the audit tool, which prints the words on the board and of the best moves and marks blocked ones with `!`:

```bash
go run ./tools/level_audit -language de -from 31
```

Add whatever slipped through to the blocklist, reset the level file and generate again with the same seed. `TestLevelsAvoidBlockedWords` in `assets/languages` keeps published levels in line with the lists.

When a published level turns out to show such a word, give it a new position under the same number:

```bash
go run ./tools/level_generator -language de -replace 6,13
```

Its `positionId` changes, so the server rejects attempts still played on the old position. Best scores are stored with the position they were played on: on its next start after the deploy, the server drops the scores of the old position (`level.Service.Prune`), and the apps hide their local best of it. Players start the level over, the XP they earned on the old position stays theirs and the new position pays its medals again.

## Usage

```bash
cd tools/level_generator && go run . -language de -count 20
```

| Flag | Default | Meaning |
|------|---------|---------|
| `-language` | `de` | language of the levels |
| `-count` | `10` | number of levels to add |
| `-seed` | random | seed of the run, for reproducible output |
| `-presets` | all | comma separated board presets to pick from |
| `-dry-run` | `false` | print the levels without saving |
| `-rerate` | `false` | rate the published levels again instead of adding new ones, see below |
| `-min-turns`, `-max-turns` | `2`, `6` | length of the simulated opening |
| `-min-moves` | `40` | fewest legal moves a level needs |
| `-min-scores` | `10` | fewest different move scores |
| `-min-best` | `20` | lowest score the best move may have |
| `-max-jokers` | `1` | most jokers on the rack |
| `-bronze`, `-silver`, `-gold` | `0.5`, `0.8`, `0.95` | share of all moves below the medal |

## Publishing

New levels are always appended. After adding levels, update the golden results of the solver with `go test ./pkg/solver -run TestSolverGolden -update`: the test solves every level and fails for positions it does not know. Existing ones are never renumbered, and their positions only change with `-replace`: the server stores the best score of each player by language, level number and position, and offline clients send the `positionId` along with their moves.

## After a dictionary change

The thresholds depend on the dictionary: a removed word can take away the best move, a new word can add a better one. After the dictionary generator wrote a new dictionary, rate the levels again:

```bash
cd tools/level_generator && go run . -rerate -language de
```

For every level whose `dictionaryId` differs from the current dictionary, the tool solves the position again and updates `moves`, `thresholds` and `dictionaryId`. A level that no longer makes a good puzzle (too few moves, medals that do not differ) is not replaced: it is marked `"legacy": true` and keeps its old thresholds, capped to the new best move. Its number and the scores of players stay valid.

`TestLevelsMatchDictionary` in `assets/languages` fails as long as a level was rated with another dictionary than the current one, so CI catches a forgotten rerate. Running `-rerate` on up to date levels changes nothing.

## Daily challenges

With `-daily <dir>` the tool writes daily challenges instead of levels: one position per language and UTC day, as `<dir>/<language>/<YYYY-MM-DD>.json`. A challenge is built like a level (same options, same blocklist) and also stores its best move as `solution`, which players see the day after.

```bash
cd tools/level_generator && SCHMUBBLE_DAILY_SALT=<secret> go run . -daily /srv/schmubble/daily -from 2026-12-01 -days 60
```

| Flag | Default | Meaning |
|------|---------|---------|
| `-daily` | | directory to write the challenges into |
| `-from` | tomorrow | first day, `YYYY-MM-DD` |
| `-days` | `30` | number of days |
| `-language` | `de` and `en` | comma separated languages; without the flag every language |
| `-force` | `false` | overwrite challenges that exist already |
| `-salt` | `$SCHMUBBLE_DAILY_SALT` | secret mixed into the seeds, required |
| `-dry-run` | `false` | print the challenges without saving |

The position of a day only depends on the salt, language and date, so running the tool again with the same salt gives the same challenges. The salt is what keeps the challenges secret: the generator and the dictionaries are public, so without it anyone could compute the challenge (and its solution) of any future day. Keep it out of the repository, prefer the environment variable over the flag so it stays out of the shell history, and keep it the same for every run. A new salt only changes the days that are generated afterwards. Existing files are kept unless `-force` is set: never replace the challenge of today or a past day, players have scores on it.

Challenges are not part of the repository or the image. `dev/daily` holds one example per language. The server reads the directory of `DAILY_DIR` (`/daily` in the image), usually a read only volume:

```yaml
volumes:
  - /srv/schmubble/daily:/daily:ro
```

The server picks up new files on its own, without a restart. At startup it logs a warning when a language has fewer than 7 days ahead, or when the challenge of today was computed with another dictionary than the current one. After a dictionary change, generate the coming days again with `-force -from <tomorrow>`.

Events such as an Advent calendar are listed in `assets/events/events.json`, not in the challenge files: a challenge on an event day is titled "Advent #1" by the server. An event can name a skin from `assets/cosmetics/skins`. Players who play every day of the event earn it, with at most one missed day per ISO week (the streak rule). Event skins are never unlocked with XP, so leave them out of `assets/cosmetics/unlocks.json`. A skin added to an event later still goes to everyone who completed it.
