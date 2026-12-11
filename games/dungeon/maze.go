package main

import "math/rand"

// Maze is a grid where true means wall. Maze passages sit on odd coordinates.
type Maze struct {
	W, H  int
	Wall  [][]bool
	Rooms []rect
}

type point struct{ X, Y int }

type rect struct{ X, Y, W, H int }

var dirs4 = []point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

// Layout describes a level's generation style.
type Layout struct {
	Name     string
	Loops    float64 // chance to knock out a wall between passages
	Straight float64 // chance the carver keeps going the same way (long halls)
	Rooms    int     // rectangular chambers carved on top of the maze
	RoomMax  int     // largest room width (odd)
	Blobs    int     // drunkard-walk caverns carved on top of the maze
	BlobSize int     // steps per cavern walk
}

var layouts = []Layout{
	{Name: "Labyrinth", Loops: 0.06},
	{Name: "Halls", Loops: 0.08, Straight: 0.75},
	{Name: "Crypt", Loops: 0.05, Straight: 0.3, Rooms: 5, RoomMax: 7},
	{Name: "Caverns", Loops: 0.14, Straight: 0.1, Blobs: 4, BlobSize: 60},
}

// jitter varies a layout so two levels of the same style still differ.
func (l Layout) jitter(rng *rand.Rand) Layout {
	l.Loops *= 0.6 + 0.8*rng.Float64()
	if l.Rooms > 0 {
		l.Rooms = max(2, l.Rooms-2+rng.Intn(5))
	}
	if l.Blobs > 0 {
		l.Blobs = max(2, l.Blobs-1+rng.Intn(3))
		l.BlobSize = l.BlobSize/2 + rng.Intn(l.BlobSize)
	}
	return l
}

// oddIn returns a random odd number in [lo, hi].
func oddIn(rng *rand.Rand, lo, hi int) int {
	if lo%2 == 0 {
		lo++
	}
	if hi%2 == 0 {
		hi--
	}
	if hi < lo {
		hi = lo
	}
	return lo + 2*rng.Intn((hi-lo)/2+1)
}

func randOddCell(rng *rand.Rand, w, h int) point {
	return point{1 + 2*rng.Intn((w-1)/2), 1 + 2*rng.Intn((h-1)/2)}
}

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

// NewMaze carves a perfect maze (every cell reachable, full of dead ends),
// then layers rooms, caverns and extra openings on top. Carving only ever
// opens cells next to already-open ones, so the level stays fully connected.
func NewMaze(w, h int, l Layout, rng *rand.Rand) *Maze {
	m := &Maze{W: w, H: h, Wall: make([][]bool, h)}
	for y := range m.Wall {
		m.Wall[y] = make([]bool, w)
		for x := range m.Wall[y] {
			m.Wall[y][x] = true
		}
	}

	// Recursive backtracker with an optional bias toward straight runs.
	type frame struct{ p, d point }
	start := randOddCell(rng, w, h)
	m.Wall[start.Y][start.X] = false
	stack := []frame{{p: start}}
	steps := []point{{0, -2}, {0, 2}, {-2, 0}, {2, 0}}
	for len(stack) > 0 {
		top := stack[len(stack)-1]
		rng.Shuffle(len(steps), func(i, j int) { steps[i], steps[j] = steps[j], steps[i] })
		if (top.d != point{}) && rng.Float64() < l.Straight {
			for i, d := range steps {
				if d == top.d {
					steps[0], steps[i] = steps[i], steps[0]
				}
			}
		}
		carved := false
		for _, d := range steps {
			nx, ny := top.p.X+d.X, top.p.Y+d.Y
			if nx < 1 || ny < 1 || nx > w-2 || ny > h-2 || !m.Wall[ny][nx] {
				continue
			}
			m.Wall[top.p.Y+d.Y/2][top.p.X+d.X/2] = false
			m.Wall[ny][nx] = false
			stack = append(stack, frame{point{nx, ny}, d})
			carved = true
			break
		}
		if !carved {
			stack = stack[:len(stack)-1]
		}
	}

	// Rooms: odd-aligned rectangles, so their edges meet maze passages.
	for i := 0; i < l.Rooms; i++ {
		rw := 3 + 2*rng.Intn(max(1, (l.RoomMax-1)/2))
		rh := 3 + 2*rng.Intn(2)
		if rw >= w-2 || rh >= h-2 {
			continue
		}
		r := rect{1 + 2*rng.Intn((w-rw)/2), 1 + 2*rng.Intn((h-rh)/2), rw, rh}
		for y := r.Y; y < r.Y+r.H; y++ {
			for x := r.X; x < r.X+r.W; x++ {
				m.Wall[y][x] = false
			}
		}
		m.Rooms = append(m.Rooms, r)
	}

	// Caverns: a random walk from an open cell, carving as it goes.
	for i := 0; i < l.Blobs; i++ {
		p := randOddCell(rng, w, h)
		for s := 0; s < l.BlobSize; s++ {
			m.Wall[p.Y][p.X] = false
			d := dirs4[rng.Intn(4)]
			p = point{clamp(p.X+d.X, 1, w-2), clamp(p.Y+d.Y, 1, h-2)}
		}
	}

	// Loops: a wall between two passages (exactly one coordinate even) can be
	// removed, connecting two already-reachable spots.
	for y := 1; y <= h-2; y++ {
		for x := 1; x <= w-2; x++ {
			if !m.Wall[y][x] || (x%2 == 0) == (y%2 == 0) {
				continue
			}
			horiz := !m.Wall[y][x-1] && !m.Wall[y][x+1]
			vert := !m.Wall[y-1][x] && !m.Wall[y+1][x]
			if (horiz || vert) && rng.Float64() < l.Loops {
				m.Wall[y][x] = false
			}
		}
	}
	return m
}

func (m *Maze) InBounds(x, y int) bool {
	return x >= 0 && y >= 0 && x < m.W && y < m.H
}

// Distances returns walking distance from `from` to every open cell (-1 if unreachable).
func (m *Maze) Distances(from point) [][]int {
	d := make([][]int, m.H)
	for y := range d {
		d[y] = make([]int, m.W)
		for x := range d[y] {
			d[y][x] = -1
		}
	}
	d[from.Y][from.X] = 0
	q := []point{from}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for _, dd := range dirs4 {
			nx, ny := c.X+dd.X, c.Y+dd.Y
			if m.InBounds(nx, ny) && !m.Wall[ny][nx] && d[ny][nx] < 0 {
				d[ny][nx] = d[c.Y][c.X] + 1
				q = append(q, point{nx, ny})
			}
		}
	}
	return d
}

// LineOfSight uses Bresenham's line; walls block the view. The endpoint itself may be a wall.
func (m *Maze) LineOfSight(a, b point) bool {
	x0, y0, x1, y1 := a.X, a.Y, b.X, b.Y
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		if x0 == x1 && y0 == y1 {
			return true
		}
		if m.Wall[y0][x0] {
			return false
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func manhattan(a, b point) int {
	return abs(a.X-b.X) + abs(a.Y-b.Y)
}
