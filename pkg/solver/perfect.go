package solver

import (
	"context"

	"github.com/coffinw9/solitaire-analysis/pkg/card"
	"github.com/coffinw9/solitaire-analysis/pkg/game"
)

const (
	suitClubs    = card.SuitClubs
	suitDiamonds = card.SuitDiamonds
	suitHearts   = card.SuitHearts
	suitSpades   = card.SuitSpades
)

// SolvePerfect uses DFS with a visited map to determine if g is winnable
// with perfect knowledge of all card positions.
func SolvePerfect(ctx context.Context, g *game.GameState) Result {
	// Copy once to get pre-allocated backing arrays; the DFS then applies and
	// undoes moves in-place with zero additional heap allocation.
	g = g.Copy()
	visited := make(map[game.StateKey]struct{})
	return dfsPerfect(ctx, g, visited, 0)
}

func dfsPerfect(ctx context.Context, g *game.GameState, visited map[game.StateKey]struct{}, depth int) Result {
	if g.IsWon() {
		return Win
	}

	// Check context cancellation periodically to avoid channel overhead on every call.
	if depth%256 == 0 && ctx.Err() != nil {
		return Timeout
	}

	key := g.StateKey()
	if _, exists := visited[key]; exists {
		return Loss
	}
	visited[key] = struct{}{}

	moves := prioritizedMoves(g)
	for _, m := range moves {
		u, ok := g.ApplyMoveInPlace(m)
		if !ok {
			continue
		}
		r := dfsPerfect(ctx, g, visited, depth+1)
		g.UndoMove(m, u)
		if r == Win {
			return Win
		}
		if r == Timeout {
			return Timeout
		}
	}

	return Loss
}

// prioritizedMoves returns moves in priority order for the perfect solver.
// If any Phase 1 (auto-play) moves exist, only those are returned.
func prioritizedMoves(g *game.GameState) []game.Move {
	// Phase 1: Mandatory/dominant foundation moves
	var phase1 []game.Move

	// Any Ace to foundation (rank 1)
	// Any 2 to foundation (if its Ace is already placed)
	// Any card satisfying safety rule to foundation

	// Check tableau top cards
	for col := 0; col < 7; col++ {
		fu := g.Tableau[col].FaceUp
		if len(fu) == 0 {
			continue
		}
		c := fu[len(fu)-1]
		if c.CanGoToFoundation(g.Foundation) {
			r := c.Rank()
			if r <= 2 || safeToFoundation(c, g.Foundation) {
				phase1 = append(phase1, game.Move{Kind: game.MoveTableauToFoundation, SrcCol: col})
			}
		}
	}

	// Check waste top
	if len(g.Waste) > 0 {
		c := g.Waste[len(g.Waste)-1]
		if c.CanGoToFoundation(g.Foundation) {
			r := c.Rank()
			if r <= 2 || safeToFoundation(c, g.Foundation) {
				phase1 = append(phase1, game.Move{Kind: game.MoveWasteToFoundation})
			}
		}
	}

	if len(phase1) > 0 {
		return phase1
	}

	// Phase 2+: All other moves in priority order
	var reveals []game.Move    // tableau→tableau revealing face-down cards
	var nonReveals []game.Move // non-revealing tableau→tableau
	var wasteFoundation []game.Move
	var wasteTableau []game.Move
	var drawStock []game.Move
	var recycle []game.Move

	// Unsafe foundation moves from tableau and waste (potentially reachable but not phase1)
	var unsafeFoundation []game.Move
	for col := 0; col < 7; col++ {
		fu := g.Tableau[col].FaceUp
		if len(fu) == 0 {
			continue
		}
		c := fu[len(fu)-1]
		if c.CanGoToFoundation(g.Foundation) {
			unsafeFoundation = append(unsafeFoundation, game.Move{Kind: game.MoveTableauToFoundation, SrcCol: col})
		}
	}
	if len(g.Waste) > 0 {
		c := g.Waste[len(g.Waste)-1]
		if c.CanGoToFoundation(g.Foundation) {
			wasteFoundation = append(wasteFoundation, game.Move{Kind: game.MoveWasteToFoundation})
		}
	}

	// Waste → tableau
	if len(g.Waste) > 0 {
		wTop := g.Waste[len(g.Waste)-1]
		for col := 0; col < 7; col++ {
			fu := g.Tableau[col].FaceUp
			if len(fu) == 0 {
				if wTop.Rank() == 13 {
					wasteTableau = append(wasteTableau, game.Move{Kind: game.MoveWasteToTableau, DstCol: col})
				}
			} else if wTop.CanStackOn(fu[len(fu)-1]) {
				wasteTableau = append(wasteTableau, game.Move{Kind: game.MoveWasteToTableau, DstCol: col})
			}
		}
	}

	// Tableau → tableau: prefer reveals (more face-down = higher priority)
	bestRevealFD := -1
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
				var canPlace bool
				if len(dstFU) == 0 {
					canPlace = bottom.Rank() == 13
				} else {
					canPlace = bottom.CanStackOn(dstFU[len(dstFU)-1])
				}
				if !canPlace {
					continue
				}
				m := game.Move{Kind: game.MoveTableauToTableau, SrcCol: src, DstCol: dst, N: n}
				// Is this move revealing a face-down card?
				willReveal := n == len(srcFU) && len(g.Tableau[src].FaceDown) > 0
				if willReveal {
					fd := len(g.Tableau[src].FaceDown)
					if fd > bestRevealFD {
						bestRevealFD = fd
					}
					reveals = append(reveals, m)
				} else {
					nonReveals = append(nonReveals, m)
				}
			}
		}
	}

	// Sort reveals by face-down count (descending) using a simple approach:
	// put the best reveals first
	if bestRevealFD > 0 && len(reveals) > 1 {
		sorted := make([]game.Move, 0, len(reveals))
		for fd := bestRevealFD; fd >= 1; fd-- {
			for _, m := range reveals {
				if len(g.Tableau[m.SrcCol].FaceDown) == fd {
					sorted = append(sorted, m)
				}
			}
		}
		reveals = sorted
	}

	// Draw and recycle
	if len(g.Stock) > 0 {
		drawStock = append(drawStock, game.Move{Kind: game.MoveDrawStock})
	}
	if len(g.Stock) == 0 && len(g.Waste) > 0 && g.PassesRemaining > 0 {
		recycle = append(recycle, game.Move{Kind: game.MoveRecycleWaste})
	}

	// Assemble in priority order
	result := make([]game.Move, 0, len(reveals)+len(wasteFoundation)+len(wasteTableau)+len(nonReveals)+len(drawStock)+len(recycle)+len(unsafeFoundation))
	result = append(result, reveals...)
	result = append(result, wasteFoundation...)
	result = append(result, wasteTableau...)
	result = append(result, unsafeFoundation...)
	result = append(result, nonReveals...)
	result = append(result, drawStock...)
	result = append(result, recycle...)

	return result
}

// safeToFoundation returns true if card c can safely be moved to the foundation
// without blocking any future moves. A card of rank R is safe when all
// opposite-color cards of rank R-1 are already on the foundation.
func safeToFoundation(c card.Card, foundation [4]int8) bool {
	r := c.Rank()
	if r <= 2 {
		return true
	}
	if c.IsRed() {
		// Need both black suits (clubs, spades) to have rank >= r-1
		return foundation[suitClubs] >= int8(r-1) && foundation[suitSpades] >= int8(r-1)
	}
	// Black card: need both red suits (diamonds, hearts) to have rank >= r-1
	return foundation[suitDiamonds] >= int8(r-1) && foundation[suitHearts] >= int8(r-1)
}
