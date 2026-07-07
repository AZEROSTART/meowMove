package reward

import "math"

// computeEarned returns the integer fish-treat amount for a given value and rate.
// Uses floor so partial-unit activity never rounds up.
func computeEarned(value, rate float64) int {
	return int(math.Floor(value * rate))
}

// crossedGoal reports whether adding delta to prevTotal causes the goal threshold
// to be crossed for the first time (i.e. prevTotal < goal && prevTotal+delta >= goal).
func crossedGoal(prevTotal, delta, goal float64) bool {
	return prevTotal < goal && prevTotal+delta >= goal
}
