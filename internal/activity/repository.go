package activity

import (
	"context"
	"database/sql"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// InsertIgnoreDuplicate inserts a record and returns (record, true) on success,
// (nil, false) when the device_activity_id already exists (silent dedup).
func (r *Repository) InsertIgnoreDuplicate(ctx context.Context, rec RecordInput, userID string) (*Record, bool, error) {
	const q = `
		INSERT INTO activity_records (user_id, source, activity_type, value, device_activity_id, occurred_at)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (user_id, device_activity_id) WHERE device_activity_id IS NOT NULL DO NOTHING
		RETURNING id, user_id, source, activity_type, value, device_activity_id, occurred_at, created_at`
	row := r.db.QueryRowContext(ctx, q,
		userID, rec.Source, rec.ActivityType, rec.Value, rec.DeviceActivityID, rec.OccurredAt)
	out := &Record{}
	err := row.Scan(&out.ID, &out.UserID, &out.Source, &out.ActivityType,
		&out.Value, &out.DeviceActivityID, &out.OccurredAt, &out.CreatedAt)
	if err == sql.ErrNoRows {
		// duplicate — silently ignored
		return nil, false, nil
	}
	return out, true, err
}

// SumManualToday sums value of manual records for a user on the current UTC day.
func (r *Repository) SumManualToday(ctx context.Context, userID, activityType string) (float64, error) {
	const q = `
		SELECT COALESCE(SUM(value),0)
		FROM activity_records
		WHERE user_id=$1 AND source='manual' AND activity_type=$2
		  AND occurred_at >= $3`
	today := time.Now().UTC().Truncate(24 * time.Hour)
	var sum float64
	err := r.db.QueryRowContext(ctx, q, userID, activityType, today).Scan(&sum)
	return sum, err
}

// ListByDate returns records for a user on a given UTC date.
func (r *Repository) ListByDate(ctx context.Context, userID string, date time.Time) ([]Record, error) {
	const q = `
		SELECT id, user_id, source, activity_type, value, device_activity_id, occurred_at, created_at
		FROM activity_records
		WHERE user_id=$1 AND occurred_at >= $2 AND occurred_at < $3
		ORDER BY occurred_at DESC`
	start := date.UTC().Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	rows, err := r.db.QueryContext(ctx, q, userID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		var rec Record
		if err := rows.Scan(&rec.ID, &rec.UserID, &rec.Source, &rec.ActivityType,
			&rec.Value, &rec.DeviceActivityID, &rec.OccurredAt, &rec.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}
