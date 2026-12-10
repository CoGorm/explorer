package main

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestLevelsConnectedWithLoopsAndDeadEnds(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	styles := map[string]bool{}
	prev := ""
	for i := 0; i < 400; i++ {
		lvl := 1 + i%12
		g := newLevel(lvl, rng, prev)
		if g.Layout == prev {
			t.Fatalf("layout repeated: %s", prev)
		}
		prev = g.Layout
		styles[g.Layout] = true

		d := g.M.Distances(g.Player)
		open, reach, edges, deadEnds := 0, 0, 0, 0
		for y := 0; y < g.M.H; y++ {
			for x := 0; x < g.M.W; x++ {
				if g.M.Wall[y][x] {
					continue
				}
				open++
				if d[y][x] >= 0 {
					reach++
				}
				n := 0
				for _, dd := range dirs4 {
					if !g.M.Wall[y+dd.Y][x+dd.X] {
						n++
					}
				}
				if n == 1 {
					deadEnds++
				}
				if !g.M.Wall[y][x+1] {
					edges++
				}
				if !g.M.Wall[y+1][x] {
					edges++
				}
			}
		}
		if open != reach {
			t.Fatalf("level %d %s: %d of %d open cells unreachable", lvl, g.Name, open-reach, open)
		}
		if edges <= open-1 {
			t.Fatalf("level %d %s: no loops", lvl, g.Name)
		}
		if deadEnds == 0 {
			t.Fatalf("level %d %s: no dead ends", lvl, g.Name)
		}
		if g.Treasure == g.Player || g.Ladder == g.Player || g.Ladder == g.Treasure {
			t.Fatalf("level %d: items overlap", lvl)
		}
		for _, e := range g.Enemies {
			if d[e.P.Y][e.P.X] < minSpawnDist || manhattan(e.P, g.Player) < minSpawnDist {
				t.Fatalf("level %d: monster spawned %d steps / %d cells from the player",
					lvl, d[e.P.Y][e.P.X], manhattan(e.P, g.Player))
			}
		}
	}
	if len(styles) != len(layouts) {
		t.Fatalf("only saw layouts %v", styles)
	}
}

func TestFitsSmallTerminal(t *testing.T) {
	rng := rand.New(rand.NewSource(4))
	for lvl := 1; lvl <= 15; lvl++ {
		g := newLevel(lvl, rng, "")
		for _, dead := range []bool{false, true} {
			g.Dead = dead
			out := model{g: g, rng: rng, width: 80, height: 24}.View()
			lines := strings.Split(out, "\n")
			if len(lines) > 24 {
				t.Fatalf("level %d: %d lines tall", lvl, len(lines))
			}
			for _, l := range lines {
				if w := lipgloss.Width(l); w > 80 {
					t.Fatalf("level %d: line %d wide", lvl, w)
				}
			}
		}
	}
}

func TestTouchKills(t *testing.T) {
	g := newLevel(2, rand.New(rand.NewSource(2)), "")
	g.Enemies = []*Enemy{{P: g.Player, T: themes[1]}}
	g.Tick()
	if !g.Dead {
		t.Fatal("a monster on the player's cell did not kill")
	}
}

func TestWalkingIntoMonsterKills(t *testing.T) {
	g := newLevel(1, rand.New(rand.NewSource(5)), "")
	for _, d := range dirs4 {
		n := point{g.Player.X + d.X, g.Player.Y + d.Y}
		if !g.M.Wall[n.Y][n.X] {
			g.Enemies = []*Enemy{{P: n, T: themes[1]}}
			g.Step(d.X, d.Y)
			break
		}
	}
	if !g.Dead {
		t.Fatal("walking into a monster did not kill")
	}
}

