package main

import (
	"fmt"
	"math/rand"

	"github.com/charmbracelet/lipgloss"
)

// Theme is the monster type and look of a level. Levels cycle through the themes.
type Theme struct {
	Name      string
	Place     string // adjective for the level name
	Glyph     byte
	Color     lipgloss.Color
	Chase     int  // when hunting, the monster acts once every N clock ticks
	Wander    int  // when it hasn't noticed you, it acts once every N ticks
	PassWalls bool // ghosts drift through walls
	Sight     int  // how far it notices you (ghosts: through walls)
	Hear      int  // walking distance at which it hears you
	Lose      int  // ticks without sensing you before it gives up

	WallLit, WallDim, FloorLit, FloorDim, LitBg, DecorColor lipgloss.Color
	Decor                                                   []rune // harmless floor details
}

var themes = []Theme{
	{Name: "ghost", Place: "Haunted", Glyph: 'G', Color: "#e5e9f0", Chase: 2, Wander: 3, PassWalls: true, Sight: 6, Lose: 8,
		WallLit: "#8f96b2", WallDim: "#353a50", FloorLit: "#c8cde0", FloorDim: "#454a5e", LitBg: "#1e2130",
		DecorColor: "#9aa3c7", Decor: []rune{'"', '\''}}, // cobwebs
	{Name: "zombie", Place: "Rotting", Glyph: 'Z', Color: "#a3be8c", Chase: 3, Wander: 4, Sight: 6, Hear: 5, Lose: 10,
		WallLit: "#7d9468", WallDim: "#323d2b", FloorLit: "#b9c4a0", FloorDim: "#434a3a", LitBg: "#1c2419",
		DecorColor: "#d8cfb0", Decor: []rune{'%', ','}}, // bones, moss
	{Name: "mummy", Place: "Ancient", Glyph: 'M', Color: "#ebcb8b", Chase: 2, Wander: 3, Sight: 7, Hear: 3, Lose: 10,
		WallLit: "#c2a46b", WallDim: "#4a3f2c", FloorLit: "#e0cfa0", FloorDim: "#4e4636", LitBg: "#2a2317",
		DecorColor: "#d08770", Decor: []rune{'~', ':'}}, // sand drifts, rubble
}

const (
	graceTicks   = 6  // monsters stay still for this many ticks at level start
	minSpawnDist = 8  // monsters never spawn closer than this, by path or straight line
	potionTicks  = 16 // how long the hunting potion lasts (8 s)
	respawnTicks = 20 // a caught monster comes back after this long (10 s)
)

// Asleep reports whether the level's monsters are still in their start grace period.
func (g *Game) Asleep() bool { return g.Turn < graceTicks }

type Enemy struct {
	P     point
	T     Theme
	Alert bool  // hunting the player
	Lost  int   // ticks since it last sensed the player
	Dir   point // current wandering direction
	Gone  int   // >0: caught by the player; ticks until it returns
}

// Hunted reports whether any monster is currently chasing the player.
func (g *Game) Hunted() bool {
	if g.Power > 0 {
		return false
	}
	for _, e := range g.Enemies {
		if e.Alert && e.Gone == 0 {
			return true
		}
	}
	return false
}

type Game struct {
	Level       int
	Name        string // e.g. "Haunted Caverns"
	Layout      string
	Theme       Theme
	M           *Maze
	Decor       [][]rune
	Player      point
	Treasure    point
	Ladder      point
	HasTreasure bool
	Potion      point // optional hunting potion, one per level
	PotionTaken bool
	Power       int // ticks of hunting left after drinking the potion
	Chain       int // monsters caught on the current potion (points double)
	Score       int // whole-run score, carried from level to level
	Kills       int // monsters caught this level
	Enemies     []*Enemy
	Seen        [][]bool
	Visible     [][]bool
	Radius      int // lantern radius
	Turn        int // clock ticks on this level
	Steps       int // player moves made
	Msg         string
	Dead        bool
	rng         *rand.Rand
}

func newGrid(w, h int) [][]bool {
	g := make([][]bool, h)
	for y := range g {
		g[y] = make([]bool, w)
	}
	return g
}

