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

	// Redis
	RedisHost     string
	RedisPort     int
	RedisPassword string
	RedisDB       int

	// JWT
	AccessSecret     string
	RefreshSecret    string
	AccessExpiration int
	RefreshExpiration int

	// Logging
	LogLevel slog.Level
}

// Load loads the configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		GRPCPort: getEnvInt("GRPC_PORT", 50052),

		DatabaseHost:     getEnvString("DB_HOST", "localhost"),
		DatabasePort:     getEnvInt("DB_PORT", 5432),
		DatabaseUser:     getEnvString("DB_USER", "postgres"),
		DatabasePassword: getEnvString("DB_PASSWORD", "postgres"),
		DatabaseName:     getEnvString("DB_NAME", "auth_db"),
		DatabaseSSLMode:  getEnvString("DB_SSL_MODE", "disable"),

		RedisHost:     getEnvString("REDIS_HOST", "localhost"),
		RedisPort:     getEnvInt("REDIS_PORT", 6379),
		RedisPassword: getEnvString("REDIS_PASSWORD", ""),
		RedisDB:       getEnvInt("REDIS_DB", 0),

		AccessSecret:     getEnvString("JWT_ACCESS_SECRET", "auth-service-secret-access-key-change-in-production"),
		RefreshSecret:    getEnvString("JWT_REFRESH_SECRET", "auth-service-secret-refresh-key-change-in-production"),
		AccessExpiration: getEnvInt("JWT_ACCESS_EXPIRATION", 900),
		RefreshExpiration: getEnvInt("JWT_REFRESH_EXPIRATION", 604800),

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
		"GRPC_PORT=%d, DB_HOST=%s, DB_PORT=%d, DB_USER=%s, DB_NAME=%s, DB_SSL_MODE=%s, REDIS_HOST=%s, REDIS_PORT=%d, LOG_LEVEL=%s",
		c.GRPCPort,
		c.DatabaseHost,
		c.DatabasePort,
		c.DatabaseUser,
		c.DatabaseName,
		c.DatabaseSSLMode,
		c.RedisHost,
		c.RedisPort,
		c.LogLevel.String(),
	)
}
