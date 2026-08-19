package solver

// Result represents the outcome of solving a deal.
type Result int

const (
	Win     Result = iota // game is solvable
	Loss                  // game is proven unsolvable
	Timeout               // solver ran out of time
)

func (r Result) String() string {
	switch r {
	case Win:
		return "Win"
	case Loss:
		return "Loss"
	case Timeout:
		return "Timeout"
	default:
		return "Unknown"
	}
}
