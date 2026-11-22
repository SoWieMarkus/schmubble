# Level Generator

The `Level Generator` creates single player levels and appends them to `assets/levels/<language>.json`, which the server embeds and serves under `/levels/{language}`.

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
| `-min-turns`, `-max-turns` | `2`, `6` | length of the simulated opening |
| `-min-moves` | `40` | fewest legal moves a level needs |
| `-min-scores` | `10` | fewest different move scores |
| `-min-best` | `20` | lowest score the best move may have |
| `-max-jokers` | `1` | most jokers on the rack |
| `-bronze`, `-silver`, `-gold` | `0.5`, `0.8`, `0.95` | share of all moves below the medal |

## Publishing

New levels are always appended, existing ones are never changed or renumbered: the server stores the best score of each player by language and level number. To retire a bad level, replace its content in place rather than deleting it, so the numbers of later levels stay the same.
