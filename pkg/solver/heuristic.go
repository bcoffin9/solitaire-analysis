package solver

import (
	"github.com/coffinw9/solitaire-analysis/pkg/game"
)


// SolveHeuristic runs the priority-based heuristic solver using only information
// visible to a normal player (face-up cards, waste top, stock count).
//
// Cycle detection: track (foundation tops + face-down counts) at each stock-empty
// point. If we reach stock-empty with the exact same snapshot as a previous cycle,
// we're looping and return Loss.
func SolveHeuristic(g *game.GameState) Result {
	g = g.Copy()

	// cycleSnapshots records (foundation + face-down counts + passes remaining) at each stock-empty checkpoint.
	type cycleKey [12]int8
	cycleSnapshots := make(map[cycleKey]bool)

	// consecutiveP5 counts how many times Priority 5 fires in a row without a draw or
	// high-priority move. Caps P5 to prevent face-up cycling that exhausts the move budget.
	const maxConsecutiveP5 = 14 // 2× max possible non-cycling moves (7 columns × 2 directions)
	consecutiveP5 := 0

	for {
		if g.IsWon() {
			return Win
		}

		// Priority 1: Mandatory/safe foundation moves (Ace, 2, or safe card) from tableau or waste.
		if applyMandatoryFoundation(g) {
			consecutiveP5 = 0
			continue
		}

		// Priority 2: Best reveal move (move entire face-up stack off a column with the most face-down cards).
		if applyBestReveal(g) {
			consecutiveP5 = 0
			continue
		}

		// Priority 3: Waste top → foundation (if safe).
		if len(g.Waste) > 0 {
			wTop := g.Waste[len(g.Waste)-1]
			if wTop.CanGoToFoundation(g.Foundation) && (wTop.Rank() <= 2 || safeToFoundation(wTop, g.Foundation)) {
				g.MoveWasteToFoundation()
				consecutiveP5 = 0
				continue
			}
		}

		// Priority 4: Waste top → tableau (builds on existing cards or King to empty column).
		if applyWasteToTableau(g) {
			consecutiveP5 = 0
			continue
		}

		// Priority 5: Any tableau→tableau sequence-building move.
		// Capped to prevent infinite cycling of face-up cards.
		if consecutiveP5 < maxConsecutiveP5 {
			if applyAnyTableauMove(g) {
				consecutiveP5++
				continue
			}
		}

		// Priority 6: Draw from stock.
		if len(g.Stock) > 0 {
			g.DrawFromStock()
			consecutiveP5 = 0
			continue
		}

		// Stock is empty. Take a cycle snapshot.
		var snap cycleKey
		snap[0] = g.Foundation[0]; snap[1] = g.Foundation[1]
		snap[2] = g.Foundation[2]; snap[3] = g.Foundation[3]
		for i := 0; i < 7; i++ {
			snap[4+i] = int8(len(g.Tableau[i].FaceDown))
		}
		snap[11] = int8(g.PassesRemaining)
		if cycleSnapshots[snap] {
			return Loss
		}
		cycleSnapshots[snap] = true
		consecutiveP5 = 0

		// Priority 7: Recycle waste → stock if passes remain.
		if g.PassesRemaining > 0 {
			g.RecycleWaste()
			continue
		}

		// No passes remaining and stock is empty.
		return Loss
	}
}


// applyMandatoryFoundation moves any Ace, 2, or safe card from tableau or waste to foundation.
func applyMandatoryFoundation(g *game.GameState) bool {
	for col := 0; col < 7; col++ {
		fu := g.Tableau[col].FaceUp
		if len(fu) == 0 {
			continue
		}
		c := fu[len(fu)-1]
		if c.CanGoToFoundation(g.Foundation) && (c.Rank() <= 2 || safeToFoundation(c, g.Foundation)) {
			g.MoveTableauToFoundation(col)
			return true
		}
	}
	if len(g.Waste) > 0 {
		c := g.Waste[len(g.Waste)-1]
		if c.CanGoToFoundation(g.Foundation) && (c.Rank() <= 2 || safeToFoundation(c, g.Foundation)) {
			g.MoveWasteToFoundation()
			return true
		}
	}
	return false
}

// applyBestReveal moves the entire face-up stack off the tableau column that has
// the most face-down cards beneath it. King-to-empty is only allowed if it reveals.
func applyBestReveal(g *game.GameState) bool {
	bestFD := 0
	bestSrc, bestDst, bestN := -1, -1, -1

	for src := 0; src < 7; src++ {
		srcFU := g.Tableau[src].FaceUp
		if len(srcFU) == 0 {
			continue
		}
		fd := len(g.Tableau[src].FaceDown)
		if fd == 0 {
			continue
		}

		n := len(srcFU)
		bottom := srcFU[0]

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
			if fd > bestFD {
				bestFD = fd
				bestSrc, bestDst, bestN = src, dst, n
			}
		}
	}

	if bestSrc < 0 {
		return false
	}
	g.MoveTableauToTableau(bestSrc, bestDst, bestN)
	return true
}

// applyWasteToTableau places waste top on a tableau column.
// Prefers non-empty columns; Kings go to empty columns from waste.
func applyWasteToTableau(g *game.GameState) bool {
	if len(g.Waste) == 0 {
		return false
	}
	wTop := g.Waste[len(g.Waste)-1]

	for col := 0; col < 7; col++ {
		fu := g.Tableau[col].FaceUp
		if len(fu) == 0 {
			continue
		}
		if wTop.CanStackOn(fu[len(fu)-1]) {
			g.MoveWasteToTableau(col)
			return true
		}
	}

	if wTop.Rank() == 13 {
		for col := 0; col < 7; col++ {
			if len(g.Tableau[col].FaceUp) == 0 && len(g.Tableau[col].FaceDown) == 0 {
				g.MoveWasteToTableau(col)
				return true
			}
		}
	}
	return false
}

// applyAnyTableauMove applies the first valid tableau→tableau move.
// King-to-empty-column only if the source has face-down cards to reveal.
func applyAnyTableauMove(g *game.GameState) bool {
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
					canPlace = bottom.Rank() == 13 && len(g.Tableau[src].FaceDown) > 0
				} else {
					canPlace = bottom.CanStackOn(dstFU[len(dstFU)-1])
				}
				if canPlace {
					g.MoveTableauToTableau(src, dst, n)
					return true
				}
			}
		}
	}
	return false
}
