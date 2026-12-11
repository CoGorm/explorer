package main

// A bot that plays the real Bubble Tea model through key presses and clock
// ticks. It sees only what a human sees (lit and remembered cells) unless
// omniscient is set. Run the full report with: PLAYTEST=1 go test -run Playtest -v

import (
	"fmt"
	"math/rand"
	"os"
	"sort"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type botCfg struct {
	movesPerTick int  // key presses between clock ticks (2 = 4 keys/s, 3 = 6 keys/s)
	omniscient   bool // sees the whole map and every monster
}

type levelResult struct {
	level         int
	theme, layout string
	cleared       bool
	cause         string
	ticks, steps  int
	score, kills  int // run score after this level; monsters caught on it
}

func key(k string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)} }

const levelTimeoutTicks = 1200 // 10 minutes of game time

// playGame plays one run from level 1 until death, timeout, or maxLevel cleared.
func playGame(seed int64, cfg botCfg, maxLevel int) []levelResult {
	rng := rand.New(rand.NewSource(seed))
	var m tea.Model = model{g: newLevel(1, rng, ""), rng: rng, width: 80, height: 24}
	var out []levelResult
	cur := m.(model).g
	_ = m.View()
	for {
		for i := 0; i < cfg.movesPerTick; i++ {
			k := botKey(cur, cfg.omniscient)
			if k == "" {
				break
			}
			m, _ = m.Update(key(k))
			if next := m.(model).g; next != cur {
				out = append(out, levelResult{cur.Level, cur.Theme.Name, cur.Layout, true, "", cur.Turn, cur.Steps, next.Score, cur.Kills})
				if next.Level > maxLevel {
					return out
				}
				cur = next
				_ = m.View()
				break
			}
			if cur.Dead {
				break
			}
		}
		if !cur.Dead {
			m, _ = m.Update(tickMsg(time.Time{}))
		}
		if cur.Dead || cur.Turn > levelTimeoutTicks {
			cause := "timeout"
			if cur.Dead {
				cause = cur.Theme.Name
				_ = m.View()
			}
			return append(out, levelResult{cur.Level, cur.Theme.Name, cur.Layout, false, cause, cur.Turn, cur.Steps, cur.Score, cur.Kills})
		}
	}
}

func report(t *testing.T, name string, cfg botCfg, games, maxLevel int) float64 {
	type agg struct{ tries, wins int }
	byLevel, byTheme, byLayout := map[int]*agg{}, map[string]*agg{}, map[string]*agg{}
	causes := map[string]int{}
	fullRuns, totalTicks, wins := 0, 0, 0
	add := func(a map[string]*agg, k string, win bool) {
		if a[k] == nil {
			a[k] = &agg{}
		}
		a[k].tries++
		if win {
			a[k].wins++
		}
	}
	tries := 0
	for s := 0; s < games; s++ {
		rs := playGame(int64(s), cfg, maxLevel)
		for _, r := range rs {
			tries++
			if byLevel[r.level] == nil {
				byLevel[r.level] = &agg{}
			}
			byLevel[r.level].tries++
			add(byTheme, r.theme, r.cleared)
			add(byLayout, r.layout, r.cleared)
			if r.cleared {
				byLevel[r.level].wins++
				wins++
				totalTicks += r.ticks
			} else {
				causes[r.cause]++
			}
		}
		if last := rs[len(rs)-1]; last.cleared {
			fullRuns++
		}
	}
	pct := func(a *agg) string {
		return fmt.Sprintf("%3d/%-3d %3.0f%%", a.wins, a.tries, 100*float64(a.wins)/float64(max(1, a.tries)))
	}
	t.Logf("=== %s: %d runs, levels 1-%d ===", name, games, maxLevel)
	t.Logf("level clear rate overall: %d/%d (%.0f%%); full runs cleared: %d; avg time per cleared level %.0fs",
		wins, tries, 100*float64(wins)/float64(max(1, tries)), fullRuns, float64(totalTicks)/float64(max(1, wins))*tickEvery.Seconds())
	for l := 1; l <= maxLevel; l++ {
		if a := byLevel[l]; a != nil {
			t.Logf("  level %d  %s", l, pct(a))
		}
	}
	for _, k := range sortedKeys(byTheme) {
		t.Logf("  theme  %-9s %s", k, pct(byTheme[k]))
	}
	for _, k := range sortedKeys(byLayout) {
		t.Logf("  layout %-9s %s", k, pct(byLayout[k]))
	}
	t.Logf("  losses by cause: %v", causes)
	return float64(wins) / float64(max(1, tries))
}

func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func TestPlaytestReport(t *testing.T) {
	if os.Getenv("PLAYTEST") == "" {
		t.Skip("set PLAYTEST=1 for the full playtest report")
	}
	report(t, "human-like bot, 4 keys/s", botCfg{movesPerTick: 2}, 200, 9)
	report(t, "human-like bot, 6 keys/s", botCfg{movesPerTick: 3}, 200, 9)
	report(t, "omniscient bot, 6 keys/s", botCfg{movesPerTick: 3, omniscient: true}, 200, 9)
}

// TestBotClearsMostFirstLevels guards against changes that make early levels
// unfair: a bot that sees only what a human sees should clear most of them.
func TestBotClearsMostFirstLevels(t *testing.T) {
	cleared := 0
	const runs = 60
	for s := 0; s < runs; s++ {
		if rs := playGame(int64(1000+s), botCfg{movesPerTick: 2}, 1); rs[0].cleared {
			cleared++
		}
	}
	if cleared < runs*7/10 {
		t.Fatalf("bot cleared only %d/%d first levels", cleared, runs)
	}
	t.Logf("bot cleared %d/%d first levels", cleared, runs)
}

// TestHighScoreReport plays many full runs (no level cap) with the bot that
// sees only what a human sees, and reports the scores it reaches.
func TestHighScoreReport(t *testing.T) {
	if os.Getenv("PLAYTEST") == "" {
		t.Skip("set PLAYTEST=1 for the high score report")
	}
	type run struct {
		seed                int64
		score, level, kills int
	}
	var runs []run
	for s := int64(1); s <= 300; s++ {
		rs := playGame(s, botCfg{movesPerTick: 2}, 50)
		last := rs[len(rs)-1]
		r := run{seed: s, score: last.score, level: last.level}
		for _, l := range rs {
			r.kills += l.kills
		}
		runs = append(runs, r)
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].score > runs[j].score })
	total := 0
	for _, r := range runs {
		total += r.score
	}
	t.Logf("300 runs, human-like bot at 4 keys/s: median score %d, mean %d",
		runs[len(runs)/2].score, total/len(runs))
	for _, r := range runs[:8] {
		t.Logf("  seed %3d  score %6d  reached level %2d  monsters caught %d", r.seed, r.score, r.level, r.kills)
	}
}
