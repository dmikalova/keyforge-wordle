package game

import (
	"math/rand/v2"
	"time"
)

// DateLayout is how a day is written: YYYY-MM-DD.
const DateLayout = "2006-01-02"

// The status of a day the player has played. A game has no limit on its
// guesses, so it is won or still going.
const (
	StatusWon     = "won"
	StatusPlaying = "playing"
)

// MinBars is the smallest number of bars in the guess distribution, so that a
// new player sees the usual guess counts.
const MinBars = 6

// Played is one saved game as the browser reports it: the day, the number of
// guesses and whether a guess found the card.
type Played struct {
	Date    string `json:"date"`
	Guesses int    `json:"guesses"`
	Won     bool   `json:"won"`
}

// Status classifies a saved game. A game with no guesses has no status.
func (p Played) Status() string {
	switch {
	case p.Guesses <= 0:
		return ""
	case p.Won:
		return StatusWon
	default:
		return StatusPlaying
	}
}

// PlayerStats are the player's own results, from the games saved in the
// browser.
type PlayerStats struct {
	// Solved is the number of days that the player solved.
	Solved        int
	CurrentStreak int
	MaxStreak     int
	// Distribution[n-1] is the number of wins in n guesses. It has at least
	// MinBars entries.
	Distribution []int
}

// Stats sums the solved days. A streak is a run of solved days in a row by
// date. The current streak ends today, or yesterday while today is not
// solved.
func Stats(results []Played, today string) PlayerStats {
	out := PlayerStats{Distribution: make([]int, MinBars)}

	won := map[string]bool{}

	for _, r := range results {
		if _, err := time.Parse(DateLayout, r.Date); err != nil || won[r.Date] {
			continue
		}

		if r.Status() != StatusWon || r.Guesses > MaxReplay {
			continue
		}

		won[r.Date] = true

		for len(out.Distribution) < r.Guesses {
			out.Distribution = append(out.Distribution, 0)
		}

		out.Distribution[r.Guesses-1]++
	}

	out.Solved = len(won)

	for date := range won {
		if won[addDays(date, -1)] {
			continue
		}

		length := 1
		for won[addDays(date, length)] {
			length++
		}

		out.MaxStreak = max(out.MaxStreak, length)
	}

	day := today
	if !won[today] {
		day = addDays(today, -1)
	}

	for day != "" && won[day] {
		out.CurrentStreak++
		day = addDays(day, -1)
	}

	return out
}

// addDays moves a YYYY-MM-DD day by n days. It returns "" for a bad day.
func addDays(date string, n int) string {
	d, err := time.Parse(DateLayout, date)
	if err != nil {
		return ""
	}

	return d.AddDate(0, 0, n).Format(DateLayout)
}

// RandomDay returns a day from first to last, both included, that is not
// current and that the player has not played. When every day is played, it
// picks from every day but current. It returns current when the range holds
// no other day.
func RandomDay(first, last, current time.Time, played []Played, rng *rand.Rand) time.Time {
	seen := map[string]bool{}
	for _, p := range played {
		if p.Status() != "" {
			seen[p.Date] = true
		}
	}

	var fresh, others []time.Time

	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		if d.Equal(current) {
			continue
		}

		others = append(others, d)

		if !seen[d.Format(DateLayout)] {
			fresh = append(fresh, d)
		}
	}

	pool := fresh
	if len(pool) == 0 {
		pool = others
	}

	if len(pool) == 0 {
		return current
	}

	return pool[rng.IntN(len(pool))]
}
