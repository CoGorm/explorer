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

// Init starts the clock for demo mode.
func (m model) Init() tea.Cmd { return demoTick() }

func demoTick() tea.Cmd {
	return tea.Tick(400*time.Millisecond, func(time.Time) tea.Msg { return demoMsg{} })
}

type demoMsg struct{}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(demoMsg); ok {
		if m.demo && !m.g.Over {
			botDay(m.g)
		}
		if m.demo && !m.g.Over {
			return m, demoTick()
		}
		return m, nil
	}
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch k := key.String(); {
	case k == "q" || k == "ctrl+c":
		return m, tea.Quit
	case k == "r":
		if m.g.Over {
			m.g = newGame(m.rng)
		}
	case k == "n":
		m.g.EndDay()
	case len(k) == 1 && k[0] >= '1' && k[0] <= '6':
		i := int(k[0] - '1')
		if !m.g.Harvest(i) {
			m.g.Plant(i)
		}
	}
	return m, nil
}

func (m model) View() string { return render(m.g) }

func main() {
	demo := flag.Bool("demo", false, "watch the bot farm")
	seed := flag.Int64("seed", 0, "season seed (0 = random)")
	evalRun := flag.Bool("eval-run", false, "headless: the bot farms one season with -seed and prints a JSON result (used by eval/)")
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
