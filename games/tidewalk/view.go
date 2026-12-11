package main

import (
	"fmt"
	"strings"
)

// render draws the river as text. It is 40 columns wide and 14 rows tall.
func render(g *Game) string {
	var b strings.Builder
	fmt.Fprintf(&b, "  TIDEWALK   crossings %d/%d   score %d   clock %d/%d\n\n",
		g.Crossings, crossWanted, g.Score, g.Clock, maxTicks)
	for row := farRow; row <= startRow; row++ {
		b.WriteString("  ")
		for x := 0; x < width; x++ {
			switch {
			case row == g.Row && x == g.X:
				b.WriteByte('@')
			case row == farRow:
				b.WriteByte('\'')
			case row == startRow:
				b.WriteByte('.')
			case g.safe(row, x, g.Clock):
				b.WriteByte('=')
			default:
				b.WriteByte('~')
			}
		}
		switch {
		case row == farRow:
			b.WriteString("  far shore")
		case row == startRow:
			b.WriteString("  near shore")
		default:
			l := g.Lanes[row-1]
			dir := "<-"
			if l.Dir > 0 {
				dir = "->"
			}
			fmt.Fprintf(&b, "  lane %d %s every %d", row, dir, l.Period)
		}
		b.WriteByte('\n')
	}
	b.WriteString("\n")
	switch {
	case g.Dead:
		fmt.Fprintf(&b, "  Drowned: %s. Press r to play again.\n", g.Cause)
	case g.Crossings >= crossWanted:
		fmt.Fprintf(&b, "  You crossed the river %d times. Press r for a new river.\n", crossWanted)
	case g.Clock >= maxTicks:
		b.WriteString("  Out of time. Press r for a new river.\n")
	default:
		b.WriteString("  Get to the far shore. Logs carry you, water drowns you.\n")
	}
	b.WriteString("  wasd or arrows move, space waits, q quits\n")
	return b.String()
}
