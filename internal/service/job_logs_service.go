package service

import (
	"context"

	"github.com/doffy007/iot-monitoring/internal/models"
	"github.com/doffy007/iot-monitoring/internal/repository"
)

type JobLogService interface {
	GetAll(ctx context.Context, filter *models.JobLogFilter) ([]*models.JobLog, int, error)
}

type jobLogService struct {
	repo repository.JobLogRepository
}

func NewJobLogService(repo repository.JobLogRepository) JobLogService {
	return &jobLogService{repo: repo}
}

func (s *jobLogService) GetAll(ctx context.Context, filter *models.JobLogFilter) ([]*models.JobLog, int, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	return s.repo.GetAll(filter)
}
