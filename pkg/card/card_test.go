package card

import "testing"

func TestRankAndSuit(t *testing.T) {
	// Ace of Clubs = 0: rank=1, suit=0
	c := Card(0)
	if c.Rank() != 1 {
		t.Errorf("expected rank 1, got %d", c.Rank())
	}
	if c.Suit() != SuitClubs {
		t.Errorf("expected clubs, got %d", c.Suit())
	}

	// King of Spades = 51: rank=13, suit=3
	c = Card(51)
	if c.Rank() != 13 {
		t.Errorf("expected rank 13, got %d", c.Rank())
	}
	if c.Suit() != SuitSpades {
		t.Errorf("expected spades, got %d", c.Suit())
	}

	// 2 of Hearts = 1*4+2 = 6: rank=2, suit=2
	c = Card(6)
	if c.Rank() != 2 {
		t.Errorf("expected rank 2, got %d", c.Rank())
	}
	if c.Suit() != SuitHearts {
		t.Errorf("expected hearts, got %d", c.Suit())
	}
}

func TestIsRed(t *testing.T) {
	aceClubs := Card(0)    // clubs = black
	aceDiamonds := Card(1) // diamonds = red
	aceHearts := Card(2)   // hearts = red
	aceSpades := Card(3)   // spades = black

	if aceClubs.IsRed() {
		t.Error("clubs should be black")
	}
	if !aceDiamonds.IsRed() {
		t.Error("diamonds should be red")
	}
	if !aceHearts.IsRed() {
		t.Error("hearts should be red")
	}
	if aceSpades.IsRed() {
		t.Error("spades should be black")
	}
}

func TestCanStackOn(t *testing.T) {
	// 5 of Clubs (black) on 6 of Hearts (red): valid
	fiveClubs := Card((5-1)*4 + SuitClubs)
	sixHearts := Card((6-1)*4 + SuitHearts)
	if !fiveClubs.CanStackOn(sixHearts) {
		t.Error("5C should stack on 6H")
	}

	// 5 of Clubs on 6 of Clubs: invalid (same color)
	sixClubs := Card((6-1)*4 + SuitClubs)
	if fiveClubs.CanStackOn(sixClubs) {
		t.Error("5C should not stack on 6C (same color)")
	}

	// 5 of Clubs on 7 of Hearts: invalid (wrong rank)
	sevenHearts := Card((7-1)*4 + SuitHearts)
	if fiveClubs.CanStackOn(sevenHearts) {
		t.Error("5C should not stack on 7H (wrong rank)")
	}

	// King cannot stack on anything in terms of CanStackOn
	// (nothing has rank 14)
	kingSpades := Card((13-1)*4 + SuitSpades)
	_ = kingSpades
}

func TestCanGoToFoundation(t *testing.T) {
	var tops [4]int8

	// Ace of Clubs (rank 1) can go to empty clubs pile
	aceClubs := Card((1-1)*4 + SuitClubs)
	if !aceClubs.CanGoToFoundation(tops) {
		t.Error("Ace of Clubs should go to empty foundation")
	}

	// 2 of Clubs can't go yet (ace not placed)
	twoClubs := Card((2-1)*4 + SuitClubs)
	if twoClubs.CanGoToFoundation(tops) {
		t.Error("2 of Clubs should not go when foundation is empty")
	}

	// After placing Ace of Clubs, 2 of Clubs can go
	tops[SuitClubs] = 1
	if !twoClubs.CanGoToFoundation(tops) {
		t.Error("2 of Clubs should go after Ace is placed")
	}

	// Ace of Diamonds still can't go to clubs pile
	if aceClubs.CanGoToFoundation(tops) {
		t.Error("Ace of Clubs should not go when clubs already has rank 1")
	}
}

func TestNewDeck(t *testing.T) {
	deck := NewDeck()
	if len(deck) != 52 {
		t.Fatalf("expected 52 cards, got %d", len(deck))
	}
	seen := make(map[Card]bool)
	for _, c := range deck {
		if seen[c] {
			t.Errorf("duplicate card %d", c)
		}
		seen[c] = true
	}
}
