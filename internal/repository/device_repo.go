package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	db "github.com/doffy007/iot-monitoring/internal/database"
	"github.com/doffy007/iot-monitoring/internal/models"
	"github.com/doffy007/iot-monitoring/internal/uid"
	"github.com/jackc/pgx/v5"
)

type DeviceRepository interface {
	Create(req *models.DeviceCreateRequest) (*models.Device, error)
	GetByID(id uint64) (*models.Device, error)
	GetByDeviceID(deviceID string) (*models.Device, error)
	GetAll(page, limit int, search string) ([]*models.Device, int, error)
	Update(id uint64, req *models.DeviceUpdateRequest) error
	Delete(id uint64) error
	Exists(id uint64) (bool, error)
	CountByStatus(status string) (int, error)
}

type deviceRepository struct {
	db db.DBService
}

func NewDeviceRepository(db db.DBService) DeviceRepository {
	return &deviceRepository{db: db}
}

func (r *deviceRepository) Create(req *models.DeviceCreateRequest) (*models.Device, error) {
	id, err := uid.NewID()
	if err != nil {
		return nil, err
	}

	deviceUUID, err := uid.NewUUID()
	if err != nil {
		return nil, err
	}

	status := req.Status
	if status == nil {
		activeStatus := "active"
		status = &activeStatus
	}

	device := &models.Device{
		ID:          id,
		DeviceID:    deviceUUID,
		Name:        req.Name,
		Type:        *req.Type,
		Location:    *req.Location,
		Status:      *status,
		Description: *req.Description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err = r.db.Commit(nil, func(tx pgx.Tx) error {
		_, err := tx.Exec(
			context.Background(),
			`INSERT INTO devices (
				id,
				device_id,
				name,
				type,
				location,
				status,
				description
			) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			device.ID,
			device.DeviceID,
			device.Name,
			device.Type,
			device.Location,
			device.Status,
			device.Description,
		)
		return err
	}); err != nil {
		return nil, err
	}

	return device, nil
}

func (r *deviceRepository) GetByID(id uint64) (*models.Device, error) {
	device := &models.Device{}
	if err := r.db.QueryRow(
		`SELECT 
			id, 
			device_id, 
			name, 
			type, 
			location, 
			status, 
			description,
			created_at, 
			updated_at, 
			deleted_at
		FROM devices
		WHERE id = $1 AND deleted_at IS NULL`,
		id,
	).Scan(
		&device.ID,
		&device.DeviceID,
		&device.Name,
		&device.Type,
		&device.Location,
		&device.Status,
		&device.Description,
		&device.CreatedAt,
		&device.UpdatedAt,
		&device.DeletedAt,
	); err != nil {
		return nil, err
	}

	return device, nil
}

func (r *deviceRepository) GetByDeviceID(deviceID string) (*models.Device, error) {
	device := &models.Device{}
	if err := r.db.QueryRow(
		`SELECT 
			id, 
			device_id, 
			name, 
			type, 
			location, 
			status, 
			description,
			created_at, 
			updated_at, 
			deleted_at
		FROM devices
		WHERE device_id = $1 AND deleted_at IS NULL`,
		deviceID,
	).Scan(
		&device.ID,
		&device.DeviceID,
		&device.Name,
		&device.Type,
		&device.Location,
		&device.Status,
		&device.Description,
		&device.CreatedAt,
		&device.UpdatedAt,
		&device.DeletedAt,
	); err != nil {
		return nil, err
	}

	return device, nil
}

func (r *deviceRepository) GetAll(page, limit int, search string) ([]*models.Device, int, error) {
	var sb strings.Builder
	args := []interface{}{}
	argIndex := 1

	sb.WriteString("SELECT COUNT(*) FROM devices WHERE deleted_at IS NULL")
	if search != "" {
		sb.WriteString(fmt.Sprintf(" AND (name ILIKE $%d OR location ILIKE $%d)", argIndex, argIndex))
		args = append(args, "%"+search+"%")
		argIndex++
	}
	countQuery := sb.String()

	var total int
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	sb.Reset()
	sb.WriteString(`SELECT 
		id, 
		device_id, 
		name, 
		type, 
		location, 
		status, 
		description,
		created_at, 
		updated_at
	FROM devices
	WHERE deleted_at IS NULL`)

	if search != "" {
		sb.WriteString(fmt.Sprintf(" AND (name ILIKE $1 OR location ILIKE $1)"))
	}

	offset := (page - 1) * limit
	sb.WriteString(fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1))
	args = append(args, limit, offset)

	rows, err := r.db.Query(sb.String(), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	devices := []*models.Device{}
	for rows.Next() {
		device := &models.Device{}
		err := rows.Scan(
			&device.ID,
			&device.DeviceID,
			&device.Name,
			&device.Type,
			&device.Location,
			&device.Status,
			&device.Description,
			&device.CreatedAt,
			&device.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		devices = append(devices, device)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return devices, total, nil
}

func (r *deviceRepository) Update(id uint64, req *models.DeviceUpdateRequest) error {
	setClauses := []string{}
	args := []any{}
	paramIndex := 1

	if req.Name != nil && *req.Name != "" {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", paramIndex))
		args = append(args, *req.Name)
		paramIndex++
	}

	if req.Type != nil && *req.Type != "" {
		setClauses = append(setClauses, fmt.Sprintf("type = $%d", paramIndex))
		args = append(args, *req.Type)
		paramIndex++
	}

	if req.Location != nil && *req.Location != "" {
		setClauses = append(setClauses, fmt.Sprintf("location = $%d", paramIndex))
		args = append(args, *req.Location)
		paramIndex++
	}

	if req.Status != nil && *req.Status != "" {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", paramIndex))
		args = append(args, *req.Status)
		paramIndex++
	}

	if req.Description != nil && *req.Description != "" {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", paramIndex))
		args = append(args, *req.Description)
		paramIndex++
	}

	if len(setClauses) == 0 {
		return nil
	}

	setClauses = append(setClauses, fmt.Sprintf("updated_at = $%d", paramIndex))
	args = append(args, time.Now())
	paramIndex++

	args = append(args, id)

	setClause := strings.Join(setClauses, ", ")

	err := r.db.Commit(nil, func(tx pgx.Tx) error {
		result, err := tx.Exec(
			context.Background(),
			`UPDATE devices 
			SET `+setClause+`
			WHERE id = $`+fmt.Sprintf("%d", paramIndex)+` AND deleted_at IS NULL`,
			args...,
		)
		if err != nil {
			return err
		}

		if result.RowsAffected() == 0 {
			return errors.New("device not found or already deleted")
		}

		return nil
	})

	return err
}

func (r *deviceRepository) Delete(id uint64) error {
	err := r.db.Commit(nil, func(tx pgx.Tx) error {
		result, err := tx.Exec(
			context.Background(),
			`UPDATE devices 
			SET deleted_at = CURRENT_TIMESTAMP 
			WHERE id = $1 AND deleted_at IS NULL`,
			id,
		)
		if err != nil {
			return err
		}

		if result.RowsAffected() == 0 {
			return errors.New("device not found or already deleted")
		}

		return nil
	})

	return err
}

func (r *deviceRepository) Exists(id uint64) (bool, error) {
	var exists bool
	if err := r.db.QueryRow(
		`SELECT EXISTS(
			SELECT 1 
			FROM devices 
			WHERE id = $1 AND deleted_at IS NULL
		)`,
		id,
	).Scan(&exists); err != nil {
		return false, err
	}

	return exists, nil
}

func (r *deviceRepository) CountByStatus(status string) (int, error) {
	var count int
	if err := r.db.QueryRow(
		`SELECT COUNT(*) 
		FROM devices 
		WHERE status = $1 AND deleted_at IS NULL`,
		status,
	).Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}
