package esclient

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/olivere/elastic/v7"
	"search-service/internal/config"
)

// Client wraps the Elasticsearch client with service-specific methods.
type Client struct {
	client *elastic.Client
	cfg    *config.Config
}

// New creates a new Elasticsearch client from config.
func New(cfg *config.Config) (*Client, error) {
	opts := []elastic.ClientOptionFunc{
		elastic.SetURL(cfg.ESHosts...),
		elastic.SetSniff(cfg.ESSniff),
		elastic.SetHealthcheck(cfg.ESHealthcheck),
		elastic.SetGzip(true),
		elastic.SetTraceLog(&esLogger{}),
	}

	if cfg.ESUsername != "" && cfg.ESPassword != "" {
		opts = append(opts, elastic.SetBasicAuth(cfg.ESUsername, cfg.ESPassword))
	}

	client, err := elastic.NewClient(opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create elasticsearch client: %w", err)
	}

	// Verify connection
	_, err = client.Ping(cfg.ESHosts[0]).Do(context.Background())
	if err != nil {
		slog.Warn("Elasticsearch ping failed, service will retry", "error", err)
	}

	version, _ := client.Version(cfg.ESHosts[0])
	slog.Info("Connected to Elasticsearch", "version", version, "url", cfg.ESHosts[0])

	return &Client{client: client, cfg: cfg}, nil
}

// Client returns the underlying elastic client.
func (c *Client) Client() *elastic.Client {
	return c.client
}

// Config returns the config.
func (c *Client) Config() *config.Config {
	return c.cfg
}

// IndexExists checks if the products index exists.
func (c *Client) IndexExists(ctx context.Context) (bool, error) {
	exists, err := c.client.IndexExists(c.cfg.ESIndexName).Do(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to check index existence: %w", err)
	}
	return exists, nil
}

// CreateIndex creates the products index with proper mappings.
func (c *Client) CreateIndex(ctx context.Context) error {
	exists, err := c.IndexExists(ctx)
	if err != nil {
		return err
	}
	if exists {
		slog.Info("Index already exists", "index", c.cfg.ESIndexName)
		return nil
	}

	mappings := `{
		"mappings": {
			"properties": {
				"id": { "type": "keyword" },
				"name": {
					"type": "text",
					"analyzer": "standard",
					"fields": {
						"keyword": { "type": "keyword" },
						"autocomplete": {
							"type": "text",
							"analyzer": "autocomplete",
							"search_analyzer": "autocomplete"
						}
					}
				},
				"description": {
					"type": "text",
					"analyzer": "standard"
				},
				"sku": { "type": "keyword" },
				"category_id": { "type": "keyword" },
				"category_ids": { "type": "keyword" },
				"brand_id": { "type": "keyword" },
				"brand_name": {
					"type": "text",
					"analyzer": "standard",
					"fields": {
						"keyword": { "type": "keyword" }
					}
				},
				"price": { "type": "double" },
				"compare_at_price": { "type": "double" },
				"cost_price": { "type": "double" },
				"quantity": { "type": "integer" },
				"rating": { "type": "double" },
				"review_count": { "type": "integer" },
				"image_urls": { "type": "keyword" },
				"metadata": { "type": "object", "dynamic": true },
				"status": { "type": "keyword" },
				"is_featured": { "type": "boolean" },
				"is_active": { "type": "boolean" }
			}
		},
		"settings": {
			"analysis": {
				"analyzer": {
					"autocomplete": {
						"type": "custom",
						"tokenizer": "standard",
						"filter": ["lowercase", "autocomplete_filter"]
					},
					"autocomplete_search": {
						"type": "custom",
						"tokenizer": "standard",
						"filter": ["lowercase"]
					}
				},
				"tokenizer": {
					"autocomplete_tokenizer": {
						"type": "ngram",
						"min_gram": 2,
						"max_gram": 20,
						"token_chars": ["letter", "digit"]
					}
				},
				"filter": {
					"autocomplete_filter": {
						"type": "ngram",
						"min_gram": 2,
						"max_gram": 20
					}
				}
			}
		}
	}`

	_, err = c.client.CreateIndex(c.cfg.ESIndexName).BodyString(mappings).Do(ctx)
	if err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}

	slog.Info("Created Elasticsearch index", "index", c.cfg.ESIndexName)
	return nil
}

// DeleteIndex deletes the products index.
func (c *Client) DeleteIndex(ctx context.Context) error {
	exists, err := c.IndexExists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}

	_, err = c.client.DeleteIndex(c.cfg.ESIndexName).Do(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete index: %w", err)
	}

	slog.Info("Deleted Elasticsearch index", "index", c.cfg.ESIndexName)
	return nil
}

// esLogger adapts slog to elastic.Tracer interface.
type esLogger struct{}

func (l *esLogger) Printf(ctx context.Context, format string, v ...interface{}) {
	slog.Debug(fmt.Sprintf(format, v...))
}
