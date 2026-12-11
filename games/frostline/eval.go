package main

import (
	"math/rand"

	"dungeon/internal/evalkit"
)

const evalGoal = "Reach 150 gold within 30 days without going bankrupt. Progress is gold out of 150."

// runEval runs one season with the bot. Ticks are days, and Actions counts
// plant, harvest and end-of-day inputs.
func runEval(seed int64) evalkit.Result {
	g := newGame(rand.New(rand.NewSource(seed)))
	res := evalkit.NewResult("frostline", evalGoal, seed)
	res.Measure(render(g), 80, 24)
	for !g.Over {
		res.Actions += botDay(g)
		res.Ticks = g.Day
		res.Measure(render(g), 80, 24)
	}
	res.Won = g.Won
	res.Score = g.Score()
	res.End = g.Reason
	res.Progress = float64(max(0, min(g.Gold, winGold))) / winGold
	return res
}
