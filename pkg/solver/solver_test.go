package solver

import (
	"context"
	"testing"
	"time"

	"github.com/coffinw9/solitaire-analysis/pkg/card"
	"github.com/coffinw9/solitaire-analysis/pkg/game"
)

func TestSolvePerfectWin(t *testing.T) {
	g := &game.GameState{}
	g.Foundation = [4]int8{13, 13, 13, 13}
	ctx := context.Background()
	r := SolvePerfect(ctx, g)
	if r != Win {
		t.Errorf("expected Win on completed game, got %v", r)
	}
}

func TestSolvePerfectTimeout(t *testing.T) {
	g := game.Deal(1, 1, 10)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	r := SolvePerfect(ctx, g)
	_ = r // should not hang
}

func TestSolvePerfectSomeDeals(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	wins, losses, timeouts := 0, 0, 0
	for seed := int64(0); seed < 20; seed++ {
		g := game.Deal(seed, 1, 3)
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		r := SolvePerfect(ctx, g)
		cancel()
		switch r {
		case Win:
			wins++
		case Loss:
			losses++
		case Timeout:
			timeouts++
		}
	}
	t.Logf("20 deals: wins=%d losses=%d timeouts=%d", wins, losses, timeouts)
}

func TestSolveHeuristicNoHang(t *testing.T) {
	for seed := int64(0); seed < 50; seed++ {
		for _, drawMode := range []int{1, 3} {
			g := game.Deal(seed, drawMode, 3)
			r := SolveHeuristic(g)
			if r == Timeout {
				t.Errorf("heuristic solver should not return Timeout (seed=%d draw=%d)", seed, drawMode)
			}
		}
	}
}

func TestSolveHeuristicWinsSubsetOfPerfect(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	for seed := int64(0); seed < 30; seed++ {
		g := game.Deal(seed, 1, 3)
		hResult := SolveHeuristic(g.Copy())

		if hResult == Win {
			ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			pResult := SolvePerfect(ctx, g.Copy())
			cancel()
			if pResult == Loss {
				t.Errorf("seed=%d: heuristic says Win but perfect says Loss", seed)
			}
		}
	}
}

func TestSafeToFoundation(t *testing.T) {
	var foundation [4]int8

	// card(rank, suit): Card = (rank-1)*4 + suit
	makeCard := func(rank, suit int) card.Card {
		return card.Card((rank-1)*4 + suit)
	}

	aceClubs := makeCard(1, card.SuitClubs)
	if !safeToFoundation(aceClubs, foundation) {
		t.Error("Ace should always be safe")
	}

	twoClubs := makeCard(2, card.SuitClubs)
	if !safeToFoundation(twoClubs, foundation) {
		t.Error("2 should always be safe")
	}

	// 3 of Clubs (black): safe only if both red suits (diamonds, hearts) have rank >= 2
	threeClubs := makeCard(3, card.SuitClubs)
	if safeToFoundation(threeClubs, foundation) {
		t.Error("3C should not be safe with empty foundation")
	}
	foundation[card.SuitDiamonds] = 2
	foundation[card.SuitHearts] = 2
	if !safeToFoundation(threeClubs, foundation) {
		t.Error("3C should be safe when both red suits have rank 2")
	}

	// 3 of Hearts (red): safe only if both black suits (clubs, spades) have rank >= 2
	threeHearts := makeCard(3, card.SuitHearts)
	foundation = [4]int8{}
	if safeToFoundation(threeHearts, foundation) {
		t.Error("3H should not be safe with empty foundation")
	}
	foundation[card.SuitClubs] = 2
	foundation[card.SuitSpades] = 2
	if !safeToFoundation(threeHearts, foundation) {
		t.Error("3H should be safe when both black suits have rank 2")
	}
}
