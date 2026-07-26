package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"log/slog"
)

// Config holds all application configuration.
type Config struct {
	Server   ServerConfig
	Redis    RedisConfig
	JWT      JWTConfig
	CORS     CORSConfig
	RateLimit RateLimitConfig
	Log      LogConfig
	Services ServiceEndpoints
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Port int
}

// RedisConfig holds Redis connection settings.
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
	Prefix   string
}

// JWTConfig holds JWT settings.
type JWTConfig struct {
	Secret     string
	Expiry     int
	Issuer     string
}

// CORSConfig holds CORS settings.
type CORSConfig struct {
	AllowedOrigins []string
	AllowedMethods []string
	AllowedHeaders []string
}

// RateLimitConfig holds rate limiting settings.
type RateLimitConfig struct {
	RPS    int
	Burst  int
	Window int
}

// LogConfig holds logging settings.
type LogConfig struct {
	Level string
}

// ServiceEndpoints holds gRPC endpoints for downstream services.
type ServiceEndpoints struct {
	Catalog     ServiceEndpoint
	Auth        ServiceEndpoint
	Cart        ServiceEndpoint
	Order       ServiceEndpoint
	Payment     ServiceEndpoint
	User        ServiceEndpoint
	Seller      ServiceEndpoint
	Search      ServiceEndpoint
	Notification ServiceEndpoint
}

// ServiceEndpoint holds a single service gRPC address.
type ServiceEndpoint struct {
	Host string
	Port int
}

// DSN returns the gRPC address string for a service endpoint.
func (e ServiceEndpoint) DSN() string {
	return fmt.Sprintf("%s:%d", e.Host, e.Port)
}

// Load reads configuration from environment variables with defaults.
func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port: getEnvInt("SERVER_PORT", 8085),
		},
		Redis: RedisConfig{
			Host:     getEnvString("REDIS_HOST", "localhost"),
			Port:     getEnvInt("REDIS_PORT", 6381),
			Password: getEnvString("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
			Prefix:   getEnvString("REDIS_PREFIX", "bff:"),
		},
		JWT: JWTConfig{
			Secret: getEnvString("JWT_SECRET", "bff-default-secret-change-in-production"),
			Expiry: getEnvInt("JWT_EXPIRY", 3600),
			Issuer: getEnvString("JWT_ISSUER", "bff-service"),
		},
		CORS: CORSConfig{
			AllowedOrigins: parseCSV("CORS_ALLOWED_ORIGINS", "*"),
			AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowedHeaders: []string{"Authorization", "Content-Type", "X-Request-ID"},
		},
		RateLimit: RateLimitConfig{
			RPS:    getEnvInt("RATE_LIMIT_RPS", 100),
			Burst:  getEnvInt("RATE_LIMIT_BURST", 200),
			Window: getEnvInt("RATE_LIMIT_WINDOW", 60),
		},
		Log: LogConfig{
			Level: getEnvString("LOG_LEVEL", "info"),
		},
		Services: ServiceEndpoints{
			Catalog:      ServiceEndpoint{Host: getEnvString("CATALOG_SERVICE_HOST", "localhost"), Port: getEnvInt("CATALOG_SERVICE_PORT", 50051)},
			Auth:         ServiceEndpoint{Host: getEnvString("AUTH_SERVICE_HOST", "localhost"), Port: getEnvInt("AUTH_SERVICE_PORT", 50054)},
			Cart:         ServiceEndpoint{Host: getEnvString("CART_SERVICE_HOST", "localhost"), Port: getEnvInt("CART_SERVICE_PORT", 50053)},
			Order:        ServiceEndpoint{Host: getEnvString("ORDER_SERVICE_HOST", "localhost"), Port: getEnvInt("ORDER_SERVICE_PORT", 50055)},
			Payment:      ServiceEndpoint{Host: getEnvString("PAYMENT_SERVICE_HOST", "localhost"), Port: getEnvInt("PAYMENT_SERVICE_PORT", 50052)},
			User:         ServiceEndpoint{Host: getEnvString("USER_SERVICE_HOST", "localhost"), Port: getEnvInt("USER_SERVICE_PORT", 50056)},
			Seller:       ServiceEndpoint{Host: getEnvString("SELLER_SERVICE_HOST", "localhost"), Port: getEnvInt("SELLER_SERVICE_PORT", 50057)},
			Search:       ServiceEndpoint{Host: getEnvString("SEARCH_SERVICE_HOST", "localhost"), Port: getEnvInt("SEARCH_SERVICE_PORT", 50052)},
			Notification: ServiceEndpoint{Host: getEnvString("NOTIFICATION_SERVICE_HOST", "localhost"), Port: getEnvInt("NOTIFICATION_SERVICE_PORT", 50058)},
		},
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

func parseCSV(key, defaultVal string) []string {
	val := os.Getenv(key)
	if val == "" {
		return []string{defaultVal}
	}
	parts := strings.Split(val, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	if len(result) == 0 {
		return []string{defaultVal}
	}
	return result
}

// ParseLogLevel converts string level to slog.Level.
func ParseLogLevel(level string) slog.Level {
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
