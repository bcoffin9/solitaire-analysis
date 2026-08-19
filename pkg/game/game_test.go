package game

import (
	"testing"
)

func TestDeal(t *testing.T) {
	g := Deal(42, 1, 3)

	// Check tableau column card counts
	totalFaceDown := 0
	totalFaceUp := 0
	for col := 0; col < 7; col++ {
		expected := col + 1
		actual := len(g.Tableau[col].FaceDown) + len(g.Tableau[col].FaceUp)
		if actual != expected {
			t.Errorf("col %d: expected %d cards, got %d", col, expected, actual)
		}
		if len(g.Tableau[col].FaceUp) != 1 {
			t.Errorf("col %d: expected 1 face-up card, got %d", col, len(g.Tableau[col].FaceUp))
		}
		totalFaceDown += len(g.Tableau[col].FaceDown)
		totalFaceUp += len(g.Tableau[col].FaceUp)
	}

	// 1+2+3+4+5+6+7 = 28 cards in tableau
	if totalFaceDown+totalFaceUp != 28 {
		t.Errorf("expected 28 tableau cards, got %d", totalFaceDown+totalFaceUp)
	}

	// 52 - 28 = 24 in stock
	if len(g.Stock) != 24 {
		t.Errorf("expected 24 stock cards, got %d", len(g.Stock))
	}

	if len(g.Waste) != 0 {
		t.Errorf("expected empty waste, got %d", len(g.Waste))
	}

	// passLimit=3, so PassesRemaining=2
	if g.PassesRemaining != 2 {
		t.Errorf("expected PassesRemaining=2, got %d", g.PassesRemaining)
	}

	// All 52 cards present exactly once
	seen := make(map[byte]int)
	for col := 0; col < 7; col++ {
		for _, c := range g.Tableau[col].FaceDown {
			seen[byte(c)]++
		}
		for _, c := range g.Tableau[col].FaceUp {
			seen[byte(c)]++
		}
	}
	for _, c := range g.Stock {
		seen[byte(c)]++
	}
	for i := 0; i < 52; i++ {
		if seen[byte(i)] != 1 {
			t.Errorf("card %d appears %d times", i, seen[byte(i)])
		}
	}
}

func TestCopyDeep(t *testing.T) {
	g := Deal(1, 1, 3)
	g2 := g.Copy()

	// Mutate g; g2 should be unaffected
	g.Tableau[0].FaceUp = append(g.Tableau[0].FaceUp, 0)
	if len(g2.Tableau[0].FaceUp) != 1 {
		t.Error("Copy is not deep: modifying original affected copy")
	}

	g.Stock = append(g.Stock, 0)
	if len(g2.Stock) != 24 {
		t.Error("Copy is not deep: Stock slice shared")
	}
}

func TestIsWon(t *testing.T) {
	g := &GameState{}
	if g.IsWon() {
		t.Error("empty game should not be won")
	}
	g.Foundation = [4]int8{13, 13, 13, 13}
	if !g.IsWon() {
		t.Error("full foundations should be won")
	}
}

func TestDrawAndRecycle(t *testing.T) {
	g := Deal(5, 1, 3)
	stockLen := len(g.Stock)

	// Draw all stock
	for len(g.Stock) > 0 {
		ok := g.DrawFromStock()
		if !ok {
			t.Fatal("DrawFromStock failed unexpectedly")
		}
	}
	if len(g.Waste) != stockLen {
		t.Errorf("expected %d waste cards, got %d", stockLen, len(g.Waste))
	}

	// Recycle
	ok := g.RecycleWaste()
	if !ok {
		t.Fatal("RecycleWaste failed")
	}
	if len(g.Stock) != stockLen {
		t.Errorf("expected %d stock cards after recycle, got %d", stockLen, len(g.Stock))
	}
	if g.PassesRemaining != 1 {
		t.Errorf("expected PassesRemaining=1, got %d", g.PassesRemaining)
	}

	// Draw and recycle again
	for len(g.Stock) > 0 {
		g.DrawFromStock()
	}
	ok = g.RecycleWaste()
	if !ok {
		t.Fatal("second recycle should succeed")
	}
	if g.PassesRemaining != 0 {
		t.Errorf("expected PassesRemaining=0, got %d", g.PassesRemaining)
	}

	// Third recycle should fail
	for len(g.Stock) > 0 {
		g.DrawFromStock()
	}
	ok = g.RecycleWaste()
	if ok {
		t.Error("third recycle should fail (passLimit=3 means 2 recycles)")
	}
}

func TestStateKey(t *testing.T) {
	g1 := Deal(7, 1, 3)
	g2 := g1.Copy()

	k1 := g1.StateKey()
	k2 := g2.StateKey()
	if k1 != k2 {
		t.Error("identical states should have identical keys")
	}

	// Mutate g2's passes remaining
	g2.PassesRemaining--
	k3 := g2.StateKey()
	if k1 == k3 {
		t.Error("different PassesRemaining should produce different keys")
	}
}
