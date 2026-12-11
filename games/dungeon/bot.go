package main

// The demo bot: plays like a careful human. It sees only lit and remembered
// cells (unless omniscient), heads for the treasure then the ladder, explores
// the unknown optimistically, and routes around monsters it can see.

import "container/heap"

type pqItem struct {
	p    point
	cost int
}
type pq []pqItem

func (q pq) Len() int           { return len(q) }
func (q pq) Less(i, j int) bool { return q[i].cost < q[j].cost }
func (q pq) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *pq) Push(x any)        { *q = append(*q, x.(pqItem)) }
func (q *pq) Pop() any          { o := *q; it := o[len(o)-1]; *q = o[:len(o)-1]; return it }

func visibleMonsters(g *Game, omni bool) []point {
	var ms []point
	for _, e := range g.Enemies {
		if omni || g.CanSee(e) {
			ms = append(ms, e.P)
		}
	}
	return ms
}

func minMonsterDist(p point, ms []point) int {
	d := 1 << 30
	for _, m := range ms {
		d = min(d, manhattan(p, m))
	}
	return d
}

func danger(p point, ms []point) int {
	switch d := minMonsterDist(p, ms); {
	case d <= 1:
		return 1000
	case d == 2:
		return 40
	case d == 3:
		return 10
	case d == 4:
		return 3
	}
	return 0
}

// botKey picks the next key, or "" to stand still this beat.
func botKey(g *Game, omni bool) string {
	known := func(p point) bool { return omni || g.Seen[p.Y][p.X] }
	passable := func(p point) bool {
		if p.X <= 0 || p.Y <= 0 || p.X >= g.M.W-1 || p.Y >= g.M.H-1 {
			return false
		}
		return !known(p) || !g.M.Wall[p.Y][p.X] // unknown cells: optimistic
	}

	// Visible monsters are threats, or prey while the potion has time left.
	hunting := g.Power > 2
	var ms, prey []point
	for _, e := range g.Enemies {
		if e.Gone > 0 || !(omni || g.CanSee(e)) {
			continue
		}
		switch {
		case !hunting:
			ms = append(ms, e.P)
		case !g.M.Wall[e.P.Y][e.P.X]: // ghosts inside walls can't be reached
			prey = append(prey, e.P)
		}
	}

	// plan runs Dijkstra (with a danger cost around threats) to the nearest
	// cell satisfying isGoal, returning the first step and the path cost.
	plan := func(isGoal func(point) bool) (point, int, bool) {
		dist := map[point]int{g.Player: 0}
		prev := map[point]point{}
		q := &pq{{g.Player, 0}}
		for q.Len() > 0 {
			it := heap.Pop(q).(pqItem)
			if it.cost > dist[it.p] {
				continue
			}
			if isGoal(it.p) {
				step := it.p
				for step != g.Player && prev[step] != g.Player {
					step = prev[step]
				}
				return step, it.cost, true
			}
			for _, d := range dirs4 {
				n := point{it.p.X + d.X, it.p.Y + d.Y}
				if !passable(n) {
					continue
				}
				c := it.cost + 1 + danger(n, ms)
				if old, ok := dist[n]; !ok || c < old {
					dist[n], prev[n] = c, it.p
					heap.Push(q, pqItem{n, c})
				}
			}
		}
		return g.Player, 0, false
	}
	is := func(t point) func(point) bool { return func(p point) bool { return p == t } }

	step, found := g.Player, false
	// 1. Hunting: chase a monster we can reach before the potion runs out.
	if len(prey) > 0 {
		s, cost, ok := plan(func(p point) bool {
			for _, q := range prey {
				if p == q {
					return true
				}
			}
			return false
		})
		if ok && cost <= g.Power*2 {
			step, found = s, true
		}
	}
	// 2. Monsters about and a potion in sight: go and drink it.
	if !found && !g.PotionTaken && known(g.Potion) && len(ms) > 0 {
		if s, cost, ok := plan(is(g.Potion)); ok && cost <= 40 {
			step, found = s, true
		}
	}
	// 3. Treasure, then ladder; explore until we have seen the one we need.
	if !found {
		target := g.Treasure
		if g.HasTreasure {
			target = g.Ladder
		}
		goal := is(target)
		if !known(target) {
			goal = func(p point) bool { return !known(p) }
		}
		step, _, found = plan(goal)
	}

	// Never walk into a touch. If the plan is deadly, take the safest option.
	if step == g.Player || minMonsterDist(step, ms) <= 1 {
		best, bestD := g.Player, minMonsterDist(g.Player, ms)
		for _, d := range dirs4 {
			n := point{g.Player.X + d.X, g.Player.Y + d.Y}
			if !g.M.Wall[n.Y][n.X] && minMonsterDist(n, ms) > bestD {
				best, bestD = n, minMonsterDist(n, ms)
			}
		}
		if step == g.Player || bestD > minMonsterDist(step, ms) {
			step = best
		}
	}
	switch (point{step.X - g.Player.X, step.Y - g.Player.Y}) {
	case point{0, -1}:
		return "w"
	case point{0, 1}:
		return "s"
	case point{-1, 0}:
		return "a"
	case point{1, 0}:
		return "d"
	}
	return ""
}
