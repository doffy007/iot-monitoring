package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/doffy007/iot-monitoring/internal/config"
	db "github.com/doffy007/iot-monitoring/internal/database"
	"github.com/doffy007/iot-monitoring/internal/handler"
	"github.com/doffy007/iot-monitoring/internal/repository"
	"github.com/doffy007/iot-monitoring/internal/router"
	"github.com/doffy007/iot-monitoring/internal/service"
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
		Msg("starting application")

	dbService := db.Service

	// Initialize repositories
	deviceRepo := repository.NewDeviceRepository(dbService)
	sensorRepo := repository.NewSensorRepository(dbService)
	sensorDataRepo := repository.NewSensorDataRepository(dbService)
	jobLogsRepo := repository.NewJobLogRepository(dbService)

	// Initialize services
	deviceService := service.NewDeviceService(deviceRepo)
	sensorService := service.NewSensorService(sensorRepo)
	sensorDataService := service.NewSensorDataService(sensorDataRepo)
	jobLogsService := service.NewJobLogService(jobLogsRepo)

	// Initialize handlers
	deviceHandler := handler.NewDeviceHandler(deviceService)
	sensorHandler := handler.NewSensorHandler(sensorService)
	sensorDataHandler := handler.NewSensorDataHandler(sensorDataService)
	jobLogsHandler := handler.NewJobLogHandler(jobLogsService)

	// Setup router
	r := router.NewRouter(deviceHandler, sensorHandler, sensorDataHandler, jobLogsHandler)
	engine := r.Setup()

	// Start server
	port := cfg.Server.Port
	addr := fmt.Sprintf(":%d", port)

	log.Info().Int("port", port).Msg("server starting...")

	// Graceful shutdown
	go func() {
		if err := engine.Run(addr); err != nil {
			log.Fatal().Err(err).Msg("failed to start server")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down server...")
}
