package models

import "time"

type SensorData struct {
	ID        uint64         `json:"id,string" db:"id"`
	SensorID  uint64         `json:"sensor_id,string" db:"sensor_id"`
	Value     float64        `json:"value" db:"value"`
	Timestamp time.Time      `json:"timestamp" db:"timestamp"`
	Status    string         `json:"status" db:"status"`
	ClientURL string         `json:"client_url" db:"client_url"`
	Metadata  map[string]any `json:"metadata,omitempty" db:"metadata"`
	CreatedAt time.Time      `json:"created_at" db:"created_at"`
}

type SensorDataCreateRequest struct {
	SensorID  uint64         `json:"sensor_id,string"`
	Value     float64        `json:"value"`
	Timestamp time.Time      `json:"timestamp"`
	ClientURL *string        `json:"client_url"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}
