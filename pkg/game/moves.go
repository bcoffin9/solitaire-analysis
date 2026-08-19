package game

import "github.com/coffinw9/solitaire-analysis/pkg/card"

// MoveKind identifies the type of move.
type MoveKind int

const (
	MoveDrawStock          MoveKind = iota // draw from stock
	MoveRecycleWaste                       // flip waste back to stock
	MoveWasteToFoundation                  // waste top → foundation
	MoveWasteToTableau                     // waste top → tableau col
	MoveTableauToFoundation                // tableau col top → foundation
	MoveTableauToTableau                   // n cards from srcCol → dstCol
	MoveFoundationToTableau                // foundation suit top → tableau col
)

// Move represents a single game action.
type Move struct {
	Kind   MoveKind
	SrcCol int // tableau source column (for tableau moves)
	DstCol int // tableau dest column
	N      int // number of cards to move (tableau→tableau)
	Suit   int // foundation suit (for foundation→tableau)
}

// LegalMoves returns all legal moves from the current game state.
func LegalMoves(g *GameState) []Move {
	var moves []Move

	// Draw from stock
	if len(g.Stock) > 0 {
		moves = append(moves, Move{Kind: MoveDrawStock})
	}

	// Recycle waste to stock
	if len(g.Stock) == 0 && len(g.Waste) > 0 && g.PassesRemaining > 0 {
		moves = append(moves, Move{Kind: MoveRecycleWaste})
	}

	// Waste top → foundation or tableau
	if len(g.Waste) > 0 {
		wTop := g.Waste[len(g.Waste)-1]
		if wTop.CanGoToFoundation(g.Foundation) {
			moves = append(moves, Move{Kind: MoveWasteToFoundation})
		}
		for col := 0; col < 7; col++ {
			fu := g.Tableau[col].FaceUp
			if len(fu) == 0 {
				if wTop.Rank() == 13 {
					moves = append(moves, Move{Kind: MoveWasteToTableau, DstCol: col})
				}
			} else if wTop.CanStackOn(fu[len(fu)-1]) {
				moves = append(moves, Move{Kind: MoveWasteToTableau, DstCol: col})
			}
		}
	}

	// Tableau → foundation
	for col := 0; col < 7; col++ {
		fu := g.Tableau[col].FaceUp
		if len(fu) > 0 && fu[len(fu)-1].CanGoToFoundation(g.Foundation) {
			moves = append(moves, Move{Kind: MoveTableauToFoundation, SrcCol: col})
		}
	}

	// Tableau → tableau (move sequences)
	for src := 0; src < 7; src++ {
		srcFU := g.Tableau[src].FaceUp
		if len(srcFU) == 0 {
			continue
		}
		for n := 1; n <= len(srcFU); n++ {
			bottom := srcFU[len(srcFU)-n]
			for dst := 0; dst < 7; dst++ {
				if src == dst {
					continue
				}
				dstFU := g.Tableau[dst].FaceUp
				if len(dstFU) == 0 {
					if bottom.Rank() == 13 {
						// Only add if there are face-down cards to reveal
						// (moving King to empty column with no face-down is pointless
						// unless waste or it reveals a card; handled by solver heuristics)
						moves = append(moves, Move{Kind: MoveTableauToTableau, SrcCol: src, DstCol: dst, N: n})
					}
				} else if bottom.CanStackOn(dstFU[len(dstFU)-1]) {
					moves = append(moves, Move{Kind: MoveTableauToTableau, SrcCol: src, DstCol: dst, N: n})
				}
			}
		}
	}

	// Foundation → tableau (for enabling blocked moves; rarely needed but valid)
	for suit := 0; suit < 4; suit++ {
		topRank := int(g.Foundation[suit])
		if topRank == 0 {
			continue
		}
		c := card.Card((topRank-1)*4 + suit)
		for col := 0; col < 7; col++ {
			fu := g.Tableau[col].FaceUp
			if len(fu) == 0 {
				if c.Rank() == 13 {
					moves = append(moves, Move{Kind: MoveFoundationToTableau, Suit: suit, DstCol: col})
				}
			} else if c.CanStackOn(fu[len(fu)-1]) {
				moves = append(moves, Move{Kind: MoveFoundationToTableau, Suit: suit, DstCol: col})
			}
		}
	}

	return moves
}

// MoveUndo holds the information needed to reverse a move applied in-place by
// ApplyMoveInPlace. It is a value type (no heap allocation) so it lives on the
// stack during DFS recursion.
type MoveUndo struct {
	N       int           // cards drawn (DrawStock), waste count (RecycleWaste), cards moved (Tab→Tab)
	Flipped bool          // was a face-down card flipped to face-up?
	Cards   [13]card.Card // moved cards saved for Tab→Tab src restoration
	Card    card.Card     // card moved (WasteToFoundation/Tableau, TableauToFoundation)
}

