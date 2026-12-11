package main

// Tidewalk: a river crossing against the clock. Logs drift along five lanes
// at their own speeds. A log carries you along; open water drowns you.
// Reach the far shore three times before time runs out.

import "math/rand"

const (
	width       = 15  // cells across the river
	farRow      = 0   // the far shore: reaching it is a crossing
	startRow    = 8   // the near shore, where every crossing begins
	crossWanted = 5   // crossings needed to win
	maxTicks    = 300 // clock ticks (2.5 minutes at 0.5 s each)
)

// Lane is one row of river. Its logs drift Dir cells every Period ticks.
type Lane struct {
	Dir    int
	Period int
	Base   []bool // where the logs are at offset zero
}

// Action is one input for one beat: wait, or move one cell.
type Action int

const (
	Wait Action = iota
	Up
	Down
	Left
	Right
)

// Game is the whole state. The river is a pure function of the clock, so the
// bot can look ahead without changing anything.
type Game struct {
	Lanes     []Lane
	Clock     int
	Row, X    int
	Crossings int
	Score     int
	Dead      bool
	Cause     string
}

func mod(a, n int) int { return ((a % n) + n) % n }

func newGame(rng *rand.Rand) *Game {
	g := &Game{Row: startRow, X: width / 2}
	for i := 0; i < startRow-1; i++ {
		l := Lane{Dir: 1, Period: 1 + rng.Intn(2), Base: make([]bool, width)}
		if rng.Intn(2) == 0 {
			l.Dir = -1
		}
		for x := rng.Intn(3); x < width; {
			for n := 2 + rng.Intn(3); n > 0 && x < width; n-- {
				l.Base[x] = true
				x++
			}
			x += 2 + rng.Intn(3) // open water between logs
		}
		g.Lanes = append(g.Lanes, l)
	}
	return g
}

// off is how far a lane's logs have drifted by clock tick t.
func (l Lane) off(t int) int { return l.Dir * (t / l.Period) }

// safe reports whether the player can stand at (row, x) at clock tick t.
func (g *Game) safe(row, x, t int) bool {
	if row == farRow || row == startRow {
		return true
	}
	l := g.Lanes[row-1]
	return l.Base[mod(x-l.off(t), width)]
}

// carry is how far the current lane moves a player standing on it at tick t.
func (g *Game) carry(row, t int) int {
	if row == farRow || row == startRow || t%g.Lanes[row-1].Period != 0 {
		return 0
	}
	return g.Lanes[row-1].Dir
}

// Done reports whether the run is over: won, drowned, or out of time.
func (g *Game) Done() bool {
	return g.Dead || g.Crossings >= crossWanted || g.Clock >= maxTicks
}

// Move applies this beat's input. Landing in water drowns you.
func (g *Game) Move(a Action) {
	if g.Done() {
		return
	}
	row, x := g.Row, g.X
	switch a {
	case Up:
		row--
	case Down:
		row++
	case Left:
		x = mod(x-1, width)
	case Right:
		x = mod(x+1, width)
	}
	row = max(farRow, min(startRow, row))
	if row == farRow {
		g.Crossings++
		g.Score += 100 + 2*(maxTicks-g.Clock)
		g.Row, g.X = startRow, width/2
		return
	}
	if !g.safe(row, x, g.Clock) {
		g.drown("you stepped into the water")
		return
	}
	g.Row, g.X = row, x
}

// Advance ends the beat: the clock moves on, the logs drift, and a player on
// a log drifts with it.
func (g *Game) Advance() {
	if g.Done() {
		return
	}
	g.Clock++
	g.X = mod(g.X+g.carry(g.Row, g.Clock), width)
	if !g.safe(g.Row, g.X, g.Clock) {
		g.drown("the river washed you off a log")
	}
}

func (g *Game) drown(cause string) {
	g.Dead, g.Cause = true, cause
}
