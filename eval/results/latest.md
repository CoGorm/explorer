# Game eval

200 seeds per game, each played by that game's own bot. Win rate, progress and time are from the same runs.

| Game | Win rate | Progress | Median score | P90 score | Median ticks | Median key presses | Widest screen | Fits 80x24 | Code lines |
|---|---|---|---|---|---|---|---|---|---|
| dungeon | 46% | 66% | 2570 | 3805 | 616 | 1229 | 80x24 | yes | 1421 |
| frostline | 85% | 86% | 551 | 618 | 13 | 46 | 73x10 | yes | 334 |
| tidewalk | 99% | 99% | 3142 | 3194 | 60 | 61 | 57x15 | yes | 375 |
| vault | 82% | 92% | 100 | 300 | 6 | 6 | 70x16 | yes | 325 |

## What each game's win means

- **dungeon**: Reach level 5 (clear levels 1 to 4) within 6000 clock ticks. Progress is levels cleared out of 4.
- **frostline**: Reach 150 gold within 30 days without going bankrupt. Progress is gold out of 150.
- **tidewalk**: Reach the far shore 5 times within 300 clock ticks. Progress is crossings out of 5.
- **vault**: Open the vault within 6 guesses. Progress is the most dials locked at once, out of 4.

Ticks are the game's own clock steps (about 0.5 s each for the dungeon). Progress is the mean fraction of the goal reached, so a loss still counts for part of it.
