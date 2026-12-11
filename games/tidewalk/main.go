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

// beat is the game clock: one input and one river step per beat.
const beat = 500 * time.Millisecond

type tickMsg time.Time

type model struct {
	g    *Game
	rng  *rand.Rand
	demo bool   // the bot plays; you watch
	next Action // the input for the coming beat
}

func tick() tea.Cmd {
	return tea.Tick(beat, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Init() tea.Cmd { return tick() }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		if m.demo {
			m.next = botAction(m.g)
		}
		m.g.Move(m.next)
		m.g.Advance()
		m.next = Wait
		return m, tick()
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "r":
			if m.g.Done() {
				m.g = newGame(m.rng)
			}
		case " ":
			m.next = Wait
		case "w", "up", "k":
			m.next = Up
		case "s", "down", "j":
			m.next = Down
		case "a", "left", "h":
			m.next = Left
		case "d", "right", "l":
			m.next = Right
		}
	}
	return m, nil
}

func (m model) View() string { return render(m.g) }

func main() {
	demo := flag.Bool("demo", false, "watch the bot play")
	seed := flag.Int64("seed", 0, "river seed (0 = random)")
	evalRun := flag.Bool("eval-run", false, "headless: the bot plays one river with -seed and prints a JSON result (used by eval/)")
	flag.Parse()
	if *evalRun {
		evalkit.Print(runEval(*seed))
		return
	}
	if *seed == 0 {
		*seed = time.Now().UnixNano()
	}
	rng := rand.New(rand.NewSource(*seed))
	m := model{g: newGame(rng), rng: rng, demo: *demo, next: Wait}
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
