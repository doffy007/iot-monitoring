package service

import (
	"context"
	"errors"
	"strings"

	"github.com/doffy007/iot-monitoring/internal/models"
	"github.com/doffy007/iot-monitoring/internal/repository"
)

type DeviceService interface {
	Create(ctx context.Context, req *models.DeviceCreateRequest) (*models.Device, error)
	GetByID(ctx context.Context, id uint64) (*models.Device, error)
	GetByDeviceID(ctx context.Context, deviceUUID string) (*models.Device, error)
	GetAll(ctx context.Context, page, limit int, search string) ([]*models.Device, int, error)
	Update(ctx context.Context, id uint64, req *models.DeviceUpdateRequest) error
	Delete(ctx context.Context, id uint64) error
}

type deviceService struct {
	repo repository.DeviceRepository
}

func NewDeviceService(repo repository.DeviceRepository) DeviceService {
	return &deviceService{
		repo: repo,
	}
}

func (s *deviceService) Create(ctx context.Context, req *models.DeviceCreateRequest) (*models.Device, error) {
	if req.Name == "" {
		return nil, errors.New("device name is required")
	}

	if req.Status != nil {
		status := strings.ToLower(*req.Status)
		req.Status = &status
		if !isValidStatus(*req.Status) {
			return nil, errors.New("invalid status: '" + *req.Status + "'. allowed status: 'active', 'pending', 'inactive', 'maintenance'")
		}
	}

	return s.repo.Create(req)
}

func (s *deviceService) GetByID(ctx context.Context, id uint64) (*models.Device, error) {
	return s.repo.GetByID(id)
}

func (s *deviceService) GetByDeviceID(ctx context.Context, deviceUUID string) (*models.Device, error) {
	if deviceUUID == "" {
		return nil, errors.New("device UUID is required")
	}
	return s.repo.GetByDeviceID(deviceUUID)
}

func (s *deviceService) GetAll(ctx context.Context, page, limit int, search string) ([]*models.Device, int, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	return s.repo.GetAll(page, limit, search)
}

func (s *deviceService) Update(ctx context.Context, id uint64, req *models.DeviceUpdateRequest) error {
	if req.Status != nil {
		status := strings.ToLower(*req.Status)
		req.Status = &status
		if !isValidStatus(*req.Status) {
			return errors.New("invalid status: '" + *req.Status + "'. allowed status: 'active', 'pending', 'inactive', 'maintenance'")
		}
	}

	return s.repo.Update(id, req)
}

func (s *deviceService) Delete(ctx context.Context, id uint64) error {
	return s.repo.Delete(id)
}

func isValidStatus(status string) bool {
	switch status {
	case "active", "pending", "inactive", "maintenance":
		return true
	default:
		return false
	}
}
