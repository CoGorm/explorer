// Command eval scores every game under games/ on the same metrics, using each
// game's own bot, and prints one comparison table.
//
//	go run ./eval                  # 200 seeds per game, markdown to stdout
//	go run ./eval -n 500 -out eval/results/latest.md
//
// The contract a game must meet is in eval/README.md: its main package takes
// -eval-run -seed N and prints one JSON line (the evalResult shape).
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// Result mirrors the JSON line every game prints.
type Result struct {
	Game     string  `json:"game"`
	Goal     string  `json:"goal"`
	Seed     int64   `json:"seed"`
	Won      bool    `json:"won"`
	Score    int     `json:"score"`
	Progress float64 `json:"progress"`
	Ticks    int     `json:"ticks"`
	Actions  int     `json:"actions"`
	MaxCols  int     `json:"maxCols"`
	MaxRows  int     `json:"maxRows"`
	Fits     bool    `json:"fits"`
	End      string  `json:"end"`
}

type summary struct {
	name       string
	goal       string
	runs       int
	wins       int
	fitsAll    bool
	maxCols    int
	maxRows    int
	progress   float64
	scoreMed   float64
	scoreP90   float64
	ticksMed   float64
	actionsMed float64
	codeLines  int
	failed     int
}

func main() {
	n := flag.Int("n", 200, "seeds per game (seeds 1..n)")
	only := flag.String("games", "", "comma-separated game names (default: every folder under games/)")
	out := flag.String("out", "", "also write the markdown report to this file")
	raw := flag.String("raw", "", "also write every run as JSON lines to this file")
	flag.Parse()

	games, err := discover("games", *only)
	if err != nil {
		fail(err)
	}
	if len(games) == 0 {
		fail(fmt.Errorf("no games found under games/"))
	}
	tmp, err := os.MkdirTemp("", "eval-bins")
	if err != nil {
		fail(err)
	}
	defer os.RemoveAll(tmp)

	var sums []summary
	var rawRuns []Result
	for _, g := range games {
		bin := filepath.Join(tmp, g)
		if out, err := exec.Command("go", "build", "-o", bin, "./games/"+g).CombinedOutput(); err != nil {
			fail(fmt.Errorf("build %s: %v\n%s", g, err, out))
		}
		runs, failed := runAll(bin, g, *n)
		rawRuns = append(rawRuns, runs...)
		s := summarize(g, runs)
		s.failed = failed
		s.codeLines = codeLines(filepath.Join("games", g))
		s.goal = firstGoal(runs)
		sums = append(sums, s)
		fmt.Fprintf(os.Stderr, "%s: %d runs, %d failed to report\n", g, len(runs), failed)
	}

	report := render(sums, *n)
	fmt.Print(report)
	if *out != "" {
		if err := os.MkdirAll(filepath.Dir(*out), 0o755); err == nil {
			_ = os.WriteFile(*out, []byte(report), 0o644)
		}
	}
	if *raw != "" {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		for _, r := range rawRuns {
			_ = enc.Encode(r)
		}
		_ = os.WriteFile(*raw, buf.Bytes(), 0o644)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "eval:", err)
	os.Exit(1)
}

// discover lists game folders under dir that have a main.go.
func discover(dir, only string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	want := map[string]bool{}
	for _, s := range strings.Split(only, ",") {
		if s = strings.TrimSpace(s); s != "" {
			want[s] = true
		}
	}
	var games []string
	for _, e := range entries {
		if !e.IsDir() || (len(want) > 0 && !want[e.Name()]) {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, e.Name(), "main.go")); err == nil {
			games = append(games, e.Name())
		}
	}
	sort.Strings(games)
	return games, nil
}

