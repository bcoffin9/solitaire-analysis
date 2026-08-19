package analysis

import (
	"testing"
)

func TestAllConfigs(t *testing.T) {
	configs := AllConfigs()
	if len(configs) != 6 {
		t.Fatalf("expected 6 configs, got %d", len(configs))
	}

	// Check we have draw=1 and draw=3, each with 3, 5, 10 playthroughs
	drawModes := make(map[int]int)
	passes := make(map[int]int)
	for _, c := range configs {
		drawModes[c.DrawMode]++
		passes[c.MaxPlaythroughs]++
	}
	if drawModes[1] != 3 || drawModes[3] != 3 {
		t.Errorf("expected 3 configs per draw mode, got draw1=%d draw3=%d", drawModes[1], drawModes[3])
	}
	for _, p := range []int{3, 5, 10} {
		if passes[p] != 2 {
			t.Errorf("expected 2 configs for %d playthroughs, got %d", p, passes[p])
		}
	}
}

func TestRunAnalysisSmall(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	opts := RunOptions{
		NumDeals:  10,
		TimeoutMs: 500,
		NumWorkers: 2,
		Configs:   AllConfigs(),
	}

	result := RunAnalysis(opts)

	if result.NumDeals != 10 {
		t.Errorf("expected NumDeals=10, got %d", result.NumDeals)
	}
	if len(result.Configurations) != 6 {
		t.Errorf("expected 6 configs, got %d", len(result.Configurations))
	}

	for _, cfg := range result.Configurations {
		p := cfg.PerfectKnowledge
		h := cfg.NormalPlay

		// Invariant: wins + losses + timeouts == numDeals
		if p.Wins+p.Losses+p.Timeouts != 10 {
			t.Errorf("perfect: wins+losses+timeouts=%d != 10 (draw=%d passes=%d)",
				p.Wins+p.Losses+p.Timeouts, cfg.DrawMode, cfg.MaxPlaythroughs)
		}
		if h.Wins+h.Losses != 10 {
			t.Errorf("heuristic: wins+losses=%d != 10 (draw=%d passes=%d)",
				h.Wins+h.Losses, cfg.DrawMode, cfg.MaxPlaythroughs)
		}

		// Invariant: normal play wins <= perfect knowledge wins
		if h.Wins > p.Wins+p.Timeouts {
			t.Errorf("heuristic wins (%d) > perfect wins+timeouts (%d) (draw=%d passes=%d)",
				h.Wins, p.Wins+p.Timeouts, cfg.DrawMode, cfg.MaxPlaythroughs)
		}
	}
}
