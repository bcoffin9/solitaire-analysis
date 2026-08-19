package game

// StateKey is a fixed-size canonical identifier for a game state.
// Using a value-type array as a map key avoids string allocation on every DFS node.
// Max encoded size is 76 bytes (52 card bytes + 24 bytes of separators/lengths);
// the remaining 4 bytes stay zero and are harmless for equality comparisons.
type StateKey [80]byte

// StateKey returns a canonical StateKey identifying this game state for use in a visited map.
// Must distinguish states that differ only in how many cards have been drawn from stock.
func (g *GameState) StateKey() StateKey {
	var key StateKey
	pos := 0

	// PassesRemaining
	key[pos] = byte(g.PassesRemaining)
	pos++
	key[pos] = '|'
	pos++

	// Foundation tops (4 bytes, ranks 0-13)
	key[pos] = byte(g.Foundation[0])
	pos++
	key[pos] = byte(g.Foundation[1])
	pos++
	key[pos] = byte(g.Foundation[2])
	pos++
	key[pos] = byte(g.Foundation[3])
	pos++
	key[pos] = '|'
	pos++

	// Tableau columns: face-down bytes, '|', face-up bytes, '|'.
	// Card values are 0-51; '|' = 124 is safe as separator.
	for i := 0; i < 7; i++ {
		col := &g.Tableau[i]
		for _, c := range col.FaceDown {
			key[pos] = byte(c)
			pos++
		}
		key[pos] = '|'
		pos++
		for _, c := range col.FaceUp {
			key[pos] = byte(c)
			pos++
		}
		key[pos] = '|'
		pos++
	}

	// Waste: length byte then top-to-bottom (last element first).
	key[pos] = byte(len(g.Waste))
	pos++
	for i := len(g.Waste) - 1; i >= 0; i-- {
		key[pos] = byte(g.Waste[i])
		pos++
	}
	key[pos] = '|'
	pos++

	// Stock: length byte then top-to-bottom (last element first).
	key[pos] = byte(len(g.Stock))
	pos++
	for i := len(g.Stock) - 1; i >= 0; i-- {
		key[pos] = byte(g.Stock[i])
		pos++
	}

	return key
}
