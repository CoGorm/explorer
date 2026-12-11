package main

// The bot keeps every code that agrees with all feedback so far, then guesses
// the candidate that splits those codes into the smallest biggest group. It
// samples candidates to keep each turn fast.

const sampleSize = 256

// allCodes lists every code in order.
func allCodes() []Code {
	var out []Code
	for a := 0; a < digits; a++ {
		for b := 0; b < digits; b++ {
			for c := 0; c < digits; c++ {
				for d := 0; d < digits; d++ {
					out = append(out, Code{a, b, c, d})
				}
			}
		}
	}
	return out
}

var everyCode = allCodes()

// consistent returns the codes that would have given every past guess its feedback.
func consistent(history []Guess) []Code {
	var out []Code
	for _, c := range everyCode {
		ok := true
		for _, h := range history {
			l, w := feedback(h.Code, c)
			if l != h.Locked || w != h.Warm {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, c)
		}
	}
	return out
}

// botGuess returns the next code to submit.
func botGuess(g *Game) Code {
	cands := consistent(g.History)
	if len(cands) == 0 {
		return g.Draft
	}
	if len(cands) == 1 {
		return cands[0]
	}
	step := max(1, len(cands)/sampleSize)
	best, bestWorst := cands[0], len(cands)+1
	for i := 0; i < len(cands); i += step {
		guess := cands[i]
		buckets := map[[2]int]int{}
		worst := 0
		for _, c := range cands {
			l, w := feedback(guess, c)
			k := [2]int{l, w}
			buckets[k]++
			worst = max(worst, buckets[k])
		}
		if worst < bestWorst {
			best, bestWorst = guess, worst
		}
	}
	return best
}
