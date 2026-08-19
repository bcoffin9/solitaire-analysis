package analysis

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coffinw9/solitaire-analysis/pkg/game"
	"github.com/coffinw9/solitaire-analysis/pkg/solver"
)

// RunOptions configures how RunAnalysis operates.
type RunOptions struct {
	NumDeals        int
	TimeoutMs       int
	NumWorkers      int
	Configs         []Config
	ProgressSeconds int // how often to print progress to stderr (0 = no progress)
}

type dealTask struct {
	seed int64
}

type dealResult struct {
	configIdx    int
	perfectResult solver.Result
	heurResult    solver.Result
}

// RunAnalysis runs the full analysis and returns the aggregated results.
func RunAnalysis(opts RunOptions) AnalysisResult {
	start := time.Now()
	timeout := time.Duration(opts.TimeoutMs) * time.Millisecond

	tasks := make(chan dealTask, opts.NumWorkers*2)
	results := make(chan dealResult, opts.NumWorkers*4)

	// Progress counter
	var done atomic.Int64
	total := int64(opts.NumDeals) * int64(len(opts.Configs))

	// Progress reporter
	progressInterval := time.Duration(opts.ProgressSeconds) * time.Second
	var progressStop chan struct{}
	if opts.ProgressSeconds > 0 {
		progressStop = make(chan struct{})
		go func() {
			ticker := time.NewTicker(progressInterval)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					d := done.Load()
					pct := float64(d) / float64(total) * 100
					elapsed := time.Since(start).Seconds()
					fmt.Printf("\r[%.1fs] Progress: %d/%d (%.1f%%)", elapsed, d, total, pct)
				case <-progressStop:
					fmt.Println()
					return
				}
			}
		}()
	}

	// Worker pool
	var wg sync.WaitGroup
	for w := 0; w < opts.NumWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range tasks {
				for ci, cfg := range opts.Configs {
					g := game.Deal(task.seed, cfg.DrawMode, cfg.MaxPlaythroughs)

					// Perfect solver (copies internally for pre-allocated DFS state)
					ctx, cancel := context.WithTimeout(context.Background(), timeout)
					pResult := solver.SolvePerfect(ctx, g)
					cancel()

					// Heuristic solver (copies internally on first line)
					hResult := solver.SolveHeuristic(g)

					results <- dealResult{
						configIdx:    ci,
						perfectResult: pResult,
						heurResult:    hResult,
					}
					done.Add(1)
				}
			}
		}()
	}

	// Feed tasks
	go func() {
		for seed := int64(0); seed < int64(opts.NumDeals); seed++ {
			tasks <- dealTask{seed: seed}
		}
		close(tasks)
		wg.Wait()
		close(results)
	}()

	// Collect results
	type configAccum struct {
		perfectWins, perfectLosses, perfectTimeouts int
		heurWins, heurLosses                       int
	}
	accum := make([]configAccum, len(opts.Configs))
	expected := opts.NumDeals * len(opts.Configs)
	count := 0
	for r := range results {
		a := &accum[r.configIdx]
		switch r.perfectResult {
		case solver.Win:
			a.perfectWins++
		case solver.Loss:
			a.perfectLosses++
		case solver.Timeout:
			a.perfectTimeouts++
		}
		switch r.heurResult {
		case solver.Win:
			a.heurWins++
		case solver.Loss:
			a.heurLosses++
		}
		count++
	}
	_ = expected // count should equal expected when done

	if progressStop != nil {
		close(progressStop)
		time.Sleep(10 * time.Millisecond) // let goroutine print newline
	}

	elapsed := time.Since(start).Seconds()

	// Build output
	cfgResults := make([]ConfigResult, len(opts.Configs))
	for i, cfg := range opts.Configs {
		a := accum[i]
		n := float64(opts.NumDeals)
		cfgResults[i] = ConfigResult{
			DrawMode:        cfg.DrawMode,
			MaxPlaythroughs: cfg.MaxPlaythroughs,
			PerfectKnowledge: SolverStats{
				Wins:        a.perfectWins,
				Losses:      a.perfectLosses,
				Timeouts:    a.perfectTimeouts,
				WinRate:     float64(a.perfectWins) / n,
				TimeoutRate: float64(a.perfectTimeouts) / n,
			},
			NormalPlay: SolverStats{
				Wins:    a.heurWins,
				Losses:  a.heurLosses,
				WinRate: float64(a.heurWins) / n,
			},
		}
	}

	return AnalysisResult{
		Timestamp:       time.Now().UTC(),
		NumDeals:        opts.NumDeals,
		SolverTimeoutMs: opts.TimeoutMs,
		NumWorkers:      opts.NumWorkers,
		DurationSeconds: elapsed,
		Configurations:  cfgResults,
	}
}
