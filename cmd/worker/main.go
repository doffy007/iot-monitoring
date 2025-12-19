package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/doffy007/iot-monitoring/internal/config"
	db "github.com/doffy007/iot-monitoring/internal/database"
	"github.com/doffy007/iot-monitoring/internal/queue"
	"github.com/doffy007/iot-monitoring/internal/repository"
	"github.com/doffy007/iot-monitoring/internal/service"
	"github.com/doffy007/iot-monitoring/internal/worker"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	config.ConfigApps()
	cfg := config.GetConfig()

	log.Info().
		Str("app", cfg.App.Name).
		Str("version", cfg.App.Version).
		Str("env", cfg.App.Env).
		Msg("starting worker")

	dbService := db.Service
	queueService := queue.Service

	sensorDataRepo := repository.NewSensorDataRepository(dbService)
	jobLogRepo := repository.NewJobLogRepository(dbService)

	sensorDataService := service.NewSensorDataService(sensorDataRepo)

	senderWorker := worker.NewSenderWorker(queueService, sensorDataService, jobLogRepo)

	go func() {
		if err := senderWorker.Start(); err != nil {
			log.Fatal().Err(err).Msg("worker failed")
		}
	}()

	log.Info().Msg("worker started successfully")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down worker...")

	if err := senderWorker.Stop(); err != nil {
		log.Error().Err(err).Msg("error stopping worker")
	}

	log.Info().Msg("worker stopped")
}
