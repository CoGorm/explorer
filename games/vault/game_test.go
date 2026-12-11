package main

import (
	"math/rand"
	"strings"
	"testing"
)

func TestFeedback(t *testing.T) {
	l, w := feedback(Code{1, 2, 3, 4}, Code{1, 3, 2, 4})
	if l != 2 || w != 2 {
		t.Fatalf("got locked %d warm %d, want 2 and 2", l, w)
	}
	if l, w := feedback(Code{0, 0, 0, 0}, Code{7, 7, 7, 7}); l != 0 || w != 0 {
		t.Fatalf("far digits should score nothing, got %d %d", l, w)
	}
}

func TestBotOpensMostVaults(t *testing.T) {
	wins := 0
	for seed := int64(1); seed <= 100; seed++ {
		if runEval(seed).Won {
			wins++
		}
	}
	if wins < 70 {
		t.Fatalf("bot opened %d of 100 vaults, want at least 70", wins)
	}
}

func TestSameSeedSameRun(t *testing.T) {
	a, b := runEval(9), runEval(9)
	if a.Score != b.Score || a.Ticks != b.Ticks {
		t.Fatalf("runs differ: %+v vs %+v", a, b)
	}
}

func TestFitsSmallTerminal(t *testing.T) {
	g := newGame(rand.New(rand.NewSource(3)))
	for !g.Done() {
		v := render(g)
		if n := strings.Count(v, "\n"); n > 24 {
			t.Fatalf("screen %d rows, max 24", n)
		}
		g.Submit(botGuess(g))
	}
}
