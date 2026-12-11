package main

import (
	"math/rand"

	"dungeon/internal/evalkit"
)

const evalGoal = "Reach the far shore 5 times within 300 clock ticks. Progress is crossings out of 5."

// runEval plays one river with the bot, one input per beat, and reports the result.
func runEval(seed int64) evalkit.Result {
	g := newGame(rand.New(rand.NewSource(seed)))
	res := evalkit.NewResult("tidewalk", evalGoal, seed)
	res.Measure(render(g), 80, 24)
	for !g.Done() {
		g.Move(botAction(g))
		res.Actions++
		g.Advance()
		res.Ticks = g.Clock
		res.Measure(render(g), 80, 24)
	}
	res.Won = g.Crossings >= crossWanted
	res.Score = g.Score
	res.Progress = float64(min(g.Crossings, crossWanted)) / crossWanted
	switch {
	case res.Won:
		res.End = "crossed 5 times"
	case g.Dead:
		res.End = g.Cause
	default:
		res.End = "ran out of time"
	}
	return res
}
