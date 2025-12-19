package service

import (
	"context"
	"errors"
	"strings"

	"github.com/doffy007/iot-monitoring/internal/models"
	"github.com/doffy007/iot-monitoring/internal/repository"
)

type SensorService interface {
	Create(ctx context.Context, req *models.SensorCreateRequest) (*models.Sensor, error)
	GetByID(ctx context.Context, id uint64) (*models.Sensor, error)
	GetAll(ctx context.Context, page, limit int, deviceID *uint64, search string) ([]*models.Sensor, int, error)
	Update(ctx context.Context, id uint64, req *models.SensorUpdateRequest) error
	Delete(ctx context.Context, id uint64) error
}

type sensorService struct {
	repo repository.SensorRepository
}

func NewSensorService(repo repository.SensorRepository) SensorService {
	return &sensorService{
		repo: repo,
	}
}

func (s *sensorService) Create(ctx context.Context, req *models.SensorCreateRequest) (*models.Sensor, error) {
	if req.DeviceID == 0 {
		return nil, errors.New("device_id is required")
	}
	if req.Name == "" {
		return nil, errors.New("sensor name is required")
	}
	if req.Type == nil {
		return nil, errors.New("sensor type is required")
	}

	if req.Status != nil {
		status := strings.ToLower(*req.Status)
		req.Status = &status
		if !isValidSensorStatus(*req.Status) {
			return nil, errors.New("invalid status: '" + *req.Status + "'. allowed status: 'active', 'inactive', 'calibrating', 'error'")
		}
	}

	return s.repo.Create(req)
}

func (s *sensorService) GetByID(ctx context.Context, id uint64) (*models.Sensor, error) {
	return s.repo.GetByID(id)
}

func (s *sensorService) GetAll(ctx context.Context, page, limit int, deviceID *uint64, search string) ([]*models.Sensor, int, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	return s.repo.GetAll(page, limit, deviceID, search)
}

func (s *sensorService) Update(ctx context.Context, id uint64, req *models.SensorUpdateRequest) error {
	if req.Status != nil {
		status := strings.ToLower(*req.Status)
		req.Status = &status
		if !isValidSensorStatus(*req.Status) {
			return errors.New("invalid status: '" + *req.Status + "'. allowed status: 'active', 'inactive', 'calibrating', 'error'")
		}
	}
	return s.repo.Update(id, req)
}

func (s *sensorService) Delete(ctx context.Context, id uint64) error {
	return s.repo.Delete(id)
}

func isValidSensorStatus(status string) bool {
	switch status {
	case "active", "inactive", "calibrating", "error":
		return true
	default:
		return false
	}
}
