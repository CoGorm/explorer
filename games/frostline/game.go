package main

// Frostline: a farm over 30 days. Plant seeds, wait three nights for the crop
// to ripen, then harvest and sell. Each night is sunny, rainy or frosty, and
// you see tonight's weather before you act. Frost kills crops still growing.
// Every planted plot costs gold each night. Reach 150 gold to win. Going
// bankrupt or running out of days loses.

import "math/rand"

const (
	plots     = 6
	maxDay    = 30
	startGold = 20
	winGold   = 150
	seedCost  = 3
	harvestAt = 16 // gold for a ripe crop
	ripeDays  = 3  // nights a crop takes to ripen
	upkeep    = 1  // gold per planted plot per night
)

// Weather is what the night brings.
type Weather int

const (
	Sun Weather = iota
	Rain
	Frost
)

func (w Weather) String() string {
	return [...]string{"sun", "rain", "frost"}[w]
}

// Plot is one patch of ground. Growth counts nights; a plot ripens at ripeDays.
type Plot struct {
	Planted bool
	Growth  int
}

func (p Plot) Ripe() bool { return p.Planted && p.Growth >= ripeDays }

// Game is one farm. Weather is fixed per night by the seed.
type Game struct {
	Day     int // 1 to maxDay
	Gold    int
	Plots   [plots]Plot
	Weather [maxDay + 1]Weather // index by day
	Over    bool
	Won     bool
	Reason  string
}

func newGame(rng *rand.Rand) *Game {
	g := &Game{Day: 1, Gold: startGold}
	for d := 1; d <= maxDay; d++ {
		switch r := rng.Float64(); {
		case r < 0.15:
			g.Weather[d] = Frost
		case r < 0.40:
			g.Weather[d] = Rain
		default:
			g.Weather[d] = Sun
		}
	}
	return g
}

// Tonight is the weather at the end of today.
func (g *Game) Tonight() Weather { return g.Weather[g.Day] }

// Plant sows an empty plot. It needs the plot to be empty and enough gold.
func (g *Game) Plant(i int) bool {
	if g.Over || g.Plots[i].Planted || g.Gold < seedCost {
		return false
	}
	g.Gold -= seedCost
	g.Plots[i] = Plot{Planted: true}
	return true
}

// Harvest sells a ripe plot.
func (g *Game) Harvest(i int) bool {
	if g.Over || !g.Plots[i].Ripe() {
		return false
	}
	g.Gold += harvestAt
	g.Plots[i] = Plot{}
	return true
}

// EndDay runs the night: frost kills growing crops, rain speeds growth, planted
// plots cost upkeep, and then the next day begins.
func (g *Game) EndDay() {
	if g.Over {
		return
	}
	w := g.Tonight()
	for i := range g.Plots {
		p := &g.Plots[i]
		if !p.Planted {
			continue
		}
		switch {
		case w == Frost && !p.Ripe():
			*p = Plot{}
		case !p.Ripe():
			p.Growth++
			if w == Rain {
				p.Growth++
			}
		}
		if p.Planted {
			g.Gold -= upkeep
		}
	}
	switch {
	case g.Gold < 0:
		g.finish(false, "bankrupt")
	case g.Gold >= winGold:
		g.finish(true, "the farm pays off")
	case g.Day == maxDay:
		g.finish(false, "the season ended")
	default:
		g.Day++
	}
}

func (g *Game) finish(won bool, reason string) {
	g.Over, g.Won, g.Reason = true, won, reason
}

// Score rewards finishing early with gold in hand.
func (g *Game) Score() int {
	if !g.Won {
		return 0
	}
	return g.Gold + 20*(maxDay-g.Day+1)
}
