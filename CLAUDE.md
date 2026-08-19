# Solitaire Analysis — Claude Context

## What This Is
A Go CLI tool that simulates Klondike Solitaire at scale to measure win rates across draw modes (draw-1, draw-3) and pass limits (3, 5, 10 passes). Two solvers run per deal: a perfect-knowledge DFS solver and a heuristic solver that mimics a human player.

## Directory Layout
```
cmd/analyze/main.go        CLI entry point, flag parsing
pkg/card/card.go           1-byte card encoding: (rank-1)*4 + suit, values 0-51
pkg/game/
  game.go                  GameState, Deal, Copy (pre-allocating), move methods
  moves.go                 Move types, LegalMoves, ApplyMove, ApplyMoveInPlace, UndoMove
  state.go                 StateKey ([80]byte), StateKey() method
pkg/solver/
  perfect.go               DFS solver with visited map and in-place move apply/undo
  heuristic.go             Greedy priority-loop solver (human-knowledge only)
  result.go                Win/Loss/Timeout enum
pkg/analysis/
  config.go                Config definitions (6 total: 2 draw modes × 3 pass limits)
  worker.go                Goroutine worker pool feeding deal seeds to solvers
  result.go                JSON-serializable output structs
results/                   JSON output files (gitignored)
```

## Key Data Structures
```go
GameState {
    Tableau         [7]Column     // top of stock/waste = last element
    Foundation      [4]int8       // top rank per suit; 0 = empty
    Stock, Waste    []card.Card   // cap=24 after Copy(); never reallocate during DFS
    DrawMode        int
    PassesRemaining int
}
Column { FaceDown, FaceUp []card.Card }  // FaceUp cap=14 after Copy()
StateKey [80]byte                        // fixed-size visited-map key, max 76 bytes used
```

## Performance Design
The DFS solver is designed to be zero-allocation after the initial `g.Copy()` call:

- **`Copy()` pre-allocates to max capacity**: Stock/Waste cap=24, FaceUp cap=14, FaceDown cap=7.
  No append during DFS ever causes a reallocation.

- **In-place apply + undo**: `ApplyMoveInPlace(m)` modifies `g` directly and returns a stack-allocated
  `MoveUndo` value. `UndoMove(m, u)` reverses it exactly. Eliminates ~14 allocations per DFS node
  (vs. the old `g.Copy()` per node).

- **`MoveUndo` is a value type**: `[13]card.Card` array + a few scalars, lives on the stack.
  The moved cards are stored explicitly because a flip can overwrite position 0 of a FaceUp backing array.

- **`StateKey` is `[80]byte`**: filled with a position index instead of `strings.Builder`.
  Eliminates one string allocation per visited node; the array lives on the stack.

- **Timeout every 256 nodes**: amortizes context channel check overhead.

- **Worker pool**: one goroutine per CPU; each worker handles all 6 configs for a given seed.
  Solvers copy internally, so the worker passes the same `g` to both.

## Running
```bash
go build ./cmd/analyze
./analyze --deals 10000 --timeout 5
./analyze --draw 1 --playthroughs 3 --deals 5000 --workers 8
go test ./...
go test ./... -run TestSolvePerfectSomeDeals   # slow integration test (skip with -short)
```

## Solver Summary

| Solver | Algorithm | Wins possible | Time bound |
|--------|-----------|---------------|------------|
| Perfect | DFS + visited map | Theoretically all winnable | Per-deal timeout (default 5s) |
| Heuristic | Greedy priority loop | Subset of winnable | Bounded by cycle detection |

The heuristic solver uses only face-up information (no perfect knowledge) and serves as a proxy for skilled human play.
