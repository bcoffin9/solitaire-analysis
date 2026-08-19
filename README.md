# Klondike Solitaire Analysis

A Go tool that answers two questions about Klondike Solitaire across six rule configurations:

1. **Perfect knowledge** — what percentage of deals are winnable when the solver knows all card positions (face-down tableau cards and stock order)?
2. **Normal play** — what percentage of deals are won by a heuristic player who can only see face-up cards?

Both questions are evaluated for draw mode (1 or 3) × max playthroughs (3, 5, 10), producing six configurations per run.

---

## Prerequisites

Go 1.21 or later. If Go is installed via Homebrew and not on your PATH:

```bash
export PATH="/opt/homebrew/bin:$PATH"
```

---

## Build

```bash
go build -o analyze ./cmd/analyze/
```

---

## Usage

```bash
# Defaults: 10,000 deals, 5s timeout, all CPUs, all 6 configs
./analyze

# Faster smoke test
./analyze --deals 100 --timeout 2 --workers 4

# Single configuration
./analyze --draw 1 --playthroughs 3

# Custom output path
./analyze --deals 10000 --output results/final.json
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--deals` | `10000` | Number of random deals to analyze |
| `--timeout` | `5` | Per-deal perfect solver timeout in seconds |
| `--workers` | `runtime.NumCPU()` | Number of parallel goroutines |
| `--draw` | both | Restrict to draw mode `1` or `3` |
| `--playthroughs` | all | Restrict to pass limit `3`, `5`, or `10` |
| `--output` | auto | Output JSON path (default: `results/analysis_TIMESTAMP.json`) |

Progress is printed to stderr every 5 seconds. A summary table is printed to stdout on completion.

---

## Output

Results are written as JSON to `results/`. Example (50 deals, 1s timeout):

```json
{
  "timestamp": "2026-08-18T17:00:21Z",
  "num_deals": 50,
  "solver_timeout_ms": 1000,
  "num_workers": 4,
  "duration_seconds": 42.5,
  "configurations": [
    {
      "draw_mode": 1,
      "max_playthroughs": 3,
      "perfect_knowledge": {
        "wins": 33,
        "losses": 0,
        "timeouts": 17,
        "win_rate": 0.66,
        "timeout_rate": 0.34
      },
      "normal_play": {
        "wins": 7,
        "losses": 43,
        "win_rate": 0.14
      }
    }
  ]
}
```

`perfect_knowledge.timeouts` counts deals where the DFS exceeded the per-deal timeout — these are likely (but not guaranteed) wins. Raise `--timeout` to convert timeouts into confirmed wins/losses at the cost of longer runtime.

---

## How it works

### Card encoding

Cards are a single byte: `(rank - 1) * 4 + suit`. Ranks 1–13 (Ace–King), suits 0–3 (Clubs, Diamonds, Hearts, Spades).

### Deal generation

`Deal(seed, drawMode, passLimit)` uses `math/rand` with Fisher-Yates shuffle. Column `i` gets `i+1` cards (last face-up); the remaining 24 go to stock. `PassesRemaining = passLimit - 1` (the first pass through the deck is already in progress at deal time).

### Perfect solver

DFS with a visited-state map. Move prioritization:

1. **Auto-play** (if any exist, return only these): Aces, 2s, and any card satisfying the safety rule to foundation
2. Tableau→tableau moves that reveal face-down cards (most face-down first)
3. Waste→foundation (safe)
4. Waste→tableau
5. Unsafe foundation moves from tableau
6. Non-revealing tableau moves
7. Draw from stock
8. Recycle waste

**Safety rule**: a card of rank R is safe to send to foundation when all opposite-color cards of rank R−1 are already on the foundation (R ≤ 2 is always safe).

Context cancellation is checked every 256 nodes to avoid channel overhead.

### Heuristic solver

A priority loop that always restarts from priority 1 after any move:

1. Mandatory/safe foundation (Ace, 2, or safe card) from tableau or waste
2. Best reveal (move entire face-up stack off the column with the most hidden cards)
3. Waste top → foundation (if safe)
4. Waste top → tableau (sequence-building or King to empty)
5. Any tableau→tableau move (capped to prevent face-up cycling)
6. Draw from stock
7. Recycle waste
8. Loss

Cycle detection: at each stock-empty checkpoint, a snapshot of (foundation tops, per-column face-down counts) is recorded. If the same snapshot appears twice, no further cycling can help and the solver returns Loss.

### Worker pool

Seeds 0…N−1 are distributed to a goroutine pool via a channel. Each worker runs both solvers for every selected configuration on each deal. Results are collected by a single goroutine. The invariant `wins + losses + timeouts == numDeals` holds per configuration.

---

## Development

```bash
go test ./...              # all tests
go test -race ./...        # race detector
go test -short ./...       # skip integration tests
go test -run TestName ./pkg/solver/   # single test
```

---

## Project structure

```
cmd/analyze/main.go          CLI entry point
pkg/card/card.go             Card type and stacking rules
pkg/game/game.go             GameState, Deal, Copy, mutation methods
pkg/game/moves.go            Move types, LegalMoves, ApplyMove
pkg/game/state.go            StateKey for DFS visited map
pkg/solver/perfect.go        DFS perfect solver
pkg/solver/heuristic.go      Priority-based heuristic solver
pkg/solver/result.go         Win/Loss/Timeout enum
pkg/analysis/config.go       Six standard configurations
pkg/analysis/result.go       JSON output structs
pkg/analysis/worker.go       Goroutine worker pool
results/                     Output JSON files (gitignored)
```
