package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

var (
	colGold   = lipgloss.Color("#ffd75f")
	colCyan   = lipgloss.Color("#5fd7ff")
	colRed    = lipgloss.Color("#ff5f5f")
	colText   = lipgloss.Color("#d8dee9")
	colMuted  = lipgloss.Color("#6c7086")
	colAccent = lipgloss.Color("#b48ead")
	colPotion = lipgloss.Color("#c678dd")
	colScared = lipgloss.Color("#81a1c1")
)

const panelWidth = 28 // inside the border, padding included

func (g *Game) style(fg lipgloss.Color, lit, bold bool) lipgloss.Style {
	s := lipgloss.NewStyle().Foreground(fg).Bold(bold)
	if lit {
		s = s.Background(g.Theme.LitBg)
	}
	return s
}

// cell draws one map square. reveal shows the whole dungeon (used on game over).
func (g *Game) cell(x, y int, reveal bool) string {
	p := point{x, y}
	t := g.Theme
	lit := g.Visible[y][x] || reveal
	if !g.Seen[y][x] && !lit {
		return " "
	}
	if p == g.Player {
		if g.Dead {
			return g.style(colRed, true, true).Render("X") // where it got you
		}
		return g.style(colGold, true, true).Render("@")
	}
	if e := g.enemyAt(p); e != nil && (reveal || g.CanSee(e)) {
		st := g.style(e.T.Color, true, true)
		switch {
		case g.Power > 0 && g.Power <= 4 && g.Turn%2 == 0:
			st = g.style(colText, true, true) // flashing: the potion is running out
		case g.Power > 0:
			st = g.style(colScared, true, true) // scared: catch it!
		case e.Alert:
			st = st.Reverse(true) // hunting you
		}
		return st.Render(string(e.T.Glyph))
	}
	if !g.PotionTaken && p == g.Potion {
		return g.style(colPotion, lit, true).Render("!")
	}
	if !g.HasTreasure && p == g.Treasure {
		return g.style(colGold, lit, true).Render("$")
	}
	if p == g.Ladder {
		if g.HasTreasure {
			return g.style(colCyan, lit, true).Render(">")
		}
		return g.style(colMuted, lit, false).Render(">")
	}
	if g.M.Wall[y][x] {
		if lit {
			return g.style(t.WallLit, true, false).Render("█")
		}
		return g.style(t.WallDim, false, false).Render("█")
	}
	if d := g.Decor[y][x]; d != 0 {
		if lit {
			return g.style(t.DecorColor, true, false).Render(string(d))
		}
		return g.style(t.FloorDim, false, false).Render(string(d))
	}
	if lit {
		return g.style(t.FloorLit, true, false).Render("·")
	}
	return g.style(t.FloorDim, false, false).Render("·")
}

func fmtClock(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}

func label(k, v string) string {
	return lipgloss.NewStyle().Foreground(colMuted).Render(fmt.Sprintf("%-9s", k)) +
		lipgloss.NewStyle().Foreground(colText).Bold(true).Render(v)
}

func (m model) panel() string {
	g := m.g
	treasure, ladder := "hidden", "sealed"
	if g.HasTreasure {
		treasure, ladder = "found", "open"
	}
	potion := "hidden"
	switch {
	case g.Power > 0:
		potion = "active"
	case g.PotionTaken:
		potion = "used"
	case g.Seen[g.Potion.Y][g.Potion.X]:
		potion = "spotted (!)"
	}
	bars := strings.Repeat("▮", g.Radius) + strings.Repeat("▯", max(0, 7-g.Radius))
	monsters := lipgloss.NewStyle().Foreground(g.Theme.Color).Bold(true).Render(
		fmt.Sprintf("%s x%d", g.Theme.Name, len(g.Enemies)))

	lines := []string{
		lipgloss.NewStyle().Foreground(colAccent).Bold(true).Render("◆ DUNGEON DELVE ◆"),
		"",
		lipgloss.NewStyle().Foreground(colGold).Bold(true).Render(fmt.Sprintf("LEVEL %d", g.Level)),
		lipgloss.NewStyle().Foreground(g.Theme.WallLit).Italic(true).Render(g.Name),
		"",
		label("Score", fmt.Sprint(g.Score)),
		label("Best", fmt.Sprint(max(m.best, g.Score))),
		label("Time", fmtClock(m.elapsed)),
		label("Lantern", bars),
		label("Treasure", treasure),
		label("Ladder", ladder),
		label("Potion", potion),
		lipgloss.NewStyle().Foreground(colMuted).Render(fmt.Sprintf("%-9s", "Monsters")) + monsters,
		"",
	}
	if g.Power > 0 && !g.Dead {
		left := time.Duration(g.Power) * tickEvery
		lines = append(lines, lipgloss.NewStyle().Foreground(colPotion).Bold(true).Render(
			fmt.Sprintf("You are HUNTING! %.1fs", left.Seconds())), "")
	}
	if g.Hunted() && !g.Dead && !g.Asleep() {
		lines = append(lines, lipgloss.NewStyle().Foreground(colRed).Bold(true).Render("You are being hunted!"), "")
	}
	if g.Asleep() && !g.Dead {
		wake := time.Duration(graceTicks-g.Turn) * tickEvery
		lines = append(lines, lipgloss.NewStyle().Foreground(colGold).Render(
			fmt.Sprintf("They stir in %.1fs...", wake.Seconds())), "")
	}
	if g.Dead {
		lines = append(lines,
			lipgloss.NewStyle().Foreground(colRed).Bold(true).Render("GAME OVER"))
		if m.newBest {
			lines = append(lines, lipgloss.NewStyle().Foreground(colGold).Bold(true).Render("NEW HIGH SCORE!"))
		}
		lines = append(lines,
			lipgloss.NewStyle().Foreground(colText).Render("r  play again   q  quit"))
	} else {
		lines = append(lines,
			lipgloss.NewStyle().Foreground(colMuted).Render("wasd / hjkl / arrows"),
			lipgloss.NewStyle().Foreground(colMuted).Render("q  quit"))
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colAccent).
		Padding(0, 1).
		Width(panelWidth).
		Render(strings.Join(lines, "\n"))
}

// View draws the map through a camera that follows the player, so levels of
// any size fit the terminal (80x24 or larger).
func (m model) View() string {
	g := m.g
	panel := m.panel()
	availW := m.width - lipgloss.Width(panel) - 1 - 2 // gap + map border
	availH := m.height - 1 - 2                        // message line + map border
	if availW < 15 || availH < 9 || lipgloss.Height(panel) > m.height-1 {
		return "The terminal is too small. Please enlarge it to at least 80x24."
	}

	vw, vh := min(g.M.W, availW), min(g.M.H, availH)
	ox := clamp(g.Player.X-vw/2, 0, g.M.W-vw)
	oy := clamp(g.Player.Y-vh/2, 0, g.M.H-vh)
	rows := make([]string, 0, vh)
	for y := oy; y < oy+vh; y++ {
		var sb strings.Builder
		for x := ox; x < ox+vw; x++ {
			sb.WriteString(g.cell(x, y, g.Dead))
		}
		rows = append(rows, sb.String())
	}
	mapBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(g.Theme.WallDim).
		Render(strings.Join(rows, "\n"))

	body := lipgloss.JoinHorizontal(lipgloss.Top, mapBox, " ", panel)

	msgStyle := lipgloss.NewStyle().Foreground(colText).Italic(true)
	if g.Dead {
		msgStyle = lipgloss.NewStyle().Foreground(colRed).Bold(true)
	}
	return body + "\n" + msgStyle.MaxWidth(m.width).Render(g.Msg)
}
