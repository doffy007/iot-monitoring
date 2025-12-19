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

type SensorRepository interface {
	Create(req *models.SensorCreateRequest) (*models.Sensor, error)
	GetByID(id uint64) (*models.Sensor, error)
	GetAll(page, limit int, deviceID *uint64, search string) ([]*models.Sensor, int, error)
	Update(id uint64, req *models.SensorUpdateRequest) error
	Delete(id uint64) error
}

type sensorRepository struct {
	db db.DBService
}

func NewSensorRepository(db db.DBService) SensorRepository {
	return &sensorRepository{db: db}
}

func (r *sensorRepository) Create(req *models.SensorCreateRequest) (*models.Sensor, error) {
	id, err := uid.NewID()
	if err != nil {
		return nil, err
	}

	sensorUUID, err := uid.NewUUID()
	if err != nil {
		return nil, err
	}

	status := "active"
	if req.Status != nil {
		status = *req.Status
	}

	typeVal := ""
	if req.Type != nil {
		typeVal = *req.Type
	}

	unitVal := ""
	if req.Unit != nil {
		unitVal = *req.Unit
	}

	descVal := ""
	if req.Description != nil {
		descVal = *req.Description
	}

	now := time.Now()

	sensor := &models.Sensor{
		ID:          id,
		SensorID:    sensorUUID,
		DeviceID:    req.DeviceID,
		Name:        req.Name,
		Type:        typeVal,
		Unit:        unitVal,
		Status:      status,
		Description: descVal,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := r.db.Commit(nil, func(tx pgx.Tx) error {
		_, err := tx.Exec(
			context.Background(),
			`INSERT INTO sensors (
				id, 
				sensor_id, 
				device_id, 
				name, 
				type, 
				unit, 
				status, 
				description
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			sensor.ID,
			sensor.SensorID,
			sensor.DeviceID,
			sensor.Name,
			sensor.Type,
			sensor.Unit,
			sensor.Status,
			sensor.Description,
		)
		return err
	}); err != nil {
		return nil, err
	}

	return sensor, nil
}

func (r *sensorRepository) GetByID(id uint64) (*models.Sensor, error) {
	sensor := &models.Sensor{}
	if err := r.db.QueryRow(
		`SELECT 
			id, 
			sensor_id, 
			device_id, 
			name, 
			type, 
			unit, 
			status, 
			description, 
			created_at, 
			updated_at, 
			deleted_at
		FROM sensors
		WHERE id = $1 AND deleted_at IS NULL`,
		id,
	).Scan(
		&sensor.ID,
		&sensor.SensorID,
		&sensor.DeviceID,
		&sensor.Name,
		&sensor.Type,
		&sensor.Unit,
		&sensor.Status,
		&sensor.Description,
		&sensor.CreatedAt,
		&sensor.UpdatedAt,
		&sensor.DeletedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		return nil, err
	}

	return sensor, nil
}

func (r *sensorRepository) GetAll(page, limit int, deviceID *uint64, search string) ([]*models.Sensor, int, error) {
	var sb strings.Builder
	args := []interface{}{}
	argIndex := 1

	sb.WriteString("SELECT COUNT(*) FROM sensors WHERE deleted_at IS NULL")

	if deviceID != nil {
		sb.WriteString(fmt.Sprintf(" AND device_id = $%d", argIndex))
		args = append(args, *deviceID)
		argIndex++
	}

	if search != "" {
		sb.WriteString(fmt.Sprintf(" AND (name ILIKE $%d OR type ILIKE $%d)", argIndex, argIndex))
		args = append(args, "%"+search+"%")
		argIndex++
	}

	var total int
	if err := r.db.QueryRow(sb.String(), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	sb.Reset()
	sb.WriteString(`SELECT 
		id, 
		sensor_id, 
		device_id, 
		name, 
		type, 
		unit, 
		status, 
		description, 
		created_at, 
		updated_at
	FROM sensors
	WHERE deleted_at IS NULL`)

	reusedIndex := 1
	if deviceID != nil {
		sb.WriteString(fmt.Sprintf(" AND device_id = $%d", reusedIndex))
		reusedIndex++
	}
	if search != "" {
		sb.WriteString(fmt.Sprintf(" AND (name ILIKE $%d OR type ILIKE $%d)", reusedIndex, reusedIndex))
		reusedIndex++
	}

	offset := (page - 1) * limit
	sb.WriteString(fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1))
	args = append(args, limit, offset)

	rows, err := r.db.Query(sb.String(), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	sensors := []*models.Sensor{}
	for rows.Next() {
		sensor := &models.Sensor{}
		if err := rows.Scan(
			&sensor.ID,
			&sensor.SensorID,
			&sensor.DeviceID,
			&sensor.Name,
			&sensor.Type,
			&sensor.Unit,
			&sensor.Status,
			&sensor.Description,
			&sensor.CreatedAt,
			&sensor.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		sensors = append(sensors, sensor)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return sensors, total, nil
}

func (r *sensorRepository) Update(id uint64, req *models.SensorUpdateRequest) error {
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

	if req.Unit != nil && *req.Unit != "" {
		setClauses = append(setClauses, fmt.Sprintf("unit = $%d", paramIndex))
		args = append(args, *req.Unit)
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
			`UPDATE sensors 
			SET `+setClause+`
			WHERE id = $`+fmt.Sprintf("%d", paramIndex)+` AND deleted_at IS NULL`,
			args...,
		)
		if err != nil {
			return err
		}

		if result.RowsAffected() == 0 {
			return errors.New("sensor not found or already deleted")
		}

		return nil
	})

	return err
}

func (r *sensorRepository) Delete(id uint64) error {
	return r.db.Commit(nil, func(tx pgx.Tx) error {
		result, err := tx.Exec(
			context.Background(),
			`UPDATE sensors 
			SET deleted_at = CURRENT_TIMESTAMP 
			WHERE id = $1 AND deleted_at IS NULL`,
			id,
		)
		if err != nil {
			return err
		}

		if result.RowsAffected() == 0 {
			return errors.New("sensor not found")
		}

		return nil
	})
}
