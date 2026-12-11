// Package evalkit is the shared shape of a game's eval run. Every game under
// games/ answers `-eval-run -seed N` with one JSON line built from Result.
// See eval/README.md for the contract.
package evalkit

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Result is what a game reports for one seeded run of its bot.
type Result struct {
	Game     string  `json:"game"`
	Goal     string  `json:"goal"` // what a win means, in one sentence
	Seed     int64   `json:"seed"`
	Won      bool    `json:"won"`
	Score    int     `json:"score"`
	Progress float64 `json:"progress"` // fraction of the goal reached, 0 to 1
	Ticks    int     `json:"ticks"`    // the game's own time steps used
	Actions  int     `json:"actions"`  // inputs the bot sent
	MaxCols  int     `json:"maxCols"`  // widest rendered screen seen
	MaxRows  int     `json:"maxRows"`  // tallest rendered screen seen
	Fits     bool    `json:"fits"`     // every rendered screen fit the limit
	End      string  `json:"end"`      // how the run ended, for the reader
}

// NewResult starts a Result for a run; Fits starts true and is cleared by Measure.
func NewResult(game, goal string, seed int64) Result {
	return Result{Game: game, Goal: goal, Seed: seed, Fits: true}
}

// Measure records one rendered screen against a cols x rows limit.
func (r *Result) Measure(view string, cols, rows int) {
	w, h := lipgloss.Width(view), lipgloss.Height(view)
	r.MaxCols = max(r.MaxCols, w)
	r.MaxRows = max(r.MaxRows, h)
	if w > cols || h > rows {
		r.Fits = false
	}
}

// Fail marks that a screen did not render at all (for example "terminal too small").
func (r *Result) Fail(view string) {
	if strings.Contains(view, "too small") {
		r.Fits = false
	}
}

// Print writes the result as one JSON line on stdout.
func Print(r Result) {
	_ = json.NewEncoder(os.Stdout).Encode(r)
}
