package config

import (
	"fmt"
	"os"
	"strconv"

	"log/slog"
)

type Config struct {
	Name       string
	Version    string
	GRPCPort   int
	ServerPort int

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
	CartTTL       int
	SavedTTL      int

	CatalogServiceHost string
	CatalogServicePort int

	LogLevel slog.Level
}

func Load() (*Config, error) {
	cfg := &Config{
		Name:       getEnvString("APP_NAME", "cart-service"),
		Version:    getEnvString("APP_VERSION", "0.1.0"),
		GRPCPort:   getEnvInt("GRPC_PORT", 50053),
		ServerPort: getEnvInt("SERVER_PORT", 8081),

		DatabaseHost:     getEnvString("DB_HOST", "localhost"),
		DatabasePort:     getEnvInt("DB_PORT", 5432),
		DatabaseUser:     getEnvString("DB_USER", "postgres"),
		DatabasePassword: getEnvString("DB_PASSWORD", "postgres"),
		DatabaseName:     getEnvString("DB_NAME", "cart_db"),
		DatabaseSSLMode:  getEnvString("DB_SSL_MODE", "disable"),

		RedisHost:     getEnvString("REDIS_HOST", "localhost"),
		RedisPort:     getEnvInt("REDIS_PORT", 6379),
		RedisPassword: getEnvString("REDIS_PASSWORD", ""),
		RedisDB:       getEnvInt("REDIS_DB", 1),
		CartTTL:       getEnvInt("REDIS_CART_TTL", 86400),
		SavedTTL:      getEnvInt("REDIS_SAVED_TTL", 2592000),

		CatalogServiceHost: getEnvString("CATALOG_SERVICE_HOST", "localhost"),
		CatalogServicePort: getEnvInt("CATALOG_SERVICE_PORT", 50051),

		LogLevel: parseLogLevel(getEnvString("LOG_LEVEL", "info")),
	}

	return cfg, nil
}

func (c *Config) RedisAddr() string {
	return fmt.Sprintf("%s:%d", c.RedisHost, c.RedisPort)
}

func (c *Config) CatalogServiceAddr() string {
	return fmt.Sprintf("%s:%d", c.CatalogServiceHost, c.CatalogServicePort)
}

func (c *Config) String() string {
	return fmt.Sprintf(
		"APP=%s, GRPC_PORT=%d, SERVER_PORT=%d, REDIS=%s:%d, CATALOG=%s:%d",
		c.Name, c.GRPCPort, c.ServerPort,
		c.RedisHost, c.RedisPort,
		c.CatalogServiceHost, c.CatalogServicePort,
	)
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
