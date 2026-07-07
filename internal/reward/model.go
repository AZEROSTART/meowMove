package reward

import (
	"time"
)

type RewardRule struct {
	Key          string          `json:"key"`
	ActivityType string          `json:"activity_type"`
	Source       *string         `json:"source"`
	Rate         float64         `json:"rate"`
	Bonus        []byte          `json:"bonus"` // nullable JSONB column; nil when DB value is NULL
	Active       bool            `json:"active"`
}

type RuleBonus struct {
	DailyGoalSteps  *int `json:"daily_goal_steps"`
	DailyGoalReward *int `json:"daily_goal_reward"`
	DailyManualCap  *int `json:"daily_manual_cap"` // only informational here; enforcement is in activity pkg
}

type Transaction struct {
	ID          string    `json:"id"`
	WalletID    string    `json:"wallet_id"`
	CurrencyKey string    `json:"currency_key"`
	Amount      int       `json:"amount"`
	Reason      string    `json:"reason"`
	ReferenceID *string   `json:"reference_id,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}
