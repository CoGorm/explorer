package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"dungeon/internal/evalkit"
)

// tickEvery is the game clock: monsters act on these ticks.
const tickEvery = 500 * time.Millisecond

type tickMsg time.Time

type model struct {
	g       *Game
	rng     *rand.Rand
	elapsed time.Duration
	width   int
	height  int
	demo    bool // the bot plays; you watch
	best    int  // best score so far (from the score file)
	newBest bool // this run beat it
	saved   bool // this run's score has been recorded
	speed   float64
}

// demoMovesPerTick is how fast the demo bot presses keys (2 per tick = 4 keys/s).
const demoMovesPerTick = 2

// tick schedules the next clock tick. speed > 1 fast-forwards the demo;
// game time (and the on-screen clock) always moves in tickEvery steps.
func (m model) tick() tea.Cmd {
	d := tickEvery
	if m.speed > 0 {
		d = time.Duration(float64(tickEvery) / m.speed)
	}
	return tea.Tick(d, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Init() tea.Cmd { return m.tick() }

// scorePath is where the best score is kept. DUNGEON_DELVE_SCORE_FILE overrides it.
func scorePath() string {
	if p := os.Getenv("DUNGEON_DELVE_SCORE_FILE"); p != "" {
		return p
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "dungeon-delve", "highscore")
}

func loadBest() int {
	b, err := os.ReadFile(scorePath())
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return n
}

func saveBest(n int) {
	p := scorePath()
	if os.MkdirAll(filepath.Dir(p), 0o755) == nil {
		_ = os.WriteFile(p, []byte(strconv.Itoa(n)+"\n"), 0o644)
	}
}

// record saves the run's score once it ends, if it beats the best.
// The demo bot's runs are never saved.
func (m model) record() model {
	if m.saved || m.demo {
		return m
	}
	m.saved = true
	if m.g.Score > m.best {
		m.best, m.newBest = m.g.Score, true
		saveBest(m.best)
	}
	return m
}

func (m model) move(dx, dy int) model {
	if m.g.Step(dx, dy) {
		next := newLevel(m.g.Level+1, m.rng, m.g.Layout)
		next.Score = m.g.Score
		next.Msg = fmt.Sprintf("You climb down into the %s. Something stirs in the dark...", next.Name)
		m.g = next
	}
	return m
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tickMsg:
		if m.demo {
			for i := 0; i < demoMovesPerTick && !m.g.Dead; i++ {
				k := botKey(m.g, false)
				if k == "" {
					break
				}
				level := m.g.Level
				dx, dy, _ := keyDir(k)
				m = m.move(dx, dy)
				if m.g.Level != level {
					break
				}
			}
		}
		if !m.g.Dead {
			m.elapsed += tickEvery
			m.g.Tick()
		}
		if m.g.Dead {
			m = m.record()
		}
		return m, m.tick()
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m.record(), tea.Quit
		case "r":
			if m.g.Dead {
				m.g = newLevel(1, m.rng, "")
				m.g.Msg = "A new dungeon. Good luck."
				m.elapsed = 0
				m.saved, m.newBest = false, false
			}
		case "w", "up", "k":
			m = m.move(0, -1)
		case "s", "down", "j":
			m = m.move(0, 1)
		case "a", "left", "h":
			m = m.move(-1, 0)
		case "d", "right", "l":
			m = m.move(1, 0)
		}
	}
	if m.g.Dead {
		m = m.record()
	}
	return m, nil
}

func keyDir(k string) (int, int, bool) {
	switch k {
	case "w":
		return 0, -1, true
	case "s":
		return 0, 1, true
	case "a":
		return -1, 0, true
	case "d":
		return 1, 0, true
	}
	return 0, 0, false
}

func main() {
	demo := flag.Bool("demo", false, "watch the bot play")
	seed := flag.Int64("seed", 0, "dungeon seed (0 = random)")
	speed := flag.Float64("speed", 1, "demo only: fast-forward factor for the clock")
	evalRun := flag.Bool("eval-run", false, "headless: the bot plays one game with -seed and prints a JSON result (used by eval/)")
	flag.Parse()
	if *evalRun {
		evalkit.Print(runEval(*seed))
		return
	}
	if *seed == 0 {
		*seed = time.Now().UnixNano()
	}
	rng := rand.New(rand.NewSource(*seed))
	g := newLevel(1, rng, "")
	g.Msg = "Find the treasure ($), then the ladder (>). A potion (!) lets you hunt them back."

	m := model{g: g, rng: rng, width: 80, height: 24, demo: *demo, best: loadBest(), speed: 1}
	if *demo {
		m.speed = *speed
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
