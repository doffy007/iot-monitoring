package config

import (
	"fmt"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/spf13/viper"
)

var AppConfig *Config

func ConfigApps() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log := zerolog.New(os.Stderr).With().Timestamp().Logger()

	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.SetConfigName(".env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Warn().Err(err).Msg("Failed to load .env file, using environment variables")
	}

	cfg := Config{
		App: App{
			Name:    viper.GetString("APP_NAME"),
			Version: viper.GetString("APP_VERSION"),
			Env:     viper.GetString("APP_ENV"),
		},
		Server: Server{
			Port:           viper.GetInt("SERVER_PORT"),
			RequestTimeout: viper.GetDuration("REQUEST_TIMEOUT"),
		},
		Database: Database{
			DSN:             viper.GetString("DSN"),
			Host:            viper.GetString("DATABASE_URL"),
			Port:            viper.GetInt("DATABASE_PORT"),
			Name:            viper.GetString("DATABASE_NAME"),
			Username:        viper.GetString("DATABASE_USERNAME"),
			Password:        viper.GetString("DATABASE_PASSWORD"),
			Schema:          viper.GetString("DATABASE_SCHEMA"),
			MaxIdleConns:    viper.GetInt("DATABASE_MAX_IDLE_CONNECTION"),
			MaxOpenConns:    viper.GetInt("DATABASE_MAX_OPEN_CONNECTION"),
			ConnMaxLifetime: viper.GetDuration("DATABASE_MAX_LIFETIME"),
			ConnMaxIdleTime: viper.GetDuration("DATABASE_MAX_IDLE_TIME"),
			Timeout:         viper.GetDuration("DATABASE_CONNECTION_TIMEOUT"),
			PingInterval:    viper.GetInt64("DATABASE_PING_INTERVAL"),
			DebugMode:       viper.GetBool("DATABASE_DEBUG_MODE"),
		},
		Redis: Redis{
			Host:     viper.GetString("REDIS_HOST"),
			Port:     viper.GetInt("REDIS_PORT"),
			Password: viper.GetString("REDIS_PASSWORD"),
			DB:       viper.GetInt("REDIS_DB"),
		},
		Sonyflake: Sonyflake{
			MachineID: uint16(viper.GetInt("SONYFLAKE_MACHINE_ID")),
		},
	}

	setDefaults(&cfg)

	if cfg.Database.DSN == "" {
		cfg.Database.DSN = buildDSN(&cfg.Database)
	}

	validate(&cfg, &log)

	AppConfig = &cfg

	log.Info().
		Str("app", cfg.App.Name).
		Str("version", cfg.App.Version).
		Str("env", cfg.App.Env).
		Int("port", cfg.Server.Port).
		Str("db_host", cfg.Database.Host).
		Bool("db_debug", cfg.Database.DebugMode).
		Msg("Configuration loaded successfully")
}

func setDefaults(cfg *Config) {
	if cfg.App.Name == "" {
		cfg.App.Name = "iot-monitoring"
	}
	if cfg.App.Version == "" {
		cfg.App.Version = "1.0.0"
	}
	if cfg.App.Env == "" {
		cfg.App.Env = "dev"
	}

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.Server.RequestTimeout == 0 {
		cfg.Server.RequestTimeout = 20 * time.Second
	}

	if cfg.Database.Host == "" {
		cfg.Database.Host = "localhost"
	}
	if cfg.Database.Port == 0 {
		cfg.Database.Port = 5432
	}
	if cfg.Database.Name == "" {
		cfg.Database.Name = "iot_monitoring"
	}
	if cfg.Database.Username == "" {
		cfg.Database.Username = "postgres"
	}
	if cfg.Database.Password == "" {
		cfg.Database.Password = "postgres"
	}
	if cfg.Database.Schema == "" {
		cfg.Database.Schema = "public"
	}
	if cfg.Database.MaxIdleConns == 0 {
		cfg.Database.MaxIdleConns = 5
	}
	if cfg.Database.MaxOpenConns == 0 {
		cfg.Database.MaxOpenConns = 10
	}
	if cfg.Database.ConnMaxLifetime == 0 {
		cfg.Database.ConnMaxLifetime = 60 * time.Second
	}
	if cfg.Database.ConnMaxIdleTime == 0 {
		cfg.Database.ConnMaxIdleTime = 30 * time.Second
	}
	if cfg.Database.Timeout == 0 {
		cfg.Database.Timeout = 20 * time.Second
	}
	if cfg.Database.PingInterval == 0 {
		cfg.Database.PingInterval = 10
	}

	if cfg.Redis.Host == "" {
		cfg.Redis.Host = "localhost"
	}
	if cfg.Redis.Port == 0 {
		cfg.Redis.Port = 6379
	}

	if cfg.Sonyflake.MachineID == 0 {
		cfg.Sonyflake.MachineID = 1
	}
}

func buildDSN(db *Database) string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=disable",
		db.Username,
		db.Password,
		db.Host,
		db.Port,
		db.Name,
	)
}

func validate(cfg *Config, log *zerolog.Logger) {
	validEnvs := map[string]bool{
		"dev":     true,
		"staging": true,
		"prod":    true,
		"test":    true,
	}
	if !validEnvs[cfg.App.Env] {
		log.Fatal().Str("env", cfg.App.Env).Msg("Invalid APP_ENV: must be dev, staging, prod, or test")
	}

	if cfg.Database.DSN == "" {
		log.Fatal().Msg("Database DSN is required")
	}

	if cfg.Sonyflake.MachineID < 1 || cfg.Sonyflake.MachineID > 65535 {
		log.Fatal().Uint16("machine_id", cfg.Sonyflake.MachineID).Msg("SONYFLAKE_MACHINE_ID must be between 1 and 65535")
	}
}

func GetConfig() *Config {
	return AppConfig
}

func GetDSN() string {
	return AppConfig.Database.DSN
}
