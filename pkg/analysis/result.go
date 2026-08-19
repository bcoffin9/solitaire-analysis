package analysis

import "time"

// SolverStats holds win/loss/timeout counts for a solver run.
type SolverStats struct {
	Wins       int     `json:"wins"`
	Losses     int     `json:"losses"`
	Timeouts   int     `json:"timeouts,omitempty"`
	WinRate    float64 `json:"win_rate"`
	TimeoutRate float64 `json:"timeout_rate,omitempty"`
}

// ConfigResult holds perfect and heuristic results for one configuration.
type ConfigResult struct {
	DrawMode        int         `json:"draw_mode"`
	MaxPlaythroughs int         `json:"max_playthroughs"`
	PerfectKnowledge SolverStats `json:"perfect_knowledge"`
	NormalPlay       SolverStats `json:"normal_play"`
}

// AnalysisResult is the top-level JSON output structure.
type AnalysisResult struct {
	Timestamp       time.Time      `json:"timestamp"`
	NumDeals        int            `json:"num_deals"`
	SolverTimeoutMs int            `json:"solver_timeout_ms"`
	NumWorkers      int            `json:"num_workers"`
	DurationSeconds float64        `json:"duration_seconds"`
	Configurations  []ConfigResult `json:"configurations"`
}
