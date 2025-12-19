package queue

import (
	"errors"
	"strconv"
	"time"

	"github.com/doffy007/iot-monitoring/internal/uid"
	"github.com/rs/zerolog/log"
)

type SendDataJob struct {
	SensorDataID uint64    `json:"sensor_data_id,string"`
	SensorID     uint64    `json:"sensor_id,string"`
	Value        float64   `json:"value"`
	Timestamp    time.Time `json:"timestamp"`
	ClientURL    string    `json:"client_url"`
}

func NewSendDataJob(sensorDataID, sensorID uint64, value float64, timestamp time.Time, clientURL string) (*Job, error) {
	id, err := uid.NewID()
	if err != nil {
		log.Error().Err(err).Msg("failed to generate job ID")
		return nil, err
	}

	job := &Job{
		ID:   id,
		Type: "send_data",
		Payload: map[string]any{
			"sensor_data_id": strconv.FormatUint(sensorDataID, 10),
			"sensor_id":      strconv.FormatUint(sensorID, 10),
			"value":          value,
			"timestamp":      timestamp.Format(time.RFC3339),
			"client_url":     clientURL,
		},
		RetryCount: 0,
		MaxRetries: MaxRetries,
		CreatedAt:  time.Now(),
	}

	log.Debug().
		Uint64("job_id", job.ID).
		Str("job_type", job.Type).
		Uint64("sensor_data_id", sensorDataID).
		Uint64("sensor_id", sensorID).
		Msg("job created")

	return job, nil
}

func ParseSendDataJob(job *Job) (*SendDataJob, error) {
	payload := job.Payload

	sensorDataIDStr, ok := payload["sensor_data_id"].(string)
	if !ok {
		log.Error().
			Uint64("job_id", job.ID).
			Interface("payload", payload).
			Msg("invalid sensor_data_id type")
		return nil, errors.New("invalid sensor_data_id")
	}

	sensorDataID, err := strconv.ParseUint(sensorDataIDStr, 10, 64)
	if err != nil {
		log.Error().
			Err(err).
			Uint64("job_id", job.ID).
			Str("sensor_data_id", sensorDataIDStr).
			Msg("failed to parse sensor_data_id")
		return nil, errors.New("failed to parse sensor_data_id")
	}

	sensorIDStr, ok := payload["sensor_id"].(string)
	if !ok {
		log.Error().
			Uint64("job_id", job.ID).
			Interface("payload", payload).
			Msg("invalid sensor_id type")
		return nil, errors.New("invalid sensor_id")
	}

	sensorID, err := strconv.ParseUint(sensorIDStr, 10, 64)
	if err != nil {
		log.Error().
			Err(err).
			Uint64("job_id", job.ID).
			Str("sensor_id", sensorIDStr).
			Msg("failed to parse sensor_id")
		return nil, errors.New("failed to parse sensor_id")
	}

	value, ok := payload["value"].(float64)
	if !ok {
		log.Error().
			Uint64("job_id", job.ID).
			Interface("payload", payload).
			Msg("invalid value type")
		return nil, errors.New("invalid value")
	}

	clientURL, ok := payload["client_url"].(string)
	if !ok {
		log.Error().
			Uint64("job_id", job.ID).
			Interface("payload", payload).
			Msg("invalid client_url type")
		return nil, errors.New("invalid client_url")
	}

	timestampStr, ok := payload["timestamp"].(string)
	if !ok {
		log.Error().
			Uint64("job_id", job.ID).
			Interface("payload", payload).
			Msg("invalid timestamp type")
		return nil, errors.New("invalid timestamp")
	}

	timestamp, err := time.Parse(time.RFC3339, timestampStr)
	if err != nil {
		log.Error().
			Err(err).
			Uint64("job_id", job.ID).
			Str("timestamp", timestampStr).
			Msg("failed to parse timestamp")
		return nil, errors.New("failed to parse timestamp")
	}

	sendDataJob := &SendDataJob{
		SensorDataID: sensorDataID,
		SensorID:     sensorID,
		Value:        value,
		Timestamp:    timestamp,
		ClientURL:    clientURL,
	}

	log.Debug().
		Uint64("job_id", job.ID).
		Str("job_type", job.Type).
		Uint64("sensor_data_id", sendDataJob.SensorDataID).
		Uint64("sensor_id", sendDataJob.SensorID).
		Msg("job parsed successfully")

	return sendDataJob, nil
}
