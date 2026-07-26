package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"log/slog"
)

// Config holds the application configuration.
type Config struct {
	Server ServerConfig
	DB     DBConfig
	Kafka  KafkaConfig
	Cart   ServiceConfig
	Catalog ServiceConfig
	Log    LogConfig
}

// ServerConfig holds server settings.
type ServerConfig struct {
	GRPCPort int
	HTTPPort int
}

// DBConfig holds database settings.
type DBConfig struct {
	Host         string
	Port         int
	User         string
	Password     string
	DBName       string
	SSLMode      string
	MaxIdleConns int
	MaxOpenConns int
}

// KafkaConfig holds Kafka settings.
type KafkaConfig struct {
	Brokers                    []string
	OrderCreatedTopic          string
	OrderStatusChangedTopic    string
	MaxRetries                 int
}

// ServiceConfig holds gRPC service connection settings.
type ServiceConfig struct {
	Host string
	Port int
}

// LogConfig holds logging settings.
type LogConfig struct {
	Level  slog.Level
	Format string
}

// Load loads the configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			GRPCPort: getEnvInt("GRPC_PORT", 50053),
			HTTPPort: getEnvInt("HTTP_PORT", 8082),
		},
		DB: DBConfig{
			Host:         getEnvString("DB_HOST", "localhost"),
			Port:         getEnvInt("DB_PORT", 5432),
			User:         getEnvString("DB_USER", "postgres"),
			Password:     getEnvString("DB_PASSWORD", "postgres"),
			DBName:       getEnvString("DB_NAME", "order_db"),
			SSLMode:      getEnvString("DB_SSL_MODE", "disable"),
			MaxIdleConns: getEnvInt("DB_MAX_IDLE_CONNS", 10),
			MaxOpenConns: getEnvInt("DB_MAX_OPEN_CONNS", 100),
		},
		Kafka: KafkaConfig{
			Brokers:                 parseHosts(getEnvString("KAFKA_BROKERS", "localhost:9092")),
			OrderCreatedTopic:       getEnvString("KAFKA_ORDER_CREATED_TOPIC", "order.created"),
			OrderStatusChangedTopic: getEnvString("KAFKA_ORDER_STATUS_CHANGED_TOPIC", "order.status_changed"),
			MaxRetries:              getEnvInt("KAFKA_MAX_RETRIES", 3),
		},
		Cart: ServiceConfig{
			Host: getEnvString("CART_SERVICE_HOST", "localhost"),
			Port: getEnvInt("CART_SERVICE_PORT", 50050),
		},
		Catalog: ServiceConfig{
			Host: getEnvString("CATALOG_SERVICE_HOST", "localhost"),
			Port: getEnvInt("CATALOG_SERVICE_PORT", 50051),
		},
		Log: LogConfig{
			Level:  parseLogLevel(getEnvString("LOG_LEVEL", "info")),
			Format: getEnvString("LOG_FORMAT", "json"),
		},
	}

	return cfg, nil
}

// DSN returns the PostgreSQL connection DSN string.
func (c *DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
}

func parseHosts(raw string) []string {
	parts := strings.Split(raw, ",")
	hosts := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			hosts = append(hosts, p)
		}
	}
	if len(hosts) == 0 {
		hosts = append(hosts, "localhost:9092")
	}
	return hosts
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
