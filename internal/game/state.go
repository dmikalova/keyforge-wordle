package game

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/dmikalova/keyforge-wordle/internal/cards"
)

// MaxReplay bounds the guesses of one game. A player may guess as often as
// they want, but no real game comes near this.
const MaxReplay = 200

// State is one player's game of one day.
type State struct {
	Guesses []Guess
	// Won is true when a guess named the day's card. Only a win ends the
	// game.
	Won bool
}

// The errors of a guess the game refuses.
var (
	ErrUnknownCard = errors.New("that card is not in the pool")
	ErrRepeat      = errors.New("you already guessed this card")
	ErrOver        = errors.New("the game is over")
)

// Replay rebuilds a game from the names of its guesses, oldest first. A name
// that is not in the pool, a repeated name and any name after the winning
// guess are skipped.
func Replay(pool *cards.Pool, target cards.Card, names []string) State {
	var st State

	seen := map[string]bool{}

	for _, name := range names {
		if st.Won || len(st.Guesses) >= MaxReplay {
			break
		}

		c, ok := pool.ByName(name)
		if !ok || seen[name] {
			continue
		}

		seen[name] = true
		st.Guesses = append(st.Guesses, Compare(c, target))
		st.Won = name == target.Name
	}

	return st
}

// Apply adds a guess. It refuses a card that is not in the pool, a card the
// game already has, and any guess after the win.
func (s *State) Apply(pool *cards.Pool, target cards.Card, name string) error {
	if s.Won || len(s.Guesses) >= MaxReplay {
		return ErrOver
	}

	c, ok := pool.ByName(name)
	if !ok {
		return ErrUnknownCard
	}

	for _, g := range s.Guesses {
		if g.Card.Name == name {
			return ErrRepeat
		}
	}

	s.Guesses = append(s.Guesses, Compare(c, target))
	s.Won = name == target.Name

	return nil
}

// Finished reports whether the game is over. Only a win ends it.
func (s *State) Finished() bool { return s.Won }

// Rows is the number of rows on the page: one for each guess, and one empty
// row for the next guess while the game goes on.
func (s *State) Rows() int {
	if s.Won {
		return len(s.Guesses)
	}

	return len(s.Guesses) + 1
}

// Saved is a game as the browser keeps it, under "keyfordle_<date>". The
// field names are upstream's GameState, so games saved by the React page
// still load. TargetCard is set only after a win. An old save can have the
// fields continued and revealed: they have no use now.
type Saved struct {
	Date         string      `json:"date"`
	TargetCard   *cards.Card `json:"targetCard"`
	Guesses      []Guess     `json:"guesses"`
	GameWon      bool        `json:"gameWon"`
	GameFinished bool        `json:"gameFinished"`
	PlayerRank   int         `json:"playerRank,omitempty"`
}

// Save returns the game as the browser keeps it.
func (s *State) Save(date string, target cards.Card, rank int) Saved {
	out := Saved{
		Date:         date,
		Guesses:      s.Guesses,
		GameWon:      s.Won,
		GameFinished: s.Won,
		PlayerRank:   rank,
	}

	if out.Guesses == nil {
		out.Guesses = []Guess{}
	}

	if s.Won {
		out.TargetCard = &target
	}

	return out
}

// shareSquare is the share text's square for one comparison: green for a
// match, yellow for close, black for a miss.
func shareSquare(match string) string {
	switch match {
	case Exact:
		return "🟩"
	case Higher, Lower, MoreRare, LessRare, Earlier, Later:
		return "🟨"
	default:
		return "⬛"
	}
}

// ShareText is the text that Share Result copies, as upstream wrote it.
func (s *State) ShareText(date time.Time, rank int) string {
	n := len(s.Guesses)

	var b strings.Builder

	b.WriteString("KeyFordle " + date.Format("January 2, 2006") + " Solved 🎉\n")

	if n == 1 {
		b.WriteString("1 guess\n")
	} else {
		b.WriteString(strconv.Itoa(n) + " guesses\n")
	}

	if rank > 0 {
		b.WriteString("I was the " + Rank(rank) + " to finish!\n")
	}

	b.WriteString("\n" + s.ShareGrid() + "\n")
	b.WriteString("\nPlay at: https://keyfordle.keyforge.cards")

	return b.String()
}

// ShareGrid is the squares of ShareText: one line of squares per guess, with
// no newline at the end. The page shows it once the game ends.
func (s *State) ShareGrid() string {
	var b strings.Builder

	// House, type, rarity, set, æmber, power, armor: the order of the page.
	for i, g := range s.Guesses {
		if i > 0 {
			b.WriteString("\n")
		}

		for _, m := range []string{
			g.HouseMatch, g.TypeMatch, g.RarityMatch, g.ExpansionMatch,
			g.AmberMatch, g.PowerMatch, g.ArmorMatch,
		} {
			b.WriteString(shareSquare(m))
		}
	}

	return b.String()
}

// Rank writes a finishing position: 1st, 2nd, 3rd, 4th, 11th, 21st.
func Rank(n int) string {
	s := strconv.Itoa(n)

	if t := n % 100; t >= 11 && t <= 13 {
		return s + "th"
	}

	switch n % 10 {
	case 1:
		return s + "st"
	case 2:
		return s + "nd"
	case 3:
		return s + "rd"
	default:
		return s + "th"
	}
}
