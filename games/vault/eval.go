package main

import (
	"math/rand"

	"dungeon/internal/evalkit"
)

const evalGoal = "Open the vault within 6 guesses. Progress is the most dials locked at once, out of 4."

// runEval plays one vault with the bot. Actions counts submitted guesses,
// since this game has no timer and every guess is one input.
func runEval(seed int64) evalkit.Result {
	g := newGame(rand.New(rand.NewSource(seed)))
	res := evalkit.NewResult("vault", evalGoal, seed)
	res.Measure(render(g), 80, 24)
	for !g.Done() {
		g.Submit(botGuess(g))
		res.Actions++
		res.Ticks++
		res.Measure(render(g), 80, 24)
	}
	res.Won = g.Won()
	res.Score = g.Score()
	res.Progress = float64(g.BestLocked()) / dials
	if res.Won {
		res.Progress = 1
		res.End = "vault opened"
	} else {
		res.End = "out of guesses"
	}
	return res
}
