package config

import (
	"fmt"
	"os"
	"strconv"

	"log/slog"
)

type Config struct {
	GRPCPort int

	DatabaseHost     string
	DatabasePort     int
	DatabaseUser     string
	DatabasePassword string
	DatabaseName     string
	DatabaseSSLMode  string

	RedisHost     string
	RedisPort     int
	RedisPassword string
	RedisDB       int

	LogLevel slog.Level
}

func Load() (*Config, error) {
	cfg := &Config{
		GRPCPort: getEnvInt("GRPC_PORT", 50053),

		DatabaseHost:     getEnvString("DB_HOST", "localhost"),
		DatabasePort:     getEnvInt("DB_PORT", 5432),
		DatabaseUser:     getEnvString("DB_USER", "postgres"),
		DatabasePassword: getEnvString("DB_PASSWORD", "postgres"),
		DatabaseName:     getEnvString("DB_NAME", "user_db"),
		DatabaseSSLMode:  getEnvString("DB_SSL_MODE", "disable"),

		RedisHost:     getEnvString("REDIS_HOST", "localhost"),
		RedisPort:     getEnvInt("REDIS_PORT", 6379),
		RedisPassword: getEnvString("REDIS_PASSWORD", ""),
		RedisDB:       getEnvInt("REDIS_DB", 0),

		LogLevel: parseLogLevel(getEnvString("LOG_LEVEL", "info")),
	}

	return cfg, nil
}

func getEnvString(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	num, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}
	return num
}

func parseLogLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func (c *Config) String() string {
	return fmt.Sprintf(
		"GRPC_PORT=%d, DB_HOST=%s, DB_PORT=%d, DB_NAME=%s, REDIS_HOST=%s, REDIS_PORT=%d, LOG_LEVEL=%s",
		c.GRPCPort,
		c.DatabaseHost,
		c.DatabasePort,
		c.DatabaseName,
		c.RedisHost,
		c.RedisPort,
		c.LogLevel.String(),
	)
}
