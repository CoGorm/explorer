# Frostline

A farm over 30 days. Plant a seed on an empty plot, wait three nights for it
to ripen, then harvest and sell it for 16 gold. Each night is sunny, rainy or
frosty. You see tonight's weather before you act. Rain speeds growth by one
extra night. Frost kills crops that are still growing, but not ripe ones.
Every planted plot costs 1 gold a night.

Reach 150 gold to win. Going bankrupt, or using up all 30 days, loses.

```
go run ./games/frostline           # play (1-6 plant or harvest a plot, n ends the day)
go run ./games/frostline -demo     # watch the bot farm
```

The bot harvests what is ripe, then plants as many plots as it can pay for
until they would ripen. It sees only tonight's weather, so it can still lose a
crop to a later frost. That is the gamble the game is about.

Eval: `go run ./eval -games frostline`