// ApplyMoveInPlace applies m directly to g (no copy) and returns undo information.
// All slice operations rely on pre-allocated backing arrays (see Copy) so that no
// heap allocation occurs. Returns (zero, false) if the move is invalid.
func (g *GameState) ApplyMoveInPlace(m Move) (MoveUndo, bool) {
	var u MoveUndo
	switch m.Kind {
	case MoveDrawStock:
		if len(g.Stock) == 0 {
			return u, false
		}
		n := g.DrawMode
		if n > len(g.Stock) {
			n = len(g.Stock)
		}
		drawn := g.Stock[len(g.Stock)-n:]
		for i := len(drawn) - 1; i >= 0; i-- {
			g.Waste = append(g.Waste, drawn[i])
		}
		g.Stock = g.Stock[:len(g.Stock)-n]
		u.N = n
		return u, true

	case MoveRecycleWaste:
		if g.PassesRemaining == 0 {
			return u, false
		}
		n := len(g.Waste)
		u.N = n
		g.PassesRemaining--
		for i := n - 1; i >= 0; i-- {
			g.Stock = append(g.Stock, g.Waste[i])
		}
		g.Waste = g.Waste[:0]
		return u, true

	case MoveWasteToFoundation:
		if len(g.Waste) == 0 {
			return u, false
		}
		c := g.Waste[len(g.Waste)-1]
		if !c.CanGoToFoundation(g.Foundation) {
			return u, false
		}
		u.Card = c
		g.Waste = g.Waste[:len(g.Waste)-1]
		g.Foundation[c.Suit()]++
		return u, true

	case MoveWasteToTableau:
		if len(g.Waste) == 0 {
			return u, false
		}
		c := g.Waste[len(g.Waste)-1]
		fu := g.Tableau[m.DstCol].FaceUp
		if len(fu) == 0 {
			if c.Rank() != 13 {
				return u, false
			}
		} else if !c.CanStackOn(fu[len(fu)-1]) {
			return u, false
		}
		u.Card = c
		g.Waste = g.Waste[:len(g.Waste)-1]
		g.Tableau[m.DstCol].FaceUp = append(g.Tableau[m.DstCol].FaceUp, c)
		return u, true

	case MoveTableauToFoundation:
		fu := g.Tableau[m.SrcCol].FaceUp
		if len(fu) == 0 {
			return u, false
		}
		c := fu[len(fu)-1]
		if !c.CanGoToFoundation(g.Foundation) {
			return u, false
		}
		u.Card = c
		g.Tableau[m.SrcCol].FaceUp = fu[:len(fu)-1]
		g.Foundation[c.Suit()]++
		if len(g.Tableau[m.SrcCol].FaceUp) == 0 && len(g.Tableau[m.SrcCol].FaceDown) > 0 {
			u.Flipped = true
			g.FlipTopCard(m.SrcCol)
		}
		return u, true

	case MoveTableauToTableau:
		src := &g.Tableau[m.SrcCol]
		dst := &g.Tableau[m.DstCol]
		n := m.N
		if len(src.FaceUp) < n || n <= 0 {
			return u, false
		}
		bottom := src.FaceUp[len(src.FaceUp)-n]
		if len(dst.FaceUp) == 0 {
			if bottom.Rank() != 13 {
				return u, false
			}
		} else if !bottom.CanStackOn(dst.FaceUp[len(dst.FaceUp)-1]) {
			return u, false
		}
		// Save the n cards before moving — a subsequent flip can overwrite
		// position 0 of src.FaceUp's backing array, so we can't rely on it.
		u.N = n
		for i := 0; i < n; i++ {
			u.Cards[i] = src.FaceUp[len(src.FaceUp)-n+i]
		}
		dst.FaceUp = append(dst.FaceUp, src.FaceUp[len(src.FaceUp)-n:]...)
		src.FaceUp = src.FaceUp[:len(src.FaceUp)-n]
		if len(src.FaceUp) == 0 && len(src.FaceDown) > 0 {
			u.Flipped = true
			g.FlipTopCard(m.SrcCol)
		}
		return u, true

	case MoveFoundationToTableau:
		topRank := int(g.Foundation[m.Suit])
		if topRank == 0 {
			return u, false
		}
		c := card.Card((topRank-1)*4 + m.Suit)
		fu := g.Tableau[m.DstCol].FaceUp
		if len(fu) == 0 {
			if c.Rank() != 13 {
				return u, false
			}
		} else if !c.CanStackOn(fu[len(fu)-1]) {
			return u, false
		}
		g.Foundation[m.Suit]--
		g.Tableau[m.DstCol].FaceUp = append(g.Tableau[m.DstCol].FaceUp, c)
		return u, true
	}
	return u, false
}

