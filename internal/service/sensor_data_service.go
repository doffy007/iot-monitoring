package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/doffy007/iot-monitoring/internal/models"
	"github.com/doffy007/iot-monitoring/internal/repository"
)

type SensorDataService interface {
	Create(ctx context.Context, req *models.SensorDataCreateRequest) (*models.SensorData, error)
	GetByID(ctx context.Context, id uint64) (*models.SensorData, error)
	GetBySensorID(ctx context.Context, sensorID uint64, page, limit int) ([]*models.SensorData, int, error)
	GetPendingData(ctx context.Context, limit int) ([]*models.SensorData, error)
	UpdateStatus(ctx context.Context, id uint64, status string) error
	Delete(ctx context.Context, id uint64) error
	DeleteOldData(ctx context.Context, olderThan time.Time) (uint64, error)
	GetStats(ctx context.Context) (map[string]int, error)
}

type sensorDataService struct {
	repo repository.SensorDataRepository
}

func NewSensorDataService(repo repository.SensorDataRepository) SensorDataService {
	return &sensorDataService{
		repo: repo,
	}
}

func (s *sensorDataService) Create(ctx context.Context, req *models.SensorDataCreateRequest) (*models.SensorData, error) {
	if req.SensorID == 0 {
		return nil, errors.New("sensor_id is required")
	}

	return s.repo.Create(req)
}

func (s *sensorDataService) GetByID(ctx context.Context, id uint64) (*models.SensorData, error) {
	return s.repo.GetByID(id)
}

func (s *sensorDataService) GetBySensorID(ctx context.Context, sensorID uint64, page, limit int) ([]*models.SensorData, int, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	return s.repo.GetBySensorID(sensorID, page, limit)
}

func (s *sensorDataService) GetPendingData(ctx context.Context, limit int) ([]*models.SensorData, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 1000 {
		limit = 1000
	}

	return s.repo.GetPendingData(limit)
}

func (s *sensorDataService) UpdateStatus(ctx context.Context, id uint64, status string) error {
	status = strings.ToLower(status)
	if !isValidDataStatus(status) {
		return errors.New("invalid satatus request")
	}

	return s.repo.UpdateStatus(id, status)
}

func (s *sensorDataService) Delete(ctx context.Context, id uint64) error {
	return s.repo.Delete(id)
}

func (s *sensorDataService) DeleteOldData(ctx context.Context, olderThan time.Time) (uint64, error) {
	if olderThan.IsZero() || olderThan.After(time.Now()) {
		return 0, errors.New("invalid time provided for deletion")
	}

	return s.repo.DeleteOldData(olderThan)
}

func (s *sensorDataService) GetStats(ctx context.Context) (map[string]int, error) {
	return s.repo.GetStats()
}

func isValidDataStatus(status string) bool {
	switch status {
	case "pending", "processed", "sent", "failed", "queued":
		return true
	default:
		return false
	}
}
