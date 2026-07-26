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
	// Server
	GRPCPort int
	HTTPPort int

	// Elasticsearch
	ESHosts            []string
	ESIndexName        string
	ESUsername         string
	ESPassword         string
	ESSniff            bool
	ESHealthcheck      bool
	ESHealthcheckInterval string

	// Database (for reindexing from catalog)
	DatabaseHost     string
	DatabasePort     int
	DatabaseUser     string
	DatabasePassword string
	DatabaseName     string
	DatabaseSSLMode  string

	// Catalog Service (gRPC)
	CatalogServiceHost string
	CatalogServicePort int

	// Search defaults
	DefaultPageSize   int
	MaxPageSize       int
	DefaultSortBy     string
	DefaultSortOrder  string
	HighlightPreTag   string
	HighlightPostTag  string

	// Logging
	LogLevel slog.Level
}

// Load loads the configuration from environment variables.
func Load() (*Config, error) {
	// Parse ES hosts from comma-separated env var
	esHosts := getEnvString("ES_HOSTS", "http://localhost:9200")
	hosts := parseHosts(esHosts)

	cfg := &Config{
		GRPCPort: getEnvInt("GRPC_PORT", 50052),
		HTTPPort: getEnvInt("HTTP_PORT", 8081),

		ESHosts:            hosts,
		ESIndexName:        getEnvString("ES_INDEX_NAME", "products"),
		ESUsername:         getEnvString("ES_USERNAME", ""),
		ESPassword:         getEnvString("ES_PASSWORD", ""),
		ESSniff:            getEnvBool("ES_SNIFF", false),
		ESHealthcheck:      getEnvBool("ES_HEALTHCHECK_ENABLED", true),
		ESHealthcheckInterval: getEnvString("ES_HEALTHCHECK_INTERVAL", "30s"),

		DatabaseHost:     getEnvString("DB_HOST", "localhost"),
		DatabasePort:     getEnvInt("DB_PORT", 5432),
		DatabaseUser:     getEnvString("DB_USER", "postgres"),
		DatabasePassword: getEnvString("DB_PASSWORD", "postgres"),
		DatabaseName:     getEnvString("DB_NAME", "catalog_db"),
		DatabaseSSLMode:  getEnvString("DB_SSL_MODE", "disable"),

		CatalogServiceHost: getEnvString("CATALOG_SERVICE_HOST", "localhost"),
		CatalogServicePort: getEnvInt("CATALOG_SERVICE_PORT", 50051),

		DefaultPageSize:   getEnvInt("DEFAULT_PAGE_SIZE", 20),
		MaxPageSize:       getEnvInt("MAX_PAGE_SIZE", 100),
		DefaultSortBy:     getEnvString("DEFAULT_SORT_BY", "relevance"),
		DefaultSortOrder:  getEnvString("DEFAULT_SORT_ORDER", "desc"),
		HighlightPreTag:   getEnvString("HIGHLIGHT_PRE_TAG", "<mark>"),
		HighlightPostTag:  getEnvString("HIGHLIGHT_POST_TAG", "</mark>"),

		LogLevel: parseLogLevel(getEnvString("LOG_LEVEL", "info")),
	}

	return cfg, nil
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
		hosts = append(hosts, "http://localhost:9200")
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

func (c *Config) String() string {
	return fmt.Sprintf(
		"GRPC_PORT=%d, HTTP_PORT=%d, ES_HOSTS=%v, ES_INDEX=%s, DB_HOST=%s, DB_NAME=%s, LOG_LEVEL=%s",
		c.GRPCPort,
		c.HTTPPort,
		c.ESHosts,
		c.ESIndexName,
		c.DatabaseHost,
		c.DatabaseName,
		c.LogLevel.String(),
	)
}
