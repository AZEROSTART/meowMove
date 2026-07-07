package activity

import (
	"testing"
	"time"
)

func TestValidateInput(t *testing.T) {
	valid := RecordInput{
		Source:       "healthkit",
		ActivityType: "steps",
		Value:        1000,
		OccurredAt:   time.Now().Add(-1 * time.Hour),
	}

	t.Run("valid healthkit steps", func(t *testing.T) {
		if err := validateInput(valid); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("valid manual active_minutes", func(t *testing.T) {
		inp := valid
		inp.Source = "manual"
		inp.ActivityType = "active_minutes"
		if err := validateInput(inp); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("unknown source", func(t *testing.T) {
		inp := valid
		inp.Source = "fitbit"
		if err := validateInput(inp); err == nil {
			t.Error("expected error for unknown source")
		}
	})

	t.Run("unknown activity_type", func(t *testing.T) {
		inp := valid
		inp.ActivityType = "pushups"
		if err := validateInput(inp); err == nil {
			t.Error("expected error for unknown activity_type")
		}
	})

	t.Run("future occurred_at", func(t *testing.T) {
		inp := valid
		inp.OccurredAt = time.Now().Add(10 * time.Minute)
		if err := validateInput(inp); err == nil {
			t.Error("expected error for future occurred_at")
		}
	})

	t.Run("just within future tolerance", func(t *testing.T) {
		inp := valid
		inp.OccurredAt = time.Now().Add(4 * time.Minute)
		if err := validateInput(inp); err != nil {
			t.Errorf("unexpected error within tolerance: %v", err)
		}
	})
}

func TestManualDailyCap_Logic(t *testing.T) {
	// Test that the cap map has sensible values for both types.
	cases := []struct {
		actType string
		cap     float64
	}{
		{"steps", 3000},
		{"active_minutes", 60},
	}
	for _, tc := range cases {
		cap, ok := manualDailyCap[tc.actType]
		if !ok {
			t.Errorf("manualDailyCap missing key %q", tc.actType)
			continue
		}
		if cap != tc.cap {
			t.Errorf("manualDailyCap[%q] = %v; want %v", tc.actType, cap, tc.cap)
		}
	}
}
