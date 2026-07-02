package activity

import "time"

// Record matches the activity_records table.
type Record struct {
	ID               string    `json:"id"`
	UserID           string    `json:"user_id"`
	Source           string    `json:"source"`     // healthkit | healthconnect | manual
	ActivityType     string    `json:"activity_type"` // steps | active_minutes
	Value            float64   `json:"value"`
	DeviceActivityID *string   `json:"device_activity_id,omitempty"`
	OccurredAt       time.Time `json:"occurred_at"`
	CreatedAt        time.Time `json:"created_at"`
}

// UploadRequest is what the client sends (may be a batch).
type UploadRequest struct {
	Records []RecordInput `json:"records" binding:"required,min=1,max=100"`
}

type RecordInput struct {
	Source           string    `json:"source" binding:"required"`
	ActivityType     string    `json:"activity_type" binding:"required"`
	Value            float64   `json:"value" binding:"required,gt=0"`
	DeviceActivityID *string   `json:"device_activity_id"`
	OccurredAt       time.Time `json:"occurred_at" binding:"required"`
}
