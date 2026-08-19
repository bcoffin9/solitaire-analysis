package game

import (
	"math/rand"

	"github.com/coffinw9/solitaire-analysis/pkg/card"
)

// Column represents a tableau column with hidden and visible cards.
type Column struct {
	FaceDown []card.Card // hidden; bottom to top
	FaceUp   []card.Card // visible; bottom to top
}

// GameState holds all mutable state for a Klondike Solitaire game.
type GameState struct {
	Tableau         [7]Column
	Foundation      [4]int8   // top rank per suit; 0 = empty
	Stock           []card.Card // top is last element
	Waste           []card.Card // top is last element; only Waste[len-1] is playable
	DrawMode        int
	PassesRemaining int // how many times waste can still be recycled to stock
}

// Deal creates a new game from a seed. passLimit is the total number of passes
// through the deck allowed (e.g. 3 means recycleWaste can be called twice).
func Deal(seed int64, drawMode int, passLimit int) *GameState {
	deck := card.NewDeck()
	rng := rand.New(rand.NewSource(seed))

	// Fisher-Yates shuffle
	for i := 51; i > 0; i-- {
		j := rng.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}

	g := &GameState{
		DrawMode:        drawMode,
		PassesRemaining: passLimit - 1, // first pass is already in progress
	}

	idx := 0
	for col := 0; col < 7; col++ {
		count := col + 1
		cards := deck[idx : idx+count]
		idx += count
		g.Tableau[col].FaceDown = append([]card.Card(nil), cards[:count-1]...)
		g.Tableau[col].FaceUp = []card.Card{cards[count-1]}
	}

	// Remaining 24 cards go to stock; top of stock is last element.
	g.Stock = append([]card.Card(nil), deck[idx:]...)

	return g
}

// Copy returns a deep copy of the game state with all slice backing arrays
// pre-allocated to their maximum possible capacity. This ensures that
// ApplyMoveInPlace and UndoMove never trigger a reallocation during DFS,
// making the entire search tree traversal allocation-free after the initial copy.
func (g *GameState) Copy() *GameState {
	ng := &GameState{
		Foundation:      g.Foundation,
		DrawMode:        g.DrawMode,
		PassesRemaining: g.PassesRemaining,
	}
	// Stock and waste share a fixed pool of 24 cards (the initial stock).
	// Cap=24 guarantees no reallocation during any sequence of draw/recycle ops.
	ng.Stock = make([]card.Card, len(g.Stock), 24)
	copy(ng.Stock, g.Stock)
	ng.Waste = make([]card.Card, len(g.Waste), 24)
	copy(ng.Waste, g.Waste)
	for i, col := range g.Tableau {
		// FaceDown only ever shrinks during play; initial len is the max.
		fd := make([]card.Card, len(col.FaceDown), 7)
		copy(fd, col.FaceDown)
		// FaceUp can grow up to a 13-card alternating sequence; cap=14 covers it.
		fu := make([]card.Card, len(col.FaceUp), 14)
		copy(fu, col.FaceUp)
		ng.Tableau[i] = Column{FaceDown: fd, FaceUp: fu}
	}
	return ng
}

// IsWon returns true if all foundations have rank 13.
func (g *GameState) IsWon() bool {
	for _, top := range g.Foundation {
		if top != 13 {
			return false
		}
	}
	return true
}

// FlipTopCard flips the top face-down card of column col to face-up.
// Called after removing the last face-up card from a column that still has face-down cards.
func (g *GameState) FlipTopCard(col int) {
	fd := g.Tableau[col].FaceDown
	if len(fd) == 0 {
		return
	}
	top := fd[len(fd)-1]
	g.Tableau[col].FaceDown = fd[:len(fd)-1]
	g.Tableau[col].FaceUp = append(g.Tableau[col].FaceUp, top)
}

// DrawFromStock moves DrawMode cards from Stock to Waste.
// Returns false if stock is empty.
func (g *GameState) DrawFromStock() bool {
	if len(g.Stock) == 0 {
		return false
	}
	n := g.DrawMode
	if n > len(g.Stock) {
		n = len(g.Stock)
	}
	// Stock top is last; move n cards. The last card drawn becomes waste top.
	drawn := g.Stock[len(g.Stock)-n:]
	for i := len(drawn) - 1; i >= 0; i-- {
		g.Waste = append(g.Waste, drawn[i])
	}
	g.Stock = g.Stock[:len(g.Stock)-n]
	return true
}

