package task

import "time"

type Template struct {
	ID        string    `db:"id"         json:"id"`
	Key       string    `db:"key"        json:"key"`
	Title     string    `db:"title"      json:"title"`
	Subtitle  string    `db:"subtitle"   json:"subtitle"`
	Icon      string    `db:"icon"       json:"icon"`
	Reward    int       `db:"reward"     json:"reward"`
	SortOrder int       `db:"sort_order" json:"-"`
	Active    bool      `db:"active"     json:"-"`
	CreatedAt time.Time `db:"created_at" json:"-"`
}

type Task struct {
	Template
	IsCompleted bool       `json:"is_completed"`
	CompletedAt *time.Time `json:"completed_at"`
}
