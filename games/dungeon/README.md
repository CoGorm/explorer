# Dungeon Delve

A real-time terminal dungeon crawler in Go. Find the treasure (`$`), then
take the ladder (`>`) down. Your lantern only lights what's near you, and a
single touch from a monster ends the run.

```
go run ./games/dungeon                     # play
go run ./games/dungeon -demo               # watch the bot play
go run ./games/dungeon -demo -seed 134 -speed 10   # replay the bot's best run, 10x faster
```

Needs Go 1.21 or newer and a terminal of at least 80x24.

## Controls
| Keys | Action |
|---|---|
| `w a s d`, `h j k l` (vim), arrow keys | move |
| `r` | play again after game over |
| `q` | quit |

## The dungeon
- Every level is generated: Labyrinth, Halls, Crypt or Caverns layouts, with
  dead ends and loops. Levels grow as you go down.
- Monsters change with the level: ghosts (glow and drift through walls),
  zombies (slow but hear you round corners), mummies (see far down corridors).
- Monsters wander until they notice you. A hunting monster shows in reverse
  colours. Break line of sight and they eventually give up.
- Monsters freeze for 3 seconds at the start of each level.

## The hunting potion (`!`)
One optional potion per level. Drink it and for 8 seconds the hunted becomes
the hunter: monsters turn blue and flee, and touching one catches it. They
flash white when the potion is about to wear off. Caught monsters return
10 seconds later, far from you.

## Scoring
| Event | Points |
|---|---|
| Treasure | 100 x level |
| Taking the ladder | 200 x level, plus a speed bonus (level x ticks left of the first 90 s) |
| Potion | 50 |
| Monster caught | 200, 400, 800, then 1600 each on the same potion |

Your best score is saved in your user config folder
(`dungeon-delve/highscore`); set `DUNGEON_DELVE_SCORE_FILE` to put it
elsewhere. Demo runs are never saved.

## Verification
`scripts/verify.sh` (at the repo root) runs gofmt, go vet and the tests. The tests include a bot
that plays the real game and must clear most first levels, and a check that
every screen fits 80x24. `scripts/verify.sh --full` adds the 600-game balance
report and the high-score report.

Two hooks run it for you:
- **Git pre-commit**: after `git init`, run `git config core.hooksPath .githooks`.
  Commits that fail verification are refused.
- **Claude Code**: `.claude/settings.json` registers a Stop hook. When Claude
  tries to finish with checks failing, it is sent back to fix them (once; it
  won't loop forever).
