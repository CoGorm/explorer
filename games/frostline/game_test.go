package main

import (
	"math/rand"
	"strings"
	"testing"
)

func TestSeedCannotBeReplantedUntilHarvested(t *testing.T) {
	g := newGame(rand.New(rand.NewSource(1)))
	if !g.Plant(0) {
		t.Fatal("first plant should work")
	}
	if g.Plant(0) {
		t.Fatal("a growing plot should not take a second seed")
	}
}

func TestFrostKillsGrowingCrops(t *testing.T) {
	g := newGame(rand.New(rand.NewSource(1)))
	g.Weather[1] = Frost
	g.Plant(0)
	g.EndDay()
	if g.Plots[0].Planted {
		t.Fatal("frost should kill a growing crop")
	}
}

func TestBotWinsMostSeasons(t *testing.T) {
	wins := 0
	for seed := int64(1); seed <= 100; seed++ {
		if runEval(seed).Won {
			wins++
		}
	}
	if wins < 70 {
		t.Fatalf("bot won %d of 100 seasons, want at least 70", wins)
	}
}

func TestSameSeedSameRun(t *testing.T) {
	a, b := runEval(5), runEval(5)
	if a.Score != b.Score || a.Ticks != b.Ticks || a.End != b.End {
		t.Fatalf("runs differ: %+v vs %+v", a, b)
	}
}

func TestFitsSmallTerminal(t *testing.T) {
	g := newGame(rand.New(rand.NewSource(2)))
	for !g.Over {
		if n := strings.Count(render(g), "\n"); n > 24 {
			t.Fatalf("screen %d rows, max 24", n)
		}
		botDay(g)
	}
}