func TestLadderNeedsTreasure(t *testing.T) {
	g := newLevel(1, rand.New(rand.NewSource(3)), "")
	g.Enemies = nil
	g.Player = g.Ladder
	if g.Step(0, 0) {
		t.Fatal("ladder should be sealed without treasure")
	}
	g.HasTreasure = true
	if !g.Step(0, 0) {
		t.Fatal("ladder should descend once treasure is held")
	}
}

func TestNoDeathDuringGrace(t *testing.T) {
	for seed := int64(0); seed < 300; seed++ {
		g := newLevel(1+int(seed)%12, rand.New(rand.NewSource(seed)), "")
		start := make([]point, len(g.Enemies))
		for i, e := range g.Enemies {
			start[i] = e.P
		}
		for i := 0; i < graceTicks; i++ {
			g.Tick()
		}
		if g.Dead {
			t.Fatalf("seed %d: died during the grace period", seed)
		}
		for i, e := range g.Enemies {
			if e.P != start[i] {
				t.Fatalf("seed %d: monster moved during the grace period", seed)
			}
		}
	}
}

// TestMain points the best-score file at a temp dir so tests never touch yours.
func TestMain(m *testing.M) {
	dir, _ := os.MkdirTemp("", "dungeon-test")
	os.Setenv("DUNGEON_DELVE_SCORE_FILE", filepath.Join(dir, "highscore"))
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func TestOnePotionPerLevel(t *testing.T) {
	for seed := int64(0); seed < 100; seed++ {
		g := newLevel(1+int(seed)%12, rand.New(rand.NewSource(seed)), "")
		if g.PotionTaken {
			continue // tiny level with no room; allowed but should be rare
		}
		if g.M.Wall[g.Potion.Y][g.Potion.X] || g.Potion == g.Player || g.Potion == g.Treasure || g.Potion == g.Ladder {
			t.Fatalf("seed %d: potion badly placed at %v", seed, g.Potion)
		}
	}
}

func TestPotionTurnsTheTables(t *testing.T) {
	g := newLevel(1, rand.New(rand.NewSource(9)), "")
	g.Player = g.Potion
	g.Step(0, 0)
	if g.Power != potionTicks || !g.PotionTaken || g.Score != 50 {
		t.Fatalf("potion not drunk: power=%d taken=%v score=%d", g.Power, g.PotionTaken, g.Score)
	}
	g.Step(0, 0) // standing on the empty spot again gives nothing more
	if g.Score != 50 {
		t.Fatal("potion was drunk twice")
	}
	e := g.Enemies[0]
	e.P = g.Player
	g.Tick()
	if g.Dead || e.Gone == 0 || g.Kills != 1 || g.Score != 250 {
		t.Fatalf("expected a catch: dead=%v gone=%d kills=%d score=%d", g.Dead, e.Gone, g.Kills, g.Score)
	}
	for i := 0; i < respawnTicks+graceTicks+1; i++ {
		g.Tick()
	}
	if e.Gone != 0 || manhattan(e.P, g.Player) < minSpawnDist {
		t.Fatalf("monster did not respawn far away: gone=%d at %v", e.Gone, e.P)
	}
	if g.Power != 0 {
		t.Fatal("potion should have worn off")
	}
	e.P = g.Player
	g.Tick()
	if !g.Dead {
		t.Fatal("after the potion, a touch should kill again")
	}
}

func TestScoreCarriesAndBestIsSaved(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	g := newLevel(1, rng, "")
	g.Enemies = nil
	m := model{g: g, rng: rng, width: 80, height: 24}
	g.Player = g.Treasure
	m = m.move(0, 0)
	g.Player = g.Ladder
	m = m.move(0, 0)
	if m.g.Level != 2 || m.g.Score < 100+200 {
		t.Fatalf("score not carried to level 2: level %d score %d", m.g.Level, m.g.Score)
	}
	m.g.Dead = true
	m = m.record()
	if !m.newBest || loadBest() != m.g.Score {
		t.Fatalf("best not saved: newBest=%v file=%d score=%d", m.newBest, loadBest(), m.g.Score)
	}
}
