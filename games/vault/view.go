package main

import (
	"fmt"
	"strings"
)

// render draws the vault as text. It stays well inside 80x24.
func render(g *Game) string {
	var b strings.Builder
	fmt.Fprintf(&b, "  VAULT   guesses %d/%d   locked best %d/%d   score %d\n\n",
		len(g.History), maxGuesses, g.BestLocked(), dials, g.Score())
	b.WriteString("  Dials: a d move, w s turn, enter submits\n")
	b.WriteString("  Your code:  ")
	for i, d := range g.Draft {
		if i == g.Cursor && !g.Done() {
			fmt.Fprintf(&b, "[%d] ", d)
		} else {
			fmt.Fprintf(&b, " %d  ", d)
		}
	}
	b.WriteString("\n\n  #  code       locked  warm\n")
	for i, h := range g.History {
		fmt.Fprintf(&b, "  %-2d %d %d %d %d    %d       %d\n", i+1, h.Code[0], h.Code[1], h.Code[2], h.Code[3], h.Locked, h.Warm)
	}
	for i := len(g.History); i < maxGuesses; i++ {
		b.WriteString("  " + strings.Repeat(" ", 2) + "\n")
	}
	b.WriteString("\n")
	switch {
	case g.Won():
		fmt.Fprintf(&b, "  The vault opens in %d guesses. Press r for a new vault.\n", len(g.History))
	case g.Done():
		fmt.Fprintf(&b, "  Out of guesses. The code was %d %d %d %d. Press r to try again.\n",
			g.Secret[0], g.Secret[1], g.Secret[2], g.Secret[3])
	default:
		b.WriteString("  locked = right digit, right dial.  warm = right digit, one dial off.\n")
	}
	b.WriteString("  q quits\n")
	return b.String()
}
