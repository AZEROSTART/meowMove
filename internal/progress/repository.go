package progress

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) GetOrInitStreak(ctx context.Context, userID string) (*Streak, error) {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO streaks (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`, userID)
	if err != nil {
		return nil, err
	}
	s := &Streak{}
	err = r.db.QueryRowContext(ctx,
		`SELECT user_id, current, longest, last_active FROM streaks WHERE user_id=$1`, userID).
		Scan(&s.UserID, &s.Current, &s.Longest, &s.LastActive)
	return s, err
}

// RecordActivity updates the streak for today. Gentle: gap just resets to 1, no penalty.
func (r *Repository) RecordActivity(ctx context.Context, userID string, date time.Time) error {
	today := date.UTC().Truncate(24 * time.Hour)
	s, err := r.GetOrInitStreak(ctx, userID)
	if err != nil {
		return err
	}

	if s.LastActive != nil {
		last := s.LastActive.UTC().Truncate(24 * time.Hour)
		if last.Equal(today) {
			return nil // already recorded today
		}
		yesterday := today.AddDate(0, 0, -1)
		if last.Equal(yesterday) {
			s.Current++
		} else {
			s.Current = 1 // gap — reset gently (R2 principle: no punishment)
		}
	} else {
		s.Current = 1
	}
	if s.Current > s.Longest {
		s.Longest = s.Current
	}

	_, err = r.db.ExecContext(ctx,
		`UPDATE streaks SET current=$1, longest=$2, last_active=$3 WHERE user_id=$4`,
		s.Current, s.Longest, today.Format("2006-01-02"), userID)
	return err
}

func (r *Repository) WeeklySummary(ctx context.Context, userID string, weekStart time.Time) (*ProgressSummary, error) {
	weekEnd := weekStart.AddDate(0, 0, 7)
	const q = `
		SELECT
			COALESCE(SUM(CASE WHEN activity_type='steps' THEN value ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN activity_type='active_minutes' THEN value ELSE 0 END), 0),
			COUNT(DISTINCT DATE(occurred_at AT TIME ZONE 'UTC'))
		FROM activity_records
		WHERE user_id=$1 AND occurred_at>=$2 AND occurred_at<$3`
	var steps, minutes float64
	var days int
	if err := r.db.QueryRowContext(ctx, q, userID, weekStart, weekEnd).
		Scan(&steps, &minutes, &days); err != nil {
		return nil, err
	}
	return &ProgressSummary{
		Period: weekStart.Format("2006-01-02"),
		Metrics: marshalMetrics(ActivityMetrics{
			TotalSteps:    steps,
			ActiveMinutes: minutes,
			DaysActive:    days,
		}),
	}, nil
}

func marshalMetrics(m ActivityMetrics) []byte {
	b, _ := json.Marshal(m)
	return b
}