// UndoMove reverses a move previously applied with ApplyMoveInPlace, restoring g
// to the exact state it was in before the apply call.
func (g *GameState) UndoMove(m Move, u MoveUndo) {
	switch m.Kind {
	case MoveDrawStock:
		// Restore stock: extend back (drawn cards still reside in backing array).
		g.Stock = g.Stock[:len(g.Stock)+u.N]
		// Remove drawn cards from waste.
		g.Waste = g.Waste[:len(g.Waste)-u.N]

	case MoveRecycleWaste:
		// Restore waste from its backing array (only the length was zeroed, data intact).
		g.Waste = g.Waste[:u.N]
		// Stock was empty before the recycle; clear it.
		g.Stock = g.Stock[:0]
		g.PassesRemaining++

	case MoveWasteToFoundation:
		g.Foundation[u.Card.Suit()]--
		// Restore card to waste; it still sits in the backing array.
		wl := len(g.Waste)
		g.Waste = g.Waste[:wl+1]
		g.Waste[wl] = u.Card

	case MoveWasteToTableau:
		// Remove card from tableau.
		g.Tableau[m.DstCol].FaceUp = g.Tableau[m.DstCol].FaceUp[:len(g.Tableau[m.DstCol].FaceUp)-1]
		// Restore card to waste.
		wl := len(g.Waste)
		g.Waste = g.Waste[:wl+1]
		g.Waste[wl] = u.Card

	case MoveTableauToFoundation:
		g.Foundation[u.Card.Suit()]--
		if u.Flipped {
			// Un-flip: move the revealed card back from FaceUp to FaceDown.
			// The card's slot in FaceDown's backing array is still valid (FlipTopCard
			// only truncated the slice; it did not overwrite the element).
			g.Tableau[m.SrcCol].FaceUp = g.Tableau[m.SrcCol].FaceUp[:len(g.Tableau[m.SrcCol].FaceUp)-1]
			fd := g.Tableau[m.SrcCol].FaceDown
			g.Tableau[m.SrcCol].FaceDown = fd[:len(fd)+1]
		}
		// Restore the foundation card to FaceUp (explicit write handles any flip overwrite).
		fl := len(g.Tableau[m.SrcCol].FaceUp)
		g.Tableau[m.SrcCol].FaceUp = g.Tableau[m.SrcCol].FaceUp[:fl+1]
		g.Tableau[m.SrcCol].FaceUp[fl] = u.Card

	case MoveTableauToTableau:
		n := u.N
		// Remove the n cards that were moved to dst.
		g.Tableau[m.DstCol].FaceUp = g.Tableau[m.DstCol].FaceUp[:len(g.Tableau[m.DstCol].FaceUp)-n]
		// Un-flip if a face-down card was revealed.
		if u.Flipped {
			g.Tableau[m.SrcCol].FaceUp = g.Tableau[m.SrcCol].FaceUp[:len(g.Tableau[m.SrcCol].FaceUp)-1]
			fd := g.Tableau[m.SrcCol].FaceDown
			g.Tableau[m.SrcCol].FaceDown = fd[:len(fd)+1]
		}
		// Restore the n cards to src, writing from u.Cards to handle any
		// backing-array corruption caused by a flip overwriting position 0.
		base := len(g.Tableau[m.SrcCol].FaceUp)
		g.Tableau[m.SrcCol].FaceUp = g.Tableau[m.SrcCol].FaceUp[:base+n]
		for i := 0; i < n; i++ {
			g.Tableau[m.SrcCol].FaceUp[base+i] = u.Cards[i]
		}

	case MoveFoundationToTableau:
		// Remove card from tableau and restore foundation rank.
		g.Tableau[m.DstCol].FaceUp = g.Tableau[m.DstCol].FaceUp[:len(g.Tableau[m.DstCol].FaceUp)-1]
		g.Foundation[m.Suit]++
	}
}

// ApplyMove applies a move to a copy of g and returns the new state.
// Returns nil if the move is invalid.
func ApplyMove(g *GameState, m Move) *GameState {
	ng := g.Copy()
	var ok bool
	switch m.Kind {
	case MoveDrawStock:
		ok = ng.DrawFromStock()
	case MoveRecycleWaste:
		ok = ng.RecycleWaste()
	case MoveWasteToFoundation:
		ok = ng.MoveWasteToFoundation()
	case MoveWasteToTableau:
		ok = ng.MoveWasteToTableau(m.DstCol)
	case MoveTableauToFoundation:
		ok = ng.MoveTableauToFoundation(m.SrcCol)
	case MoveTableauToTableau:
		ok = ng.MoveTableauToTableau(m.SrcCol, m.DstCol, m.N)
	case MoveFoundationToTableau:
		ok = ng.MoveFoundationToTableau(m.Suit, m.DstCol)
	}
	if !ok {
		return nil
	}
	return ng
}
