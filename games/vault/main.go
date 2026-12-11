package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"dungeon/internal/evalkit"
)

type model struct {
	g    *Game
	rng  *rand.Rand
	demo bool
}

// demoMsg is the demo bot's turn to guess.
type demoMsg struct{}

func demoTick() tea.Cmd {
	return tea.Tick(700*time.Millisecond, func(time.Time) tea.Msg { return demoMsg{} })
}

func (m model) Init() tea.Cmd {
	if m.demo {
		return demoTick()
	}
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(demoMsg); ok {
		if m.demo && !m.g.Done() {
			m.g.Submit(botGuess(m.g))
			if !m.g.Done() {
				return m, demoTick()
			}
		}
		return m, nil
	}
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "r":
		if m.g.Done() {
			m.g = newGame(m.rng)
		}
	case "a", "left", "h":
		m.g.Cursor = (m.g.Cursor + dials - 1) % dials
	case "d", "right", "l":
		m.g.Cursor = (m.g.Cursor + 1) % dials
	case "w", "up", "k":
		m.g.Draft[m.g.Cursor] = (m.g.Draft[m.g.Cursor] + 1) % digits
	case "s", "down", "j":
		m.g.Draft[m.g.Cursor] = (m.g.Draft[m.g.Cursor] + digits - 1) % digits
	case "enter":
		m.g.Submit(m.g.Draft)
	}
	return m, nil
}

func (m model) View() string { return render(m.g) }

func main() {
	demo := flag.Bool("demo", false, "watch the bot play")
	seed := flag.Int64("seed", 0, "vault seed (0 = random)")
	evalRun := flag.Bool("eval-run", false, "headless: the bot opens one vault with -seed and prints a JSON result (used by eval/)")
	flag.Parse()
	if *evalRun {
		evalkit.Print(runEval(*seed))
		return
	}
	if *seed == 0 {
		*seed = time.Now().UnixNano()
	}
	rng := rand.New(rand.NewSource(*seed))
	m := model{g: newGame(rng), rng: rng, demo: *demo}
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
