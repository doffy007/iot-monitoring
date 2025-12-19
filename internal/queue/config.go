package queue

import (
	"context"
	"fmt"
	"os"

	"github.com/doffy007/iot-monitoring/internal/config"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type queueConfig struct {
	RedisHost     string
	RedisPort     int
	RedisPassword string
	RedisDB       int
	RedisURL      string
}

var cfg queueConfig
var Service *RedisQueue

func init() {
	config.ConfigApps()
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg = queueConfig{
		RedisHost:     config.AppConfig.Redis.Host,
		RedisPort:     config.AppConfig.Redis.Port,
		RedisPassword: config.AppConfig.Redis.Password,
		RedisDB:       config.AppConfig.Redis.DB,
		RedisURL:      buildRedisURL(),
	}

	log.Info().
		Interface("config", cfg).
		Msg("initialize redis queue")

	var err error
	Service, err = New()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to initialize redis queue")
	}
}

func buildRedisURL() string {
	if config.AppConfig.Redis.Password != "" {
		return fmt.Sprintf("redis://:%s@%s:%d/%d",
			config.AppConfig.Redis.Password,
			config.AppConfig.Redis.Host,
			config.AppConfig.Redis.Port,
			config.AppConfig.Redis.DB,
		)
	}

	return fmt.Sprintf("redis://%s:%d/%d",
		config.AppConfig.Redis.Host,
		config.AppConfig.Redis.Port,
		config.AppConfig.Redis.DB,
	)
}

func New() (*RedisQueue, error) {
	opt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(opt)
	ctx := context.Background()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	log.Info().
		Str("host", cfg.RedisHost).
		Int("port", cfg.RedisPort).
		Int("db", cfg.RedisDB).
		Msg("Redis connected successfully")

	return &RedisQueue{
		client: client,
		ctx:    ctx,
	}, nil
}
