# Explorer: small terminal games

Each folder under `games/` is one terminal game in Go, playable with
`go run`. Each game has a bot, and the eval in `eval/` plays them all with
their bots on the same seeds and compares the results.

| Game | Idea | Play |
|---|---|---|
| [Dungeon Delve](games/dungeon/README.md) | real-time maze, monsters, a hunting potion | `go run ./games/dungeon` |
| [Tidewalk](games/tidewalk/README.md) | timing: cross a river on drifting logs | `go run ./games/tidewalk` |
| [Vault](games/vault/README.md) | deduction: crack a four-dial code | `go run ./games/vault` |
| [Frostline](games/frostline/README.md) | management: a farm over 30 days with frost | `go run ./games/frostline` |

Every game needs a terminal of at least 80x24 and Go 1.24 or newer.

## Eval

```
go run ./eval
```

This prints one table: win rate, progress, score, time, and whether every
screen fit 80x24, for each game. The contract a game follows, and what each
column means, is in [eval/README.md](eval/README.md). The latest run is in
[eval/results/latest.md](eval/results/latest.md).

## Verification

`scripts/verify.sh` runs gofmt, go vet and the tests for every game and the
eval. `scripts/verify.sh --full` also runs the dungeon's balance and
high-score reports and rewrites `eval/results/latest.md`.

Two hooks run it: a git pre-commit hook (`git config core.hooksPath .githooks`
once per clone), and a Claude Code Stop hook in `.claude/settings.json`.
