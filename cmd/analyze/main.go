package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/coffinw9/solitaire-analysis/pkg/analysis"
)

func main() {
	var (
		numDeals     = flag.Int("deals", 10000, "Number of deals to analyze")
		timeoutSec   = flag.Int("timeout", 5, "Per-deal solver timeout in seconds")
		numWorkers   = flag.Int("workers", runtime.NumCPU(), "Number of goroutine workers")
		outputPath   = flag.String("output", "", "Output file path (default: results/analysis_TIMESTAMP.json)")
		drawMode     = flag.Int("draw", 0, "Draw mode to analyze (1 or 3; 0 = both)")
		playthroughs = flag.Int("playthroughs", 0, "Max playthroughs to analyze (any positive integer; 0 = use defaults 3/5/10)")
	)
	flag.Parse()

	// Build configurations from flags.
	// --draw and --playthroughs each independently select which values to use;
	// any positive integer is accepted for --playthroughs so ad-hoc values like 50 work.
	drawModes := []int{1, 3}
	if *drawMode != 0 {
		if *drawMode != 1 && *drawMode != 3 {
			fmt.Fprintf(os.Stderr, "Error: --draw must be 1 or 3 (got %d)\n", *drawMode)
			os.Exit(1)
		}
		drawModes = []int{*drawMode}
	}
	passCounts := []int{3, 5, 10}
	if *playthroughs != 0 {
		if *playthroughs < 1 {
			fmt.Fprintf(os.Stderr, "Error: --playthroughs must be a positive integer (got %d)\n", *playthroughs)
			os.Exit(1)
		}
		passCounts = []int{*playthroughs}
	}
	var configs []analysis.Config
	for _, d := range drawModes {
		for _, p := range passCounts {
			configs = append(configs, analysis.Config{DrawMode: d, MaxPlaythroughs: p})
		}
	}

	// Determine output path
	out := *outputPath
	if out == "" {
		ts := time.Now().Format("20060102_150405")
		out = fmt.Sprintf("results/analysis_%s.json", ts)
	}
	if err := os.MkdirAll("results", 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating results directory: %v\n", err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "Running analysis: %d deals, timeout=%ds, workers=%d, configs=%d\n",
		*numDeals, *timeoutSec, *numWorkers, len(configs))

	opts := analysis.RunOptions{
		NumDeals:        *numDeals,
		TimeoutMs:       *timeoutSec * 1000,
		NumWorkers:      *numWorkers,
		Configs:         configs,
		ProgressSeconds: 5,
	}

	result := analysis.RunAnalysis(opts)

	// Write JSON output
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling JSON: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(out, data, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "Results written to %s\n", out)

	// Print summary to stdout
	fmt.Printf("Analysis complete: %d deals in %.1fs\n", result.NumDeals, result.DurationSeconds)
	fmt.Printf("%-8s %-14s %-12s %-12s\n", "Draw", "Playthroughs", "Perfect%", "Heuristic%")
	for _, cfg := range result.Configurations {
		fmt.Printf("%-8d %-14d %-12.1f %-12.1f\n",
			cfg.DrawMode, cfg.MaxPlaythroughs,
			cfg.PerfectKnowledge.WinRate*100,
			cfg.NormalPlay.WinRate*100)
	}
}