// newLevel builds a fresh random level. avoid is the previous level's layout,
// so the style changes from one floor to the next.
func newLevel(level int, rng *rand.Rand, avoid string) *Game {
	theme := themes[(level-1)%len(themes)]
	layout := layouts[rng.Intn(len(layouts))]
	for layout.Name == avoid {
		layout = layouts[rng.Intn(len(layouts))]
	}
	layout = layout.jitter(rng)

	// Levels grow as you descend, with some random variation in shape.
	w := oddIn(rng, min(25+4*(level-1), 61), min(33+4*(level-1), 71))
	h := oddIn(rng, min(15+2*(level-1), 27), min(21+2*(level-1), 35))

	g := &Game{
		Level:   level,
		Name:    theme.Place + " " + layout.Name,
		Layout:  layout.Name,
		Theme:   theme,
		M:       NewMaze(w, h, layout, rng),
		Seen:    newGrid(w, h),
		Visible: newGrid(w, h),
		Radius:  max(4, 7-(level-1)/2),
		rng:     rng,
	}

	// Random start; treasure well away from it; ladder away from both.
	g.Player = randOddCell(rng, w, h)
	startDist := g.M.Distances(g.Player)
	maxS := maxDist(startDist)
	g.Treasure = g.pickCell(func(p point) bool { return startDist[p.Y][p.X] >= maxS*6/10 }, startDist)
	treasureDist := g.M.Distances(g.Treasure)
	maxT := maxDist(treasureDist)
	g.Ladder = g.pickCell(func(p point) bool {
		return p != g.Treasure && treasureDist[p.Y][p.X] >= maxT/2 && startDist[p.Y][p.X] >= maxS*4/10
	}, treasureDist)
	g.Potion = g.pickCell(func(p point) bool {
		return p != g.Treasure && p != g.Ladder && startDist[p.Y][p.X] >= maxS*3/10
	}, startDist)
	if g.Potion == g.Ladder || g.Potion == g.Treasure {
		g.PotionTaken = true // tiny level with no room for one
	}

	// Monsters spawn far from the player both by walking distance and in a
	// straight line (ghosts ignore walls). On a cramped level the distance is
	// relaxed, but never below minSpawnDist; we'd rather spawn fewer monsters.
	count := min(2+(level-1)/2, 6) // 2,2,3,3,4,4,5,5,6
	for _, minD := range []int{max(12, maxS*35/100), 10, minSpawnDist} {
		var cands []point
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				p := point{x, y}
				if !g.M.Wall[y][x] && startDist[y][x] >= minD && manhattan(p, g.Player) >= minD && p != g.Treasure && p != g.Ladder && p != g.Potion && g.enemyAt(p) == nil {
					cands = append(cands, p)
				}
			}
		}
		rng.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		for _, p := range cands {
			if len(g.Enemies) == count {
				break
			}
			g.Enemies = append(g.Enemies, &Enemy{P: p, T: theme})
		}
		if len(g.Enemies) == count {
			break
		}
	}

	// Themed floor details.
	g.Decor = make([][]rune, h)
	for y := range g.Decor {
		g.Decor[y] = make([]rune, w)
		for x := range g.Decor[y] {
			if !g.M.Wall[y][x] && rng.Float64() < 0.07 {
				g.Decor[y][x] = theme.Decor[rng.Intn(len(theme.Decor))]
			}
		}
	}

	g.updateVisibility()
	return g
}

func maxDist(dist [][]int) int {
	m := 0
	for _, row := range dist {
		for _, d := range row {
			m = max(m, d)
		}
	}
	return m
}

// pickCell returns a random open cell (not the player's) that satisfies ok,
// or the cell farthest by fallback distance if none does.
func (g *Game) pickCell(ok func(point) bool, fallback [][]int) point {
	var cands []point
	best, bestD := g.Player, -1
	for y := 0; y < g.M.H; y++ {
		for x := 0; x < g.M.W; x++ {
			p := point{x, y}
			if g.M.Wall[y][x] || p == g.Player {
				continue
			}
			if ok(p) {
				cands = append(cands, p)
			}
			if fallback[y][x] > bestD && p != g.Treasure {
				best, bestD = p, fallback[y][x]
			}
		}
	}
	if len(cands) == 0 {
		return best
	}
	return cands[g.rng.Intn(len(cands))]
}

func (g *Game) enemyAt(p point) *Enemy {
	for _, e := range g.Enemies {
		if e.P == p && e.Gone == 0 {
			return e
		}
	}
	return nil
}

// updateVisibility lights cells inside the lantern radius that have line of sight.
func (g *Game) updateVisibility() {
	for y := range g.Visible {
		for x := range g.Visible[y] {
			g.Visible[y][x] = false
		}
	}
	r := g.Radius
	for y := max(0, g.Player.Y-r); y <= min(g.M.H-1, g.Player.Y+r); y++ {
		for x := max(0, g.Player.X-r); x <= min(g.M.W-1, g.Player.X+r); x++ {
			dx, dy := x-g.Player.X, y-g.Player.Y
			if dx*dx+dy*dy > r*r {
				continue
			}
			if g.M.LineOfSight(g.Player, point{x, y}) {
				g.Visible[y][x] = true
				g.Seen[y][x] = true
			}
		}
	}
}

