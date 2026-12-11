# Game eval

`eval/` plays every game under `games/` with that game's own bot and prints
one comparison table. A new game joins the table by being a folder under
`games/` with a `main.go`. Nothing else needs registering.

```
go run ./eval                         # 200 seeds per game, markdown to stdout
go run ./eval -n 500                  # more seeds, tighter numbers
go run ./eval -games vault,tidewalk   # only some games
go run ./eval -out eval/results/latest.md -raw /tmp/runs.jsonl
```

`scripts/verify.sh --full` also writes `eval/results/latest.md`.

## The contract a game meets

1. Its `main` package accepts `-eval-run -seed N`. In that mode it plays one
   run headlessly with its bot, prints one JSON line, and exits. It must not
   touch the terminal or the score file.
2. The JSON line is `evalkit.Result` (`internal/evalkit/evalkit.go`):

| Field | Meaning |
|---|---|
| `game`, `goal`, `seed` | name, one-sentence win condition, seed used |
| `won` | did the bot reach the goal |
| `score` | the game's own score (not comparable across games) |
| `progress` | fraction of the goal reached, 0 to 1, also counts for losses |
| `ticks` | the game's own time steps (beats, days, or guesses for turn-based games) |
| `actions` | inputs the bot sent |
| `maxCols`, `maxRows`, `fits` | widest and tallest screen rendered during the run, and whether all fit 80x24 |
| `end` | how the run ended, for the reader |

3. Each `View` the game renders during the run goes through
   `Result.Measure(view, 80, 24)`, so the fit check is measured, not claimed.
4. The bot may only use information a player could see on screen. A bot
   that sees the full board with perfect foresight is allowed, but its
   numbers overstate how hard the game is for a person, and the game README
   should say so.

## What the table compares

- **Win rate** and **progress**: both are about the goal in each game's
  `goal` line. Progress keeps the difference between a near miss and a
  disaster visible.
- **Median score** and **P90 score**: each game scores itself. Compare a
  game's score with its own runs, not with another game's.
- **Median ticks** and **key presses**: the game's own time and input
  counts. A tick is about 0.5 s in the real-time games and one turn in the
  turn-based ones.
- **Widest screen** and **fits 80x24**: the largest screen the bot's run
  rendered, measured.
- **Code lines**: non-test Go lines in the game's folder. A rough size
  measure, not a quality one.

Read the table with the caveats above. The eval answers "how does each game
play with a bot, on the same seeds", not "which game is more fun".
