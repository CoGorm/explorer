package main

import (
	"math/rand"
	"strings"
	"testing"
)

func TestBotCrossesMostRivers(t *testing.T) {
	wins := 0
	for seed := int64(1); seed <= 200; seed++ {
		if runEval(seed).Won {
			wins++
		}
	}
	if wins < 150 {
		t.Fatalf("bot won %d of 200 rivers, want at least 150", wins)
	}
}

func TestSameSeedSameRun(t *testing.T) {
	a, b := runEval(42), runEval(42)
	if a.Score != b.Score || a.Ticks != b.Ticks || a.End != b.End {
		t.Fatalf("runs differ: %+v vs %+v", a, b)
	}
}

func TestWaterDrowns(t *testing.T) {
	g := newGame(rand.New(rand.NewSource(1)))
	logX, waterX := -1, -1
	for x := 0; x < width; x++ {
		if g.safe(1, x, 0) && logX < 0 {
			logX = x
		}
		if !g.safe(1, x, 0) && waterX < 0 {
			waterX = x
		}
	}
	if logX < 0 || waterX < 0 {
		t.Skip("lane 1 needs both a log and open water on this seed")
	}
	g.Row, g.X = 1, logX
	g.Advance()
	if g.Dead {
		t.Fatal("a player on a log should not drown at tick 1")
	}
	g = newGame(rand.New(rand.NewSource(1)))
	g.Row, g.X = 1, waterX
	g.Move(Wait)
	if !g.Dead {
		t.Fatal("standing in open water should drown")
	}
}

func TestFitsSmallTerminal(t *testing.T) {
	for seed := int64(1); seed <= 50; seed++ {
		g := newGame(rand.New(rand.NewSource(seed)))
		for !g.Done() {
			v := render(g)
			for _, line := range strings.Split(strings.TrimRight(v, "\n"), "\n") {
				if n := len([]rune(line)); n > 80 {
					t.Fatalf("seed %d: line %d wide, max 80", seed, n)
				}
			}
			if h := strings.Count(v, "\n"); h > 24 {
				t.Fatalf("seed %d: screen %d rows, max 24", seed, h)
			}
			g.Move(botAction(g))
			g.Advance()
		}
	}
}