// runAll plays seeds 1..n through the game's binary, a few at a time.
func runAll(bin, name string, n int) ([]Result, int) {
	type job struct{ seed int64 }
	jobs := make(chan job)
	var mu sync.Mutex
	var results []Result
	failed := 0
	var wg sync.WaitGroup
	workers := max(1, minInt(8, runtime.NumCPU()))
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				r, err := runOne(bin, j.seed)
				mu.Lock()
				if err != nil {
					failed++
					fmt.Fprintf(os.Stderr, "%s seed %d: %v\n", name, j.seed, err)
				} else {
					r.Game = name
					results = append(results, r)
				}
				mu.Unlock()
			}
		}()
	}
	for s := 1; s <= n; s++ {
		jobs <- job{int64(s)}
	}
	close(jobs)
	wg.Wait()
	sort.Slice(results, func(i, j int) bool { return results[i].Seed < results[j].Seed })
	return results, failed
}

func runOne(bin string, seed int64) (Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "-eval-run", "-seed", fmt.Sprint(seed))
	stdout, err := cmd.Output()
	if err != nil {
		return Result{}, err
	}
	sc := bufio.NewScanner(bytes.NewReader(stdout))
	var last string
	for sc.Scan() {
		if t := strings.TrimSpace(sc.Text()); strings.HasPrefix(t, "{") {
			last = t
		}
	}
	var r Result
	if err := json.Unmarshal([]byte(last), &r); err != nil {
		return Result{}, fmt.Errorf("bad JSON %q: %v", last, err)
	}
	return r, nil
}

func summarize(name string, runs []Result) summary {
	s := summary{name: name, runs: len(runs), fitsAll: true}
	var scores, ticks, actions []float64
	for _, r := range runs {
		if r.Won {
			s.wins++
		}
		s.progress += r.Progress
		scores = append(scores, float64(r.Score))
		ticks = append(ticks, float64(r.Ticks))
		actions = append(actions, float64(r.Actions))
		s.maxCols = max(s.maxCols, r.MaxCols)
		s.maxRows = max(s.maxRows, r.MaxRows)
		s.fitsAll = s.fitsAll && r.Fits
	}
	if len(runs) > 0 {
		s.progress /= float64(len(runs))
	}
	s.scoreMed, s.scoreP90 = quantile(scores, 0.5), quantile(scores, 0.9)
	s.ticksMed = quantile(ticks, 0.5)
	s.actionsMed = quantile(actions, 0.5)
	return s
}

// quantile returns the q-quantile by nearest rank.
func quantile(xs []float64, q float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	c := append([]float64(nil), xs...)
	sort.Float64s(c)
	i := int(math.Ceil(q*float64(len(c)))) - 1
	return c[max(0, min(i, len(c)-1))]
}

// codeLines counts non-test Go lines in a game folder.
func codeLines(dir string) int {
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	total := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err == nil {
			total += strings.Count(string(b), "\n")
		}
	}
	return total
}

// firstGoal returns the goal sentence the game reported with its runs.
func firstGoal(runs []Result) string {
	if len(runs) == 0 {
		return "(no runs)"
	}
	return runs[0].Goal
}

func render(sums []summary, n int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Game eval\n\n%d seeds per game, each played by that game's own bot. Win rate, progress and time are from the same runs.\n\n", n)
	b.WriteString("| Game | Win rate | Progress | Median score | P90 score | Median ticks | Median key presses | Widest screen | Fits 80x24 | Code lines |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|---|---|\n")
	for _, s := range sums {
		fits := "yes"
		if !s.fitsAll {
			fits = "no"
		}
		fmt.Fprintf(&b, "| %s | %.0f%% | %.0f%% | %.0f | %.0f | %.0f | %.0f | %dx%d | %s | %d |\n",
			s.name, pct(s.wins, s.runs), 100*s.progress, s.scoreMed, s.scoreP90, s.ticksMed, s.actionsMed,
			s.maxCols, s.maxRows, fits, s.codeLines)
	}
	b.WriteString("\n## What each game's win means\n\n")
	for _, s := range sums {
		fmt.Fprintf(&b, "- **%s**: %s\n", s.name, s.goal)
	}
	b.WriteString("\nTicks are the game's own clock steps (about 0.5 s each for the dungeon). Progress is the mean fraction of the goal reached, so a loss still counts for part of it.\n")
	return b.String()
}

func pct(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return 100 * float64(a) / float64(b)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
