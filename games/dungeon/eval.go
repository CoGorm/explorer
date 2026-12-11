package main

// Headless run for the eval harness (eval/). The bot plays one game from
// level 1 with no window and reports one JSON line. A win means reaching
// level evalGoalLevel, so four levels cleared.

import (
	"math/rand"

	"dungeon/internal/evalkit"
)

const (
	evalGoalLevel = 5
	evalMaxTicks  = 6000 // clock ticks (5 minutes of game time) before giving up
	evalWidth     = 80
	evalHeight    = 24
	evalGoal      = "Reach level 5 (clear levels 1 to 4) within 6000 clock ticks. Progress is levels cleared out of 4."
)

func runEval(seed int64) evalkit.Result {
	rng := rand.New(rand.NewSource(seed))
	m := model{g: newLevel(1, rng, ""), rng: rng, width: evalWidth, height: evalHeight}
	res := evalkit.NewResult("dungeon", evalGoal, seed)
	measure := func() {
		v := m.View()
		res.Fail(v)
		res.Measure(v, evalWidth, evalHeight)
	}
	measure()
	for res.Ticks < evalMaxTicks {
		for i := 0; i < demoMovesPerTick && !m.g.Dead; i++ {
			k := botKey(m.g, false)
			if k == "" {
				break
			}
			level := m.g.Level
			dx, dy, _ := keyDir(k)
			m = m.move(dx, dy)
			res.Actions++
			if m.g.Level != level {
				measure()
				break
			}
		}
		if m.g.Level >= evalGoalLevel {
			res.Won, res.End = true, "reached level 5"
			break
		}
		if m.g.Dead {
			res.End = "caught by a monster"
			break
		}
		m.elapsed += tickEvery
		m.g.Tick()
		res.Ticks++
		measure()
		if m.g.Dead {
			res.End = "caught by a monster"
			break
		}
	}
	if res.End == "" {
		res.End = "ran out of time"
	}
	res.Score = m.g.Score
	res.Progress = float64(min(m.g.Level-1, evalGoalLevel-1)) / float64(evalGoalLevel-1)
	return res
}