// Step moves the player by (dx,dy) immediately, outside the clock.
// It returns true when the player takes the ladder down.
func (g *Game) Step(dx, dy int) bool {
	if g.Dead {
		return false
	}
	target := g.Player
	if dx != 0 || dy != 0 {
		target = point{g.Player.X + dx, g.Player.Y + dy}
		if !g.M.InBounds(target.X, target.Y) || g.M.Wall[target.Y][target.X] {
			g.Msg = "A wall blocks the way."
			return false
		}
		g.Steps++
	}
	g.Player = target
	g.Msg = ""

	if e := g.enemyAt(g.Player); e != nil {
		if g.Power == 0 {
			g.die(e.T.Name)
			return false
		}
		g.catch(e)
	}
	if g.Player == g.Potion && !g.PotionTaken {
		g.PotionTaken = true
		g.Power, g.Chain = potionTicks, 0
		g.Score += 50
		g.Msg = "You drink the potion. Now YOU are the hunter!"
	}
	if g.Player == g.Treasure && !g.HasTreasure {
		g.HasTreasure = true
		g.Score += 100 * g.Level
		g.Msg = fmt.Sprintf("You found the treasure! +%d. The ladder is unlocked.", 100*g.Level)
	}
	if g.Player == g.Ladder {
		if g.HasTreasure {
			g.Score += g.ClearBonus()
			return true
		}
		g.Msg = "The ladder is sealed. Find the treasure first."
	}
	g.updateVisibility()
	g.checkTouch()
	return false
}

// Tick advances the game clock one step: monsters act on their schedule.
func (g *Game) Tick() {
	if g.Dead {
		return
	}
	g.Turn++
	if g.Power > 0 {
		g.Power--
		if g.Power == 0 {
			g.Msg = "The potion wears off. Run!"
		}
	}
	if g.Turn > graceTicks { // monsters stay still while they wake up
		g.moveEnemies()
	}
	g.updateVisibility()
	g.checkTouch()
}

// checkTouch ends the game if any monster reaches the player's cell, or,
// while the potion lasts, lets the player catch it instead.
func (g *Game) checkTouch() {
	if g.Dead {
		return
	}
	for _, e := range g.Enemies {
		if e.Gone > 0 || e.P != g.Player {
			continue
		}
		if g.Power > 0 {
			g.catch(e)
			continue
		}
		g.die(e.T.Name)
		return
	}
}

// catch removes a monster for a while and scores it: 200, 400, 800, then
// 1600 for each further catch on the same potion.
func (g *Game) catch(e *Enemy) {
	pts := 200 << g.Chain
	g.Chain = min(g.Chain+1, 3)
	g.Score += pts
	g.Kills++
	e.Gone, e.Alert, e.Lost = respawnTicks, false, 0
	g.Msg = fmt.Sprintf("You caught a %s! +%d", e.T.Name, pts)
}

// ClearBonus is awarded for taking the ladder: more on deeper levels, plus a
// speed bonus that runs out after 90 seconds on the level.
func (g *Game) ClearBonus() int {
	return 200*g.Level + max(0, 180-g.Turn)*g.Level
}

// respawn returns a caught monster somewhere far from the player.
func (g *Game) respawn(e *Enemy, dist [][]int) {
	var cands []point
	for y := 1; y < g.M.H-1; y++ {
		for x := 1; x < g.M.W-1; x++ {
			p := point{x, y}
			if !g.M.Wall[y][x] && dist[y][x] >= minSpawnDist && manhattan(p, g.Player) >= minSpawnDist && g.enemyAt(p) == nil {
				cands = append(cands, p)
			}
		}
	}
	if len(cands) == 0 {
		e.Gone = 1 // try again next tick
		return
	}
	e.P, e.Dir = cands[g.rng.Intn(len(cands))], point{}
}

func (g *Game) die(by string) {
	g.Dead = true
	g.Msg = fmt.Sprintf("A %s touched you. GAME OVER.", by)
}

func (g *Game) moveEnemies() {
	dist := g.M.Distances(g.Player)
	for _, e := range g.Enemies {
		if e.Gone > 0 {
			if e.Gone--; e.Gone == 0 {
				g.respawn(e, dist)
			}
			continue
		}
		if g.senses(e, dist) {
			e.Alert, e.Lost = true, 0
		} else if e.Alert {
			e.Lost++
			if e.Lost > e.T.Lose {
				e.Alert = false
			}
		}
		scared := g.Power > 0
		every := e.T.Wander
		if e.Alert {
			every = e.T.Chase
			if scared {
				every++ // fleeing monsters are a little slower, so they can be caught
			}
		}
		if g.Turn%every != 0 {
			continue
		}
		from := e.P
		switch {
		case e.Alert && scared:
			g.flee(e, dist)
		case e.Alert && e.T.PassWalls:
			g.stepGhost(e)
		case e.Alert:
			g.stepWalker(e, dist)
		default:
			g.wander(e)
		}
		if e.P != from {
			e.Dir = point{e.P.X - from.X, e.P.Y - from.Y}
		}
		if e.P == g.Player {
			return // caught; checkTouch reports it
		}
	}
}

