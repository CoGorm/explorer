# Vault

A code-breaking game. The vault has four dials, each set to a digit from 0 to
9. Every guess comes back with two counts: **locked** is the number of dials
that match exactly, and **warm** is the number of dials one step off (either
way) that are not exact. You have six guesses.

```
go run ./games/vault               # play (a/d move dial, w/s change digit, enter submits)
go run ./games/vault -demo         # watch the bot solve it
```

Score: 100 for each guess left unused, plus 100 for opening the vault.

The bot keeps every code that fits all feedback so far, then guesses one that
splits those codes into the smallest biggest group. It works from the same
feedback a player gets, so its results are a fair guide to difficulty.

Eval: `go run ./eval -games vault`
