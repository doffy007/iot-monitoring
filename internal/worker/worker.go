package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/doffy007/iot-monitoring/internal/models"
	"github.com/doffy007/iot-monitoring/internal/queue"
	"github.com/doffy007/iot-monitoring/internal/repository"
	"github.com/doffy007/iot-monitoring/internal/service"
	"github.com/rs/zerolog/log"
)

type SenderWorker struct {
	queueService      *queue.RedisQueue
	sensorDataService service.SensorDataService
	jobLogRepo        repository.JobLogRepository
	httpClient        *http.Client
}

func NewSenderWorker(
	queueService *queue.RedisQueue,
	sensorDataService service.SensorDataService,
	jobLogRepo repository.JobLogRepository,
) *SenderWorker {
	return &SenderWorker{
		queueService:      queueService,
		sensorDataService: sensorDataService,
		jobLogRepo:        jobLogRepo,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (w *SenderWorker) Start() error {
	log.Info().Msg("starting sender worker...")
	return w.queueService.Consume(queue.SensorDataQueue, w.handleJob)
}

func (w *SenderWorker) handleJob(job *queue.Job) error {
	startTime := time.Now()
	jobIDStr := fmt.Sprintf("%d", job.ID)

	log.Info().
		Uint64("job_id", job.ID).
		Str("job_type", job.Type).
		Int("retry", job.RetryCount).
		Msg("handling job")

	sendDataJob, err := queue.ParseSendDataJob(job)
	if err != nil {
		duration := int(time.Since(startTime).Milliseconds())
		errMsg := fmt.Sprintf("failed to parse job payload: %v", err)

		w.logJob(jobIDStr, job.Type, "failed", &errMsg, &duration, map[string]any{
			"retry_count": job.RetryCount,
			"error":       err.Error(),
		})

		log.Error().
			Err(err).
			Uint64("job_id", job.ID).
			Msg("failed to parse job payload")
		return err
	}

	w.logJob(jobIDStr, job.Type, "processing", nil, nil, map[string]any{
		"sensor_data_id": fmt.Sprintf("%d", sendDataJob.SensorDataID),
		"sensor_id":      fmt.Sprintf("%d", sendDataJob.SensorID),
		"retry_count":    job.RetryCount,
		"client_url":     sendDataJob.ClientURL,
	})

	if err := w.sendToClient(sendDataJob); err != nil {
		duration := int(time.Since(startTime).Milliseconds())
		errMsg := fmt.Sprintf("failed to send data to client: %v", err)

		w.logJob(jobIDStr, job.Type, "failed", &errMsg, &duration, map[string]any{
			"sensor_data_id": fmt.Sprintf("%d", sendDataJob.SensorDataID),
			"sensor_id":      fmt.Sprintf("%d", sendDataJob.SensorID),
			"retry_count":    job.RetryCount,
			"client_url":     sendDataJob.ClientURL,
			"error":          err.Error(),
		})

		log.Error().
			Err(err).
			Uint64("job_id", job.ID).
			Uint64("sensor_data_id", sendDataJob.SensorDataID).
			Str("client_url", sendDataJob.ClientURL).
			Msg("failed to send data to client")

		ctx := context.Background()
		w.sensorDataService.UpdateStatus(ctx, sendDataJob.SensorDataID, "failed")

		return err
	}

	duration := int(time.Since(startTime).Milliseconds())
	successMsg := "data sent successfully"

	w.logJob(jobIDStr, job.Type, "completed", &successMsg, &duration, map[string]any{
		"sensor_data_id": fmt.Sprintf("%d", sendDataJob.SensorDataID),
		"sensor_id":      fmt.Sprintf("%d", sendDataJob.SensorID),
		"retry_count":    job.RetryCount,
		"client_url":     sendDataJob.ClientURL,
	})

	ctx := context.Background()
	if err := w.sensorDataService.UpdateStatus(ctx, sendDataJob.SensorDataID, "sent"); err != nil {
		log.Error().
			Err(err).
			Uint64("sensor_data_id", sendDataJob.SensorDataID).
			Msg("failed to update status to sent")
	}

	log.Info().
		Uint64("job_id", job.ID).
		Uint64("sensor_data_id", sendDataJob.SensorDataID).
		Msg("data sent successfully")

	return nil
}

func (w *SenderWorker) sendToClient(data *queue.SendDataJob) error {
	payload := map[string]any{
		"sensor_data_id": data.SensorDataID,
		"sensor_id":      data.SensorID,
		"value":          data.Value,
		"timestamp":      data.Timestamp.Format(time.RFC3339),
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		log.Error().
			Err(err).
			Uint64("sensor_data_id", data.SensorDataID).
			Msg("failed to marshal payload")
		return err
	}

	req, err := http.NewRequest("POST", data.ClientURL, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error().
			Err(err).
			Str("client_url", data.ClientURL).
			Msg("failed to create request")
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	log.Debug().
		Str("client_url", data.ClientURL).
		Uint64("sensor_data_id", data.SensorDataID).
		Msg("sending data to client")

	resp, err := w.httpClient.Do(req)
	if err != nil {
		log.Error().
			Err(err).
			Str("client_url", data.ClientURL).
			Msg("failed to send request")
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error().
			Err(err).
			Msg("failed to read response body")
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Error().
			Int("status_code", resp.StatusCode).
			Str("response_body", string(body)).
			Str("client_url", data.ClientURL).
			Msg("client returned error status")
		return errors.New("client returned error status")
	}

	log.Info().
		Int("status_code", resp.StatusCode).
		Str("client_url", data.ClientURL).
		Uint64("sensor_data_id", data.SensorDataID).
		Msg("data sent to client successfully")

	return nil
}

func (w *SenderWorker) Stop() error {
	log.Info().Msg("stopping sender worker...")
	return w.queueService.Close()
}

func (w *SenderWorker) logJob(jobID, jobType, status string, message *string, duration *int, metadata map[string]any) {
	jobLog := &models.JobLog{
		JobID:    jobID,
		JobType:  jobType,
		Status:   status,
		Message:  message,
		Duration: duration,
		Metadata: metadata,
	}

	if err := w.jobLogRepo.Create(jobLog); err != nil {
		log.Error().
			Err(err).
			Str("job_id", jobID).
			Str("status", status).
			Msg("failed to create job log")
	}
}
