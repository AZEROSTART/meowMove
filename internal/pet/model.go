package pet

import (
	"encoding/json"
	"time"
)

type PetSpecies struct {
	SpeciesKey   string          `json:"species_key"`
	DisplayName  string          `json:"display_name"`
	GrowthCurve  json.RawMessage `json:"growth_curve"`
	DefaultState SpeciesDefaults `json:"default_state"`
	AssetRefs    json.RawMessage `json:"asset_refs"`
}

type SpeciesDefaults struct {
	SatietyMax           float64 `json:"satiety_max"`
	SatietyDecayPerHour  float64 `json:"satiety_decay_per_hour"`
	IntimacyPerFeed      float64 `json:"intimacy_per_feed"`
	IntimacyPerPlay      float64 `json:"intimacy_per_play"`
	IntimacyPerDailyVisit float64 `json:"intimacy_per_daily_visit"`
}

type GrowthLevel struct {
	Level       int     `json:"level"`
	MinIntimacy float64 `json:"min_intimacy"`
}

type Pet struct {
	ID         string          `json:"id"`
	UserID     string          `json:"user_id"`
	SpeciesKey string          `json:"species_key"`
	Satiety    float64         `json:"satiety"`   // current calculated value
	Intimacy   float64         `json:"intimacy"`
	Level      int             `json:"level"`
	Equipped   json.RawMessage `json:"equipped"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

type FeedRequest struct {
	ItemKey string `json:"item_key" binding:"required"`
}

type PlayRequest struct {
	ItemKey string `json:"item_key" binding:"required"`
}