// RecycleWaste flips waste back to stock if passes remain.
// Returns false if no passes remaining.
func (g *GameState) RecycleWaste() bool {
	if g.PassesRemaining == 0 {
		return false
	}
	g.PassesRemaining--
	// Flip waste pile into stock: waste[0] (bottom of pile) becomes stock top (drawn first).
	// In array terms: stock top = last element, so we append from waste end down to 0.
	for i := len(g.Waste) - 1; i >= 0; i-- {
		g.Stock = append(g.Stock, g.Waste[i])
	}
	g.Waste = g.Waste[:0]
	return true
}

// MoveWasteToFoundation moves the top waste card to its foundation pile.
// Returns false if not possible.
func (g *GameState) MoveWasteToFoundation() bool {
	if len(g.Waste) == 0 {
		return false
	}
	c := g.Waste[len(g.Waste)-1]
	if !c.CanGoToFoundation(g.Foundation) {
		return false
	}
	g.Waste = g.Waste[:len(g.Waste)-1]
	g.Foundation[c.Suit()]++
	return true
}

// MoveWasteToTableau moves the top waste card to a tableau column.
// Returns false if not possible.
func (g *GameState) MoveWasteToTableau(col int) bool {
	if len(g.Waste) == 0 {
		return false
	}
	c := g.Waste[len(g.Waste)-1]
	fu := g.Tableau[col].FaceUp
	if len(fu) == 0 {
		// Only Kings can go to empty columns
		if c.Rank() != 13 {
			return false
		}
	} else {
		if !c.CanStackOn(fu[len(fu)-1]) {
			return false
		}
	}
	g.Waste = g.Waste[:len(g.Waste)-1]
	g.Tableau[col].FaceUp = append(g.Tableau[col].FaceUp, c)
	return true
}

// MoveTableauToFoundation moves the top face-up card from a tableau column to foundation.
// Returns false if not possible.
func (g *GameState) MoveTableauToFoundation(col int) bool {
	fu := g.Tableau[col].FaceUp
	if len(fu) == 0 {
		return false
	}
	c := fu[len(fu)-1]
	if !c.CanGoToFoundation(g.Foundation) {
		return false
	}
	g.Tableau[col].FaceUp = fu[:len(fu)-1]
	g.Foundation[c.Suit()]++
	if len(g.Tableau[col].FaceUp) == 0 {
		g.FlipTopCard(col)
	}
	return true
}

// MoveTableauToTableau moves a stack of n face-up cards from srcCol to dstCol.
// The bottom card of the moved sequence is at index len(FaceUp)-n.
// Returns false if not possible.
func (g *GameState) MoveTableauToTableau(srcCol, dstCol, n int) bool {
	src := &g.Tableau[srcCol]
	dst := &g.Tableau[dstCol]

	if len(src.FaceUp) < n || n <= 0 {
		return false
	}

	bottom := src.FaceUp[len(src.FaceUp)-n]

	if len(dst.FaceUp) == 0 {
		if bottom.Rank() != 13 {
			return false
		}
	} else {
		if !bottom.CanStackOn(dst.FaceUp[len(dst.FaceUp)-1]) {
			return false
		}
	}

	moved := src.FaceUp[len(src.FaceUp)-n:]
	dst.FaceUp = append(dst.FaceUp, moved...)
	src.FaceUp = src.FaceUp[:len(src.FaceUp)-n]

	if len(src.FaceUp) == 0 {
		g.FlipTopCard(srcCol)
	}
	return true
}

// MoveFoundationToTableau moves the top card from a foundation suit to a tableau column.
// Returns false if not possible.
func (g *GameState) MoveFoundationToTableau(suit, col int) bool {
	topRank := int(g.Foundation[suit])
	if topRank == 0 {
		return false
	}
	// The card is rank=topRank, suit=suit
	c := card.Card((topRank-1)*4 + suit)
	fu := g.Tableau[col].FaceUp
	if len(fu) == 0 {
		if c.Rank() != 13 {
			return false
		}
	} else {
		if !c.CanStackOn(fu[len(fu)-1]) {
			return false
		}
	}
	g.Foundation[suit]--
	g.Tableau[col].FaceUp = append(g.Tableau[col].FaceUp, c)
	return true
}
