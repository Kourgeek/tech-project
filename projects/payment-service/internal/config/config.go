package config

import (
	"fmt"
	"os"
	"strconv"

	"go.uber.org/zap/zapcore"
)

type Config struct {
	Name           string `mapstructure:"name"`
	Version        string `mapstructure:"version"`
	Port           int    `mapstructure:"port"`
	GRPCPort       int    `mapstructure:"grpc_port"`
	DatabaseHost   string `mapstructure:"database_host"`
	DatabasePort   int    `mapstructure:"database_port"`
	DatabaseUser   string `mapstructure:"database_user"`
	DatabasePassword string `mapstructure:"database_password"`
	DatabaseName   string `mapstructure:"database_name"`
	DatabaseSSLMode string `mapstructure:"database_ssl_mode"`
	StripeSecretKey string `mapstructure:"stripe_secret_key"`
	StripeWebhookSecret string `mapstructure:"stripe_webhook_secret"`
	YoomoneyShopID  string `mapstructure:"yoomoney_shop_id"`
	YoomoneyToken   string `mapstructure:"yoomoney_token"`
	KafkaBrokers    []string `mapstructure:"kafka_brokers"`
	KafkaTopic      string   `mapstructure:"kafka_topic"`
	LogLevel        zapcore.Level `mapstructure:"log_level"`
}

func Load() (*Config, error) {
	c := &Config{
		Name:           "payment-service",
		Version:        "0.1.0",
		Port:           8081,
		GRPCPort:       50052,
		DatabaseHost:   getEnv("DB_HOST", "localhost"),
		DatabasePort:   getEnvAsInt("DB_PORT", 5432),
		DatabaseUser:   getEnv("DB_USER", "postgres"),
		DatabasePassword: getEnv("DB_PASSWORD", "postgres"),
		DatabaseName:   getEnv("DB_NAME", "payment_db"),
		DatabaseSSLMode: getEnv("DB_SSL_MODE", "disable"),
		StripeSecretKey: getEnv("STRIPE_SECRET_KEY", "sk_test_placeholder"),
		StripeWebhookSecret: getEnv("STRIPE_WEBHOOK_SECRET", "whsec_placeholder"),
		YoomoneyShopID:  getEnv("YOOMONEY_SHOP_ID", ""),
		YoomoneyToken:   getEnv("YOOMONEY_TOKEN", ""),
		KafkaBrokers:    getEnvAsList("KAFKA_BROKERS", []string{"localhost:9092"}),
		KafkaTopic:      getEnv("KAFKA_TOPIC", "marketplace-events"),
		LogLevel:        zapcore.InfoLevel,
	}

	if lvl, err := zapcore.ParseLevel(getEnv("LOG_LEVEL", "info")); err == nil {
		c.LogLevel = lvl
	}

	return c, nil
}

func (c *Config) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.DatabaseHost, c.DatabasePort, c.DatabaseUser,
		c.DatabasePassword, c.DatabaseName, c.DatabaseSSLMode,
	)
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	v := getEnv(key, "")
	if v == "" {
		return fallback
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return i
}

func getEnvAsList(key string, fallback []string) []string {
	v := getEnv(key, "")
	if v == "" {
		return fallback
	}
	result := []string{}
	for _, s := range splitString(v) {
		result = append(result, s)
	}
	if len(result) == 0 {
		return fallback
	}
	return result
}

func splitString(s string) []string {
	result := []string{}
	current := ""
	for _, r := range s {
		if r == ',' {
			if current != "" {
				result = append(result, current)
				current = ""
			}
		} else {
			current += string(r)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}
