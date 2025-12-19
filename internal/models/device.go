package models

import "time"

type Device struct {
	ID          uint64     `json:"id,string" db:"id"`
	DeviceID    string     `json:"device_id" db:"device_id"`
	Name        string     `json:"name" db:"name"`
	Type        string     `json:"type" db:"type"`
	Location    string     `json:"location" db:"location"`
	Status      string     `json:"status" db:"status"`
	Description string     `json:"description" db:"description"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

type DeviceCreateRequest struct {
	Name        string  `json:"name"`
	Type        *string `json:"type"`
	Location    *string `json:"location"`
	Status      *string `json:"status"`
	Description *string `json:"description"`
}

type DeviceUpdateRequest struct {
	Name        *string `json:"name"`
	Type        *string `json:"type"`
	Location    *string `json:"location"`
	Status      *string `json:"status"`
	Description *string `json:"description"`
}
