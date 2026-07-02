package activity

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/meowmove/backend/pkg/event"
)

// ActivityRecordedPayload is published on the event bus after a successful insert.
type ActivityRecordedPayload struct {
	Record *Record
}

// manualDailyCap is the maximum raw-value units a user can get from manual records per day.
// Per activity type: steps capped at 3000, active_minutes at 60.
var manualDailyCap = map[string]float64{
	"steps":          3000,
	"active_minutes": 60,
}

type Service struct {
	repo *Repository
	bus  *event.Bus
}

func NewService(db *sql.DB, bus *event.Bus) *Service {
	return &Service{repo: NewRepository(db), bus: bus}
}

// Upload processes a batch of activity records from the client.
// Returns the list of newly-inserted records (duplicates are silently skipped).
func (s *Service) Upload(ctx context.Context, userID string, inputs []RecordInput) ([]*Record, error) {
	var saved []*Record
	for _, inp := range inputs {
		if err := validateInput(inp); err != nil {
			return nil, err
		}
		// Enforce manual daily cap (R5 anti-cheat)
		if inp.Source == "manual" {
			if err := s.enforceManualCap(ctx, userID, inp); err != nil {
				return nil, err
			}
		}
		rec, inserted, err := s.repo.InsertIgnoreDuplicate(ctx, inp, userID)
		if err != nil {
			return nil, fmt.Errorf("insert activity: %w", err)
		}
		if !inserted {
			continue // silent dedup
		}
		saved = append(saved, rec)
		s.bus.Publish(event.Event{
			Type:    event.ActivityRecorded,
			Payload: ActivityRecordedPayload{Record: rec},
		})
	}
	return saved, nil
}

func (s *Service) ListByDate(ctx context.Context, userID string, date time.Time) ([]Record, error) {
	return s.repo.ListByDate(ctx, userID, date)
}

func (s *Service) enforceManualCap(ctx context.Context, userID string, inp RecordInput) error {
	cap, ok := manualDailyCap[inp.ActivityType]
	if !ok {
		return nil
	}
	existing, err := s.repo.SumManualToday(ctx, userID, inp.ActivityType)
	if err != nil {
		return err
	}
	if existing+inp.Value > cap {
		allowed := cap - existing
		if allowed < 0 {
			allowed = 0
		}
		return fmt.Errorf("manual %s daily cap reached (remaining: %.0f)", inp.ActivityType, allowed)
	}
	return nil
}

func validateInput(inp RecordInput) error {
	switch inp.Source {
	case "healthkit", "healthconnect", "manual":
	default:
		return fmt.Errorf("unknown source: %s", inp.Source)
	}
	switch inp.ActivityType {
	case "steps", "active_minutes":
	default:
		return fmt.Errorf("unknown activity_type: %s", inp.ActivityType)
	}
	if inp.OccurredAt.After(time.Now().Add(5 * time.Minute)) {
		return fmt.Errorf("occurred_at cannot be in the future")
	}
	return nil
}
