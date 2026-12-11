package main

// The bot searches forward in space and time. The river's future is fixed by
// the clock, so it finds the shortest run of inputs to the far shore and plays
// the first of them. It looks at the whole river, which a player can also see.

const horizon = 60 // beats to look ahead

var moves = []Action{Wait, Up, Down, Left, Right}

type state struct{ row, x, dt int }

func botAction(g *Game) Action {
	type item struct {
		s     state
		first Action
	}
	seen := map[state]bool{{g.Row, g.X, 0}: true}
	queue := []item{{state{g.Row, g.X, 0}, Wait}}
	for len(queue) > 0 {
		it := queue[0]
		queue = queue[1:]
		if it.s.dt >= horizon {
			continue
		}
		for _, a := range moves {
			first := it.first
			if it.s.dt == 0 {
				first = a
			}
			row, x := it.s.row, it.s.x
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
			t := g.Clock + it.s.dt
			if row == farRow {
				return first
			}
			if !g.safe(row, x, t) {
				continue
			}
			x = mod(x+g.carry(row, t+1), width)
			ns := state{row, x, it.s.dt + 1}
			if g.safe(row, x, t+1) && !seen[ns] {
				seen[ns] = true
				queue = append(queue, item{ns, first})
			}
		}
	}
	return Wait
}
