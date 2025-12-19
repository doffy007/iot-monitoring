package repository

import (
	"context"
	"errors"
	"time"

	db "github.com/doffy007/iot-monitoring/internal/database"
	"github.com/doffy007/iot-monitoring/internal/models"
	"github.com/doffy007/iot-monitoring/internal/uid"
	"github.com/jackc/pgx/v5"
)

type SensorDataRepository interface {
	Create(req *models.SensorDataCreateRequest) (*models.SensorData, error)
	GetByID(id uint64) (*models.SensorData, error)
	GetBySensorID(sensorID uint64, page, limit int) ([]*models.SensorData, int, error)
	GetPendingData(limit int) ([]*models.SensorData, error)
	UpdateStatus(id uint64, status string) error
	Delete(id uint64) error
	DeleteOldData(olderThan time.Time) (uint64, error)
	CountByStatus(status string) (int, error)
	GetStats() (map[string]int, error)
}

type sensorDataRepository struct {
	db db.DBService
}

func NewSensorDataRepository(db db.DBService) SensorDataRepository {
	return &sensorDataRepository{db: db}
}

func (r *sensorDataRepository) Create(req *models.SensorDataCreateRequest) (*models.SensorData, error) {
	id, err := uid.NewID()
	if err != nil {
		return nil, err
	}

	timestamp := req.Timestamp
	if timestamp.IsZero() {
		timestamp = time.Now()
	}

	sensorData := &models.SensorData{
		ID:        id,
		SensorID:  req.SensorID,
		Value:     req.Value,
		Timestamp: timestamp,
		Status:    "pending",
		ClientURL: *req.ClientURL,
		Metadata:  req.Metadata,
		CreatedAt: time.Now(),
	}

	if err := r.db.Commit(nil, func(tx pgx.Tx) error {
		_, err := tx.Exec(
			context.Background(),
			`INSERT INTO sensor_data (
				id, 
				sensor_id, 
				value, 
				timestamp, 
				status, 
				client_url, 
				metadata
			) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			sensorData.ID,
			sensorData.SensorID,
			sensorData.Value,
			sensorData.Timestamp,
			sensorData.Status,
			sensorData.ClientURL,
			sensorData.Metadata,
		)
		return err
	}); err != nil {
		return nil, err
	}

	return sensorData, nil
}

func (r *sensorDataRepository) GetByID(id uint64) (*models.SensorData, error) {
	sensorData := &models.SensorData{}
	if err := r.db.QueryRow(
		`SELECT 
			id, 
			sensor_id, 
			value, 
			timestamp, 
			status, 
			client_url, 
			metadata, 
			created_at
		FROM sensor_data
		WHERE id = $1`,
		id,
	).Scan(
		&sensorData.ID,
		&sensorData.SensorID,
		&sensorData.Value,
		&sensorData.Timestamp,
		&sensorData.Status,
		&sensorData.ClientURL,
		&sensorData.Metadata,
		&sensorData.CreatedAt,
	); err != nil {
		return nil, err
	}

	return sensorData, nil
}

func (r *sensorDataRepository) GetBySensorID(sensorID uint64, page, limit int) ([]*models.SensorData, int, error) {
	var total int
	if err := r.db.QueryRow(
		`SELECT COUNT(*) FROM sensor_data WHERE sensor_id = $1`,
		sensorID,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	rows, err := r.db.Query(
		`SELECT 
			id, 
			sensor_id, 
			value, 
			timestamp, 
			status, 
			client_url, 
			metadata, 
			created_at
		FROM sensor_data
		WHERE sensor_id = $1
		ORDER BY timestamp DESC
		LIMIT $2 OFFSET $3`,
		sensorID,
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	dataList := []*models.SensorData{}
	for rows.Next() {
		data := &models.SensorData{}
		if err := rows.Scan(
			&data.ID,
			&data.SensorID,
			&data.Value,
			&data.Timestamp,
			&data.Status,
			&data.ClientURL,
			&data.Metadata,
			&data.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		dataList = append(dataList, data)
	}

	return dataList, total, rows.Err()
}

func (r *sensorDataRepository) GetPendingData(limit int) ([]*models.SensorData, error) {
	rows, err := r.db.Query(
		`SELECT 
			id, 
			sensor_id, 
			value, 
			timestamp, 
			status, 
			client_url, 
			metadata, 
			created_at
		FROM sensor_data
		WHERE status = 'pending'
		ORDER BY created_at ASC
		LIMIT $1`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	dataList := []*models.SensorData{}
	for rows.Next() {
		data := &models.SensorData{}
		if err := rows.Scan(
			&data.ID,
			&data.SensorID,
			&data.Value,
			&data.Timestamp,
			&data.Status,
			&data.ClientURL,
			&data.Metadata,
			&data.CreatedAt,
		); err != nil {
			return nil, err
		}
		dataList = append(dataList, data)
	}

	return dataList, rows.Err()
}

func (r *sensorDataRepository) UpdateStatus(id uint64, status string) error {
	return r.db.Commit(nil, func(tx pgx.Tx) error {
		result, err := tx.Exec(
			context.Background(),
			`UPDATE sensor_data
			SET status = $1
			WHERE id = $2`,
			status,
			id,
		)
		if err != nil {
			return err
		}

		if result.RowsAffected() == 0 {
			return errors.New("sensor data not found")
		}

		return nil
	})
}

func (r *sensorDataRepository) Delete(id uint64) error {
	return r.db.Commit(nil, func(tx pgx.Tx) error {
		result, err := tx.Exec(
			context.Background(),
			`DELETE FROM sensor_data WHERE id = $1`,
			id,
		)
		if err != nil {
			return err
		}

		if result.RowsAffected() == 0 {
			return errors.New("sensor data not found")
		}

		return nil
	})
}

func (r *sensorDataRepository) DeleteOldData(olderThan time.Time) (uint64, error) {
	var rowsDeleted uint64

	if err := r.db.Commit(nil, func(tx pgx.Tx) error {
		result, err := tx.Exec(
			context.Background(),
			`DELETE FROM sensor_data WHERE created_at < $1`,
			olderThan,
		)
		if err != nil {
			return err
		}

		rowsDeleted = uint64(result.RowsAffected())
		return nil
	}); err != nil {
		return 0, err
	}

	return rowsDeleted, nil
}

func (r *sensorDataRepository) CountByStatus(status string) (int, error) {
	var count int
	if err := r.db.QueryRow(
		`SELECT COUNT(*) FROM sensor_data WHERE status = $1`,
		status,
	).Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}

func (r *sensorDataRepository) GetStats() (map[string]int, error) {
	rows, err := r.db.Query(
		`SELECT 
			status,
			COUNT(*) as count
		FROM sensor_data
		GROUP BY status`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make(map[string]int)
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		stats[status] = count
	}

	return stats, rows.Err()
}
