package card

// Card is a single byte encoding rank*4 + suit.
// Suits: Clubs=0, Diamonds=1, Hearts=2, Spades=3
// Ranks: 1=Ace through 13=King
type Card byte

const (
	SuitClubs    = 0
	SuitDiamonds = 1
	SuitHearts   = 2
	SuitSpades   = 3
)

func (c Card) Rank() int {
	return int(c)/4 + 1
}

func (c Card) Suit() int {
	return int(c) % 4
}

func (c Card) IsRed() bool {
	s := c.Suit()
	return s == SuitDiamonds || s == SuitHearts
}

// CanStackOn returns true if c can be placed on top of other in the tableau:
// alternating color, descending rank (c.Rank == other.Rank - 1).
func (c Card) CanStackOn(other Card) bool {
	return c.IsRed() != other.IsRed() && c.Rank() == other.Rank()-1
}

// CanGoToFoundation returns true if c can be placed on its foundation pile.
// tops[suit] holds the current top rank (0 = empty pile).
func (c Card) CanGoToFoundation(tops [4]int8) bool {
	return int(tops[c.Suit()]) == c.Rank()-1
}

// NewDeck returns a standard 52-card deck in order (Ace of Clubs ... King of Spades).
func NewDeck() [52]Card {
	var deck [52]Card
	for i := range deck {
		deck[i] = Card(i)
	}
	return deck
}
