package task

import (
	"context"
	"database/sql"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// ListWithStatus returns all active task templates with today's completion status for the user.
func (r *Repository) ListWithStatus(ctx context.Context, userID string, today time.Time) ([]Task, error) {
	const q = `
		SELECT
			t.id, t.key, t.title, t.subtitle, t.icon, t.reward, t.sort_order,
			c.created_at AS completed_at
		FROM task_templates t
		LEFT JOIN task_completions c
			ON c.task_template_id = t.id
			AND c.user_id = $1
			AND c.completed_date = $2
		WHERE t.active = TRUE
		ORDER BY t.sort_order`

	rows, err := r.db.QueryContext(ctx, q, userID, today.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var tk Task
		var completedAt sql.NullTime
		if err := rows.Scan(
			&tk.ID, &tk.Key, &tk.Title, &tk.Subtitle, &tk.Icon, &tk.Reward, &tk.SortOrder,
			&completedAt,
		); err != nil {
			return nil, err
		}
		if completedAt.Valid {
			tk.IsCompleted = true
			tk.CompletedAt = &completedAt.Time
		}
		tasks = append(tasks, tk)
	}
	return tasks, rows.Err()
}

// GetTemplate returns a single active task template by ID.
func (r *Repository) GetTemplate(ctx context.Context, id string) (*Template, error) {
	const q = `SELECT id, key, title, subtitle, icon, reward, sort_order FROM task_templates WHERE id=$1 AND active=TRUE`
	var t Template
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&t.ID, &t.Key, &t.Title, &t.Subtitle, &t.Icon, &t.Reward, &t.SortOrder,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// Complete inserts a completion record; returns (completedAt, nil) on success,
// or (zero, ErrAlreadyCompleted) if already done today.
func (r *Repository) Complete(ctx context.Context, userID, templateID string, today time.Time) (time.Time, error) {
	const q = `
		INSERT INTO task_completions (user_id, task_template_id, completed_date)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, task_template_id, completed_date) DO NOTHING
		RETURNING created_at`

	var completedAt time.Time
	err := r.db.QueryRowContext(ctx, q, userID, templateID, today.Format("2006-01-02")).
		Scan(&completedAt)
	if err == sql.ErrNoRows {
		return time.Time{}, ErrAlreadyCompleted
	}
	return completedAt, err
}
