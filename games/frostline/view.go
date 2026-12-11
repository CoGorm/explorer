package main

import (
	"fmt"
	"strings"
)

// render draws the farm as text. It stays well inside 80x24.
func render(g *Game) string {
	var b strings.Builder
	fmt.Fprintf(&b, "  FROSTLINE   day %d/%d   gold %d/%d\n\n", g.Day, maxDay, g.Gold, winGold)
	if !g.Over {
		fmt.Fprintf(&b, "  Tonight: %s\n\n", g.Tonight())
	} else {
		b.WriteString("\n")
	}
	for row := 0; row < 2; row++ {
		b.WriteString("  ")
		for col := 0; col < plots/2; col++ {
			i := row*(plots/2) + col
			fmt.Fprintf(&b, "[%d %-8s] ", i+1, plotLabel(g.Plots[i]))
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
	switch {
	case g.Won:
		fmt.Fprintf(&b, "  You won on day %d with %d gold. Score %d. Press r to farm again.\n", g.Day, g.Gold, g.Score())
	case g.Over:
		fmt.Fprintf(&b, "  Game over: %s. Press r to farm again.\n", g.Reason)
	default:
		b.WriteString("  Press 1-6 to plant an empty plot or harvest a ripe one. n ends the day.\n")
	}
	b.WriteString("  r restarts after the game ends, q quits\n")
	return b.String()
}

func plotLabel(p Plot) string {
	switch {
	case !p.Planted:
		return "empty"
	case p.Ripe():
		return "RIPE"
	default:
		return fmt.Sprintf("grow %d/%d", p.Growth, ripeDays)
	}
}
