package game

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/dmikalova/keyforge-wordle/internal/cards"
)

// ideaPool has two houses of three cards: the hints split them.
func ideaPool(t *testing.T) *cards.Pool {
	t.Helper()

	var entries []cards.Entry

	for _, e := range []struct{ name, house string }{
		{"A1", "Brobnar"}, {"A2", "Brobnar"}, {"A3", "Brobnar"},
		{"B1", "Dis"}, {"B2", "Dis"}, {"B3", "Dis"},
	} {
		entries = append(entries, cards.Entry{Card: card(func(c *cards.Card) {
			c.Name, c.House = e.name, e.house
		})})
	}

	p, err := cards.New(entries)
	if err != nil {
		t.Fatal(err)
	}

	return p
}

func names(cs []cards.Card) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.Name
	}

	slices.Sort(out)

	return out
}

func TestFitsIgnoresTheName(t *testing.T) {
	p := ideaPool(t)
	target, _ := p.ByName("B2")
	st := Replay(p, target, []string{"A1"})

	b1, _ := p.ByName("B1")
	a2, _ := p.ByName("A2")

	if !Fits(b1, st.Guesses) || !Fits(target, st.Guesses) {
		t.Error("a Dis card does not fit a miss on house")
	}

	if Fits(a2, st.Guesses) {
		t.Error("a Brobnar card fits a miss on house")
	}
}

func TestIdeas(t *testing.T) {
	p := ideaPool(t)
	target, _ := p.ByName("B2")
	st := Replay(p, target, []string{"A1"})
	rng := rand.New(rand.NewPCG(1, 2))

	if got := names(Ideas(p, &st, true, 5, rng)); !slices.Equal(got, []string{"B1", "B2", "B3"}) {
		t.Errorf("filtered ideas = %v", got)
	}

	all := Ideas(p, &st, false, 5, rng)
	if got := names(all); len(got) != 5 || slices.Contains(got, "A1") {
		t.Errorf("ideas = %v, want 5 cards without the guess", got)
	}

	if got := Ideas(p, &st, false, 2, rng); len(got) != 2 {
		t.Errorf("2 ideas = %v", names(got))
	}

	won := Replay(p, target, []string{"A1", "B2"})
	if got := Ideas(p, &won, false, 5, rng); got != nil {
		t.Errorf("a won game has ideas: %v", names(got))
	}
}
