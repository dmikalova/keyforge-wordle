package game

import (
	"math/rand/v2"

	"github.com/dmikalova/keyforge-wordle/internal/cards"
)

// IdeaCount is the number of card ideas under the search: as many as fit in
// one row on a phone.
const IdeaCount = 5

// Fits reports whether c can be the day's card: each guess compares to c as
// it compared to the day's card. The name hints do not count.
func Fits(c cards.Card, guesses []Guess) bool {
	for _, g := range guesses {
		h := Compare(g.Card, c)
		if h.HouseMatch != g.HouseMatch || h.TypeMatch != g.TypeMatch ||
			h.RarityMatch != g.RarityMatch || h.ExpansionMatch != g.ExpansionMatch ||
			h.AmberMatch != g.AmberMatch || h.PowerMatch != g.PowerMatch ||
			h.ArmorMatch != g.ArmorMatch {
			return false
		}
	}

	return true
}

// Ideas returns up to n random cards of the pool that the game does not
// have yet. With filter, it returns only the cards that fit the hints of the
// guesses (Fits). A won game has no ideas.
func Ideas(pool *cards.Pool, s *State, filter bool, n int, rng *rand.Rand) []cards.Card {
	if s.Won || n <= 0 {
		return nil
	}

	guessed := map[string]bool{}
	for _, g := range s.Guesses {
		guessed[g.Card.Name] = true
	}

	var out []cards.Card

	seen := 0

	// A reservoir sample: each fitting card has the same chance.
	for i := range pool.Len() {
		c := pool.At(i)
		if guessed[c.Name] || (filter && !Fits(c, s.Guesses)) {
			continue
		}

		seen++

		if len(out) < n {
			out = append(out, c)
		} else if j := rng.IntN(seen); j < n {
			out[j] = c
		}
	}

	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })

	return out
}
