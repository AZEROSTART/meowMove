package reward

import "testing"

func TestComputeEarned(t *testing.T) {
	cases := []struct {
		name  string
		value float64
		rate  float64
		want  int
	}{
		{"zero value", 0, 0.01, 0},
		{"steps healthkit rate", 3200, 0.01, 32},
		{"floor rounding", 3201, 0.01, 32},   // 32.01 → floors to 32
		{"active minutes rate", 35, 2.0, 70},
		{"manual steps rate", 3000, 0.005, 15},
		{"sub-unit result floors to zero", 50, 0.01, 0}, // 0.5 → 0
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := computeEarned(tc.value, tc.rate)
			if got != tc.want {
				t.Errorf("computeEarned(%v, %v) = %d; want %d", tc.value, tc.rate, got, tc.want)
			}
		})
	}
}

func TestCrossedGoal(t *testing.T) {
	cases := []struct {
		name      string
		prevTotal float64
		delta     float64
		goal      float64
		want      bool
	}{
		{"exactly hits goal", 7000, 1000, 8000, true},
		{"overshoots goal", 6000, 3000, 8000, true},
		{"already above goal before", 8000, 500, 8000, false}, // prevTotal >= goal → no bonus
		{"still below after", 5000, 1000, 8000, false},
		{"zero delta", 7999, 0, 8000, false},
		{"first step crosses", 0, 8001, 8000, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := crossedGoal(tc.prevTotal, tc.delta, tc.goal)
			if got != tc.want {
				t.Errorf("crossedGoal(%v, %v, %v) = %v; want %v",
					tc.prevTotal, tc.delta, tc.goal, got, tc.want)
			}
		})
	}
}
