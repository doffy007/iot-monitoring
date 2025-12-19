package models

import "time"

type JobLog struct {
	ID        uint64         `json:"id,string" db:"id"`
	JobID     string         `json:"job_id" db:"job_id"`
	JobType   string         `json:"job_type" db:"job_type"`
	Status    string         `json:"status" db:"status"`
	Message   *string        `json:"message,omitempty" db:"message"`
	Duration  *int           `json:"duration_ms,omitempty" db:"duration_ms"`
	Metadata  map[string]any `json:"metadata,omitempty" db:"metadata"`
	CreatedAt time.Time      `json:"created_at" db:"created_at"`
}

type JobLogFilter struct {
	JobID     *string
	Status    *string
	StartDate *time.Time
	EndDate   *time.Time
	Page      int
	Limit     int
}
