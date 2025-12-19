package queue

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

const (
	SensorDataQueue = "sensor_data_queue"
	DeadLetterQueue = "sensor_data_dlq"

	MaxRetries   = 3
	InitialDelay = 5 * time.Second
)

type RedisQueue struct {
	client *redis.Client
	ctx    context.Context
}

type Job struct {
	ID          uint64         `json:"id,string"`
	Type        string         `json:"type"`
	Payload     map[string]any `json:"payload"`
	RetryCount  int            `json:"retry_count"`
	MaxRetries  int            `json:"max_retries"`
	CreatedAt   time.Time      `json:"created_at"`
	LastAttempt time.Time      `json:"last_attempt,omitempty"`
}

func (q *RedisQueue) Publish(queueName string, job *Job) error {
	if job.MaxRetries == 0 {
		job.MaxRetries = MaxRetries
	}
	if job.CreatedAt.IsZero() {
		job.CreatedAt = time.Now()
	}

	data, err := json.Marshal(job)
	if err != nil {
		log.Error().Err(err).Uint64("job_id", job.ID).Msg("failed to marshal job")
		return errors.New("failed to marshal job")
	}

	err = q.client.LPush(q.ctx, queueName, data).Err()
	if err != nil {
		log.Error().Err(err).Str("queue", queueName).Uint64("job_id", job.ID).Msg("failed to push to queue")
		return errors.New("failed to push to queue")
	}

	log.Info().
		Str("queue", queueName).
		Uint64("job_id", job.ID).
		Str("job_type", job.Type).
		Msg("job published to queue")

	return nil
}

func (q *RedisQueue) Consume(queueName string, handler func(*Job) error) error {
	log.Info().Str("queue", queueName).Msg("starting consumer...")

	for {
		result, err := q.client.BRPop(q.ctx, 0, queueName).Result()
		if err != nil {
			log.Error().Err(err).Msg("error consuming from queue")
			time.Sleep(1 * time.Second)
			continue
		}

		message := result[1]

		var job Job
		if err := json.Unmarshal([]byte(message), &job); err != nil {
			log.Error().Err(err).Str("message", message).Msg("failed to unmarshal job")
			continue
		}

		log.Info().
			Str("queue", queueName).
			Uint64("job_id", job.ID).
			Int("retry", job.RetryCount).
			Msg("processing job...")

		job.LastAttempt = time.Now()

		if err := handler(&job); err != nil {
			log.Error().
				Err(err).
				Uint64("job_id", job.ID).
				Int("retry", job.RetryCount).
				Msg("job failed")

			if job.RetryCount < job.MaxRetries {
				job.RetryCount++

				delay := InitialDelay * time.Duration(1<<(job.RetryCount-1))

				log.Info().
					Uint64("job_id", job.ID).
					Int("retry", job.RetryCount).
					Dur("delay", delay).
					Msg("scheduling retry")

				go func(j Job, d time.Duration) {
					time.Sleep(d)
					q.Publish(queueName, &j)
				}(job, delay)
			} else {
				log.Warn().
					Uint64("job_id", job.ID).
					Int("retries", job.RetryCount).
					Msg("max retries exceeded, moving to DLQ")

				q.Publish(DeadLetterQueue, &job)
			}
		} else {
			log.Info().
				Uint64("job_id", job.ID).
				Msg("job processed successfully")
		}
	}
}

func (q *RedisQueue) GetQueueSize(queueName string) (uint64, error) {
	size, err := q.client.LLen(q.ctx, queueName).Result()
	if err != nil {
		log.Error().Err(err).Str("queue", queueName).Msg("failed to get queue size")
		return 0, errors.New("failed to get queue size")
	}
	return uint64(size), nil
}

func (q *RedisQueue) GetAllQueues() (map[string]uint64, error) {
	queues := map[string]uint64{}

	queueNames := []string{SensorDataQueue, DeadLetterQueue}

	for _, name := range queueNames {
		size, err := q.GetQueueSize(name)
		if err != nil {
			return nil, err
		}
		queues[name] = size
	}

	return queues, nil
}

func (q *RedisQueue) ClearQueue(queueName string) error {
	err := q.client.Del(q.ctx, queueName).Err()
	if err != nil {
		log.Error().Err(err).Str("queue", queueName).Msg("failed to clear queue")
		return errors.New("failed to clear queue")
	}

	log.Info().Str("queue", queueName).Msg("queue cleared")
	return nil
}

func (q *RedisQueue) Peek(queueName string) (*Job, error) {
	result, err := q.client.LRange(q.ctx, queueName, -1, -1).Result()
	if err != nil {
		log.Error().Err(err).Str("queue", queueName).Msg("failed to peek queue")
		return nil, errors.New("failed to peek queue")
	}

	if len(result) == 0 {
		return nil, errors.New("queue is empty")
	}

	var job Job
	if err := json.Unmarshal([]byte(result[0]), &job); err != nil {
		log.Error().Err(err).Str("queue", queueName).Msg("failed to unmarshal job")
		return nil, errors.New("failed to unmarshal job")
	}

	return &job, nil
}

func (q *RedisQueue) Close() error {
	log.Info().Msg("closing redis connection...")
	return q.client.Close()
}

func (q *RedisQueue) Ping() error {
	return q.client.Ping(q.ctx).Err()
}
