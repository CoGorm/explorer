package main

// The bot harvests every ripe plot, then plants empty plots while it can pay
// for the seed and the upkeep until the new crops ripen. It skips planting on
// frosty nights, because it sees only tonight's weather.

// botDay plays one day's inputs: harvest, plant if it is safe, then end the day.
// It returns the number of inputs it used.
func botDay(g *Game) int {
	inputs := 0
	for i := range g.Plots {
		if g.Harvest(i) {
			inputs++
		}
	}
	if g.Tonight() != Frost {
		for i := range g.Plots {
			need := (planted(g) + 1) * ripeDays * upkeep
			if g.Gold-seedCost < need {
				break
			}
			if g.Plant(i) {
				inputs++
			}
		}
	}
	g.EndDay()
	return inputs + 1
}

func planted(g *Game) int {
	n := 0
	for _, p := range g.Plots {
		if p.Planted {
			n++
		}
	}
	return n
}