// CanSee reports whether the player can see a monster: lit by the lantern,
// or, for ghosts, glowing anywhere inside the lantern radius, even in a wall.
func (g *Game) CanSee(e *Enemy) bool {
	if g.Visible[e.P.Y][e.P.X] {
		return true
	}
	dx, dy := e.P.X-g.Player.X, e.P.Y-g.Player.Y
	return e.T.PassWalls && dx*dx+dy*dy <= g.Radius*g.Radius
}

// blocked reports whether another monster already stands on p, so monsters
// never stack into what looks like a single one.
func (g *Game) blocked(p point) bool {
	return p != g.Player && g.enemyAt(p) != nil
}

func (g *Game) senses(e *Enemy, dist [][]int) bool {
	// Walkers see you along a clear line or hear you close by; ghosts feel
	// you through walls.
	md := manhattan(e.P, g.Player)
	if e.T.PassWalls {
		return md <= e.T.Sight
	}
	if d := dist[e.P.Y][e.P.X]; d >= 0 && d <= e.T.Hear {
		return true
	}
	return md <= e.T.Sight && g.M.LineOfSight(e.P, g.Player)
}

// wander roams the corridors: mostly straight on, turning at junctions,
// turning back only at dead ends.
func (g *Game) wander(e *Enemy) {
	open := func(d point) bool {
		n := point{e.P.X + d.X, e.P.Y + d.Y}
		if n.X < 1 || n.Y < 1 || n.X > g.M.W-2 || n.Y > g.M.H-2 {
			return false
		}
		return (e.T.PassWalls || !g.M.Wall[n.Y][n.X]) && !g.blocked(n)
	}
	back := point{-e.Dir.X, -e.Dir.Y}
	var opts []point
	for _, d := range dirs4 {
		if open(d) && (d != back || e.Dir == point{}) {
			opts = append(opts, d)
		}
	}
	switch {
	case e.Dir != point{} && open(e.Dir) && g.rng.Float64() < 0.75:
	case len(opts) > 0:
		e.Dir = opts[g.rng.Intn(len(opts))]
	case open(back):
		e.Dir = back
	default:
		return
	}
	e.P = point{e.P.X + e.Dir.X, e.P.Y + e.Dir.Y}
}

// stepWalker moves to a random neighbour that is closer to the player.
func (g *Game) stepWalker(e *Enemy, dist [][]int) {
	cur := dist[e.P.Y][e.P.X]
	var better []point
	for _, d := range dirs4 {
		n := point{e.P.X + d.X, e.P.Y + d.Y}
		if g.M.InBounds(n.X, n.Y) && !g.M.Wall[n.Y][n.X] && dist[n.Y][n.X] >= 0 && dist[n.Y][n.X] < cur && !g.blocked(n) {
			better = append(better, n)
		}
	}
	if len(better) > 0 {
		e.P = better[g.rng.Intn(len(better))]
	}
}

// flee moves away from the player: by walking distance for walkers, in a
// straight line for ghosts. A cornered monster stays put.
func (g *Game) flee(e *Enemy, dist [][]int) {
	score := func(p point) int {
		if e.T.PassWalls {
			return manhattan(p, g.Player)
		}
		return dist[p.Y][p.X]
	}
	var best []point
	bestScore := score(e.P)
	for _, d := range dirs4 {
		n := point{e.P.X + d.X, e.P.Y + d.Y}
		if n.X < 1 || n.Y < 1 || n.X > g.M.W-2 || n.Y > g.M.H-2 || g.blocked(n) || n == g.Player {
			continue
		}
		if !e.T.PassWalls && g.M.Wall[n.Y][n.X] {
			continue
		}
		switch sc := score(n); {
		case sc > bestScore:
			bestScore, best = sc, []point{n}
		case sc == bestScore && len(best) > 0:
			best = append(best, n)
		}
	}
	if len(best) > 0 {
		e.P = best[g.rng.Intn(len(best))]
	}
}

// stepGhost drifts toward the player through walls, with some randomness.
func (g *Game) stepGhost(e *Enemy) {
	var opts []point
	for _, d := range dirs4 {
		n := point{e.P.X + d.X, e.P.Y + d.Y}
		if n.X >= 1 && n.Y >= 1 && n.X <= g.M.W-2 && n.Y <= g.M.H-2 && !g.blocked(n) {
			opts = append(opts, n)
		}
	}
	if len(opts) == 0 {
		return
	}
	if g.rng.Float64() < 0.3 {
		e.P = opts[g.rng.Intn(len(opts))]
		return
	}
	best := opts[0]
	for _, n := range opts[1:] {
		if manhattan(n, g.Player) < manhattan(best, g.Player) {
			best = n
		}
	}
	e.P = best
}
