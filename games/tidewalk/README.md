# Tidewalk

A river crossing against the clock. Five lanes of logs drift at their own
speeds. Step onto a log and it carries you. Step into open water and you
drown. Reach the far shore five times within 300 clock ticks to win.

```
go run ./games/tidewalk            # play (wasd or arrows, space waits, q quits)
go run ./games/tidewalk -demo      # watch the bot cross
```

Each half-second beat takes one input, then the logs move. The river is fixed
by the clock, so it can be planned ahead. The bot does exactly that: a
breadth-first search through space and time, 60 beats deep, over the whole
screen. A person sees the same screen but has to do the planning by eye, so
human difficulty is higher than the bot's win rate suggests.

Eval: `go run ./eval -games tidewalk`
