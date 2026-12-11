package main

// Vault: a deduction game. A hidden code has four dials, each 0 to 9. Each
// guess is scored two ways: a dial that matches exactly counts as "locked",
// and a dial one step off (either way) counts as "warm". You have six
// guesses to open the vault.

import "math/rand"

const (
	dials      = 4
	digits     = 10 // each dial reads 0 to 9
	maxGuesses = 6
)

// Code is one setting of all the dials.
type Code [dials]int

// Guess is one submitted code and what the vault said about it.
type Guess struct {
	Code   Code
	Locked int // dials exactly right
	Warm   int // dials one step away, not exact
}

// Game is one vault. The secret is hidden; only feedback comes back.
type Game struct {
	Secret  Code
	History []Guess
	Cursor  int  // the dial the player is editing
	Draft   Code // the code the player is building
}

// feedback scores a guess against the secret.
func feedback(guess, secret Code) (locked, warm int) {
	for i := range guess {
		d := guess[i] - secret[i]
		switch {
		case d == 0:
			locked++
		case d == 1 || d == -1:
			warm++
		}
	}
	return locked, warm
}

func newGame(rng *rand.Rand) *Game {
	g := &Game{}
	for i := range g.Secret {
		g.Secret[i] = rng.Intn(digits)
	}
	return g
}

// Submit records a guess. Nothing happens once the game is over.
func (g *Game) Submit(c Code) {
	if g.Done() {
		return
	}
	locked, warm := feedback(c, g.Secret)
	g.History = append(g.History, Guess{Code: c, Locked: locked, Warm: warm})
}

// Won reports whether the last guess opened the vault.
func (g *Game) Won() bool {
	return len(g.History) > 0 && g.History[len(g.History)-1].Locked == dials
}

// Done reports whether the vault is open or the guesses are used up.
func (g *Game) Done() bool {
	return g.Won() || len(g.History) >= maxGuesses
}

// BestLocked is the most dials ever exactly right at once.
func (g *Game) BestLocked() int {
	best := 0
	for _, h := range g.History {
		best = max(best, h.Locked)
	}
	return best
}

// Score is 100 for each guess left unused, plus 100 for opening the vault.
func (g *Game) Score() int {
	if !g.Won() {
		return 0
	}
	return 100 * (maxGuesses + 1 - len(g.History))
}
