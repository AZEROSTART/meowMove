package progress

import (
	"encoding/json"
	"time"
)

type Streak struct {
	UserID     string     `json:"user_id"`
	Current    int        `json:"current"`
	Longest    int        `json:"longest"`
	LastActive *time.Time `json:"last_active,omitempty"`
}

type ProgressSummary struct {
	Period  string          `json:"period"`
	Metrics json.RawMessage `json:"metrics"`
}

// StreakMetrics are embedded in the metrics JSON for progress snapshots.
type ActivityMetrics struct {
	TotalSteps    float64 `json:"total_steps"`
	ActiveMinutes float64 `json:"active_minutes"`
	DaysActive    int     `json:"days_active"`
}
