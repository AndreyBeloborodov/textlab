package training

import "time"

type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
)

type Training struct {
	ID          int        `json:"id"`
	ModelID     int        `json:"model_id"`
	InputBytes  int64      `json:"input_bytes"`
	Status      Status     `json:"status"`
	Error       string     `json:"error,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type TrainingSummary struct {
	ModelID         int   `json:"model_id"`
	TotalInputBytes int64 `json:"total_input_bytes"`
}
