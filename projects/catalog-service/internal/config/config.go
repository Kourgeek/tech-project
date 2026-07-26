package config

import (
	"fmt"
	"os"
	"strconv"

	"log/slog"
)

// Config holds the application configuration.
type Config struct {
	// Server
	GRPCPort int

	// Database
	DatabaseHost     string
	DatabasePort     int
	DatabaseUser     string
	DatabasePassword string
	DatabaseName     string
	DatabaseSSLMode  string

	// Logging
	LogLevel slog.Level
}

// Load loads the configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		GRPCPort: getEnvInt("GRPC_PORT", 50051),

		DatabaseHost:     getEnvString("DB_HOST", "localhost"),
		DatabasePort:     getEnvInt("DB_PORT", 5432),
		DatabaseUser:     getEnvString("DB_USER", "catalog"),
		DatabasePassword: getEnvString("DB_PASSWORD", "catalog"),
		DatabaseName:     getEnvString("DB_NAME", "catalog"),
		DatabaseSSLMode:  getEnvString("DB_SSL_MODE", "disable"),

		LogLevel: parseLogLevel(getEnvString("LOG_LEVEL", "info")),
	}

	return cfg, nil
}

// getEnvString returns the environment value for key, or the default value if not set.
func getEnvString(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

// getEnvInt returns the environment value for key as an integer, or the default value if not set.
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

// parseLogLevel parses a log level string to slog.Level.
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

// String returns a string representation of the config (with sensitive fields masked).
func (c *Config) String() string {
	return fmt.Sprintf(
		"GRPC_PORT=%d, DB_HOST=%s, DB_PORT=%d, DB_USER=%s, DB_NAME=%s, DB_SSL_MODE=%s, LOG_LEVEL=%s",
		c.GRPCPort,
		c.DatabaseHost,
		c.DatabasePort,
		c.DatabaseUser,
		c.DatabaseName,
		c.DatabaseSSLMode,
		c.LogLevel.String(),
	)
}
