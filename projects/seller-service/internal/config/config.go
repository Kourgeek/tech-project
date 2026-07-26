package config

import (
	"fmt"
	"os"
)

// Config holds all application configuration.
type Config struct {
	Port int
	Env  string

	// PostgreSQL
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// Catalog Service
	CatalogHost string
	CatalogPort int

	// Order Service
	OrderHost string
	OrderPort int

	// Auth Service
	AuthHost string
	AuthPort int

	// Server
	GRPCPort int
	HTTPPort int

	// Logging
	LogLevel string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	port := getEnvInt("PORT", 8085)
	dbPort := getEnvInt("DB_PORT", 5432)
	catalogPort := getEnvInt("CATALOG_PORT", 8080)
	orderPort := getEnvInt("ORDER_PORT", 8081)
	authPort := getEnvInt("AUTH_PORT", 8082)
	grpcPort := getEnvInt("GRPC_PORT", 9090)
	httpPort := getEnvInt("HTTP_PORT", 8085)

	cfg := &Config{
		Port:        port,
		Env:         getEnv("ENV", "development"),
		DBHost:      getEnv("DB_HOST", "localhost"),
		DBPort:      dbPort,
		DBUser:      getEnv("DB_USER", "seller"),
		DBPassword:  getEnv("DB_PASSWORD", "seller_password"),
		DBName:      getEnv("DB_NAME", "seller_db"),
		DBSSLMode:   getEnv("DB_SSLMODE", "disable"),
		CatalogHost: getEnv("CATALOG_HOST", "localhost"),
		CatalogPort: catalogPort,
		OrderHost:   getEnv("ORDER_HOST", "localhost"),
		OrderPort:   orderPort,
		AuthHost:    getEnv("AUTH_HOST", "localhost"),
		AuthPort:    authPort,
		GRPCPort:    grpcPort,
		HTTPPort:    httpPort,
		LogLevel:    getEnv("LOG_LEVEL", "info"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate checks that all required configuration is present.
func (c *Config) Validate() error {
	if c.DBHost == "" {
		return fmt.Errorf("DB_HOST is required")
	}
	if c.DBName == "" {
		return fmt.Errorf("DB_NAME is required")
	}
	if c.DBUser == "" {
		return fmt.Errorf("DB_USER is required")
	}
	if c.DBPassword == "" {
		return fmt.Errorf("DB_PASSWORD is required")
	}
	return nil
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if i := parseInt(val); i > 0 {
			return i
		}
	}
	return defaultVal
}

func parseInt(s string) int {
	var result int
	for _, c := range s {
		if c >= '0' && c <= '9' {
			result = result*10 + int(c-'0')
		} else {
			break
		}
	}
	return result
}
