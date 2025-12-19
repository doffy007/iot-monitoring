package models

import "time"

type Sensor struct {
	ID          uint64     `json:"id,string" db:"id"`
	SensorID    string     `json:"sensor_id" db:"sensor_id"`
	DeviceID    uint64     `json:"device_id,string" db:"device_id"`
	Name        string     `json:"name" db:"name"`
	Type        string     `json:"type" db:"type"`
	Unit        string     `json:"unit" db:"unit"`
	Status      string     `json:"status" db:"status"`
	Description string     `json:"description" db:"description"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

type SensorCreateRequest struct {
	DeviceID    uint64  `json:"device_id,string"`
	Name        string  `json:"name"`
	Type        *string `json:"type"`
	Unit        *string `json:"unit"`
	Status      *string `json:"status"`
	Description *string `json:"description"`
}

type SensorUpdateRequest struct {
	Name        *string `json:"name"`
	Type        *string `json:"type"`
	Unit        *string `json:"unit"`
	Status      *string `json:"status"`
	Description *string `json:"description"`
}
