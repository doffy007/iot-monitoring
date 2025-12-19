package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	db "github.com/doffy007/iot-monitoring/internal/database"
	"github.com/doffy007/iot-monitoring/internal/models"
	"github.com/doffy007/iot-monitoring/internal/uid"
	"github.com/jackc/pgx/v5"
)

type JobLogRepository interface {
	Create(log *models.JobLog) error
	GetAll(filter *models.JobLogFilter) ([]*models.JobLog, int, error)
}

type jobLogRepository struct {
	db db.DBService
}

func NewJobLogRepository(db db.DBService) JobLogRepository {
	return &jobLogRepository{db: db}
}

func (r *jobLogRepository) Create(log *models.JobLog) error {
	if log.ID == 0 {
		id, err := uid.NewID()
		if err != nil {
			return err
		}
		log.ID = id
	}

	if log.CreatedAt.IsZero() {
		log.CreatedAt = time.Now()
	}

	return r.db.Commit(nil, func(tx pgx.Tx) error {
		_, err := tx.Exec(
			context.Background(),
			`INSERT INTO job_logs (
				id, 
				job_id, 
				job_type, 
				status, 
				message, 
				duration_ms, 
				metadata, 
				created_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			log.ID,
			log.JobID,
			log.JobType,
			log.Status,
			log.Message,
			log.Duration,
			log.Metadata,
			log.CreatedAt,
		)
		return err
	})
}

func (r *jobLogRepository) GetAll(filter *models.JobLogFilter) ([]*models.JobLog, int, error) {
	var sb strings.Builder
	args := []interface{}{}
	argIndex := 1

	sb.WriteString("SELECT COUNT(*) FROM job_logs WHERE 1=1")

	if filter.JobID != nil {
		sb.WriteString(fmt.Sprintf(" AND job_id = $%d", argIndex))
		args = append(args, *filter.JobID)
		argIndex++
	}

	if filter.Status != nil {
		sb.WriteString(fmt.Sprintf(" AND status = $%d", argIndex))
		args = append(args, *filter.Status)
		argIndex++
	}

	if filter.StartDate != nil {
		sb.WriteString(fmt.Sprintf(" AND created_at >= $%d", argIndex))
		args = append(args, *filter.StartDate)
		argIndex++
	}

	if filter.EndDate != nil {
		sb.WriteString(fmt.Sprintf(" AND created_at <= $%d", argIndex))
		args = append(args, *filter.EndDate)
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
		job_id, 
		job_type, 
		status, 
		message, 
		duration_ms, 
		metadata, 
		created_at
	FROM job_logs
	WHERE 1=1`)

	if filter.JobID != nil {
		sb.WriteString(" AND job_id = $1")
	}

	if filter.Status != nil {
		if filter.JobID != nil {
			sb.WriteString(" AND status = $2")
		} else {
			sb.WriteString(" AND status = $1")
		}
	}

	if filter.StartDate != nil {
		paramIdx := 1
		if filter.JobID != nil {
			paramIdx++
		}
		if filter.Status != nil {
			paramIdx++
		}
		sb.WriteString(fmt.Sprintf(" AND created_at >= $%d", paramIdx))
	}

	if filter.EndDate != nil {
		paramIdx := 1
		if filter.JobID != nil {
			paramIdx++
		}
		if filter.Status != nil {
			paramIdx++
		}
		if filter.StartDate != nil {
			paramIdx++
		}
		sb.WriteString(fmt.Sprintf(" AND created_at <= $%d", paramIdx))
	}

	offset := (filter.Page - 1) * filter.Limit
	sb.WriteString(fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1))
	args = append(args, filter.Limit, offset)

	rows, err := r.db.Query(sb.String(), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	logs := []*models.JobLog{}
	for rows.Next() {
		log := &models.JobLog{}
		if err := rows.Scan(
			&log.ID,
			&log.JobID,
			&log.JobType,
			&log.Status,
			&log.Message,
			&log.Duration,
			&log.Metadata,
			&log.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		logs = append(logs, log)
	}

	return logs, total, rows.Err()
}
