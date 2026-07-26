package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"log/slog"
)

type Config struct {
	Server ServerConfig
	DB     DBConfig
	Redis  RedisConfig
	Kafka  KafkaConfig
	SMTP   SMTPConfig
	Push   PushConfig
	SMS    SMSConfig
	Log    LogConfig
}

type ServerConfig struct {
	GRPCPort int
	HTTPPort int
}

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

type RedisConfig struct {
	Host     string
	Port     int
	DB       int
	Password string
}

type KafkaConfig struct {
	Brokers       []string
	ConsumerGroup string
	Topics        KafkaTopics
}

type KafkaTopics struct {
	OrderCreated       string
	OrderStatusChanged string
	PaymentCompleted   string
	PaymentFailed      string
}

type SMTPConfig struct {
	Host       string
	Port       int
	Username   string
	Password   string
	FromEmail  string
	EnableTLS  bool
}

type PushConfig struct {
	Provider string
	Enabled  bool
}

type SMSConfig struct {
	Provider     string
	Enabled      bool
	AccountSID   string
	AuthToken    string
	FromNumber   string
}

type LogConfig struct {
	Level  slog.Level
	Format string
}

func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			GRPCPort: getEnvInt("GRPC_PORT", 50056),
			HTTPPort: getEnvInt("HTTP_PORT", 8086),
		},
		DB: DBConfig{
			Host:         getEnvString("DB_HOST", "localhost"),
			Port:         getEnvInt("DB_PORT", 5432),
			User:         getEnvString("DB_USER", "postgres"),
			Password:     getEnvString("DB_PASSWORD", "postgres"),
			DBName:       getEnvString("DB_NAME", "notification_db"),
			SSLMode:      getEnvString("DB_SSL_MODE", "disable"),
			MaxIdleConns: getEnvInt("DB_MAX_IDLE_CONNS", 10),
			MaxOpenConns: getEnvInt("DB_MAX_OPEN_CONNS", 100),
		},
		Redis: RedisConfig{
			Host:     getEnvString("REDIS_HOST", "localhost"),
			Port:     getEnvInt("REDIS_PORT", 6379),
			DB:       getEnvInt("REDIS_DB", 0),
			Password: getEnvString("REDIS_PASSWORD", ""),
		},
		Kafka: KafkaConfig{
			Brokers:       parseHosts(getEnvString("KAFKA_BROKERS", "localhost:9092")),
			ConsumerGroup: getEnvString("KAFKA_CONSUMER_GROUP", "notification-service-group"),
			Topics: KafkaTopics{
				OrderCreated:       getEnvString("KAFKA_TOPIC_ORDER_CREATED", "order.created"),
				OrderStatusChanged: getEnvString("KAFKA_TOPIC_ORDER_STATUS_CHANGED", "order.status_changed"),
				PaymentCompleted:   getEnvString("KAFKA_TOPIC_PAYMENT_COMPLETED", "payment.completed"),
				PaymentFailed:      getEnvString("KAFKA_TOPIC_PAYMENT_FAILED", "payment.failed"),
			},
		},
		SMTP: SMTPConfig{
			Host:      getEnvString("SMTP_HOST", "localhost"),
			Port:      getEnvInt("SMTP_PORT", 587),
			Username:  getEnvString("SMTP_USERNAME", ""),
			Password:  getEnvString("SMTP_PASSWORD", ""),
			FromEmail: getEnvString("SMTP_FROM_EMAIL", "noreply@marketplace.local"),
			EnableTLS: getEnvBool("SMTP_ENABLE_TLS", true),
		},
		Push: PushConfig{
			Provider: getEnvString("PUSH_PROVIDER", "firebase"),
			Enabled:  getEnvBool("PUSH_ENABLED", false),
		},
		SMS: SMSConfig{
			Provider:   getEnvString("SMS_PROVIDER", "twilio"),
			Enabled:    getEnvBool("SMS_ENABLED", false),
			AccountSID: getEnvString("SMS_ACCOUNT_SID", ""),
			AuthToken:  getEnvString("SMS_AUTH_TOKEN", ""),
			FromNumber: getEnvString("SMS_FROM_NUMBER", ""),
		},
		Log: LogConfig{
			Level:  parseLogLevel(getEnvString("LOG_LEVEL", "info")),
			Format: getEnvString("LOG_FORMAT", "json"),
		},
	}

	return cfg, nil
}

func (c *DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
}

func (c *RedisConfig) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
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

func getEnvBool(key string, defaultVal bool) bool {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	b, err := strconv.ParseBool(val)
	if err != nil {
		return defaultVal
	}
	return b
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
