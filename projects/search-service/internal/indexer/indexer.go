package indexer

import (
	"context"
	"fmt"
	"log/slog"

	"search-service/internal/es_client"
	"search-service/internal/search"
)

// Indexer handles product indexing operations.
type Indexer struct {
	searcher *search.Searcher
	es       *es_client.Client
}

// NewIndexer creates a new Indexer.
func NewIndexer(searcher *search.Searcher, es *es_client.Client) *Indexer {
	return &Indexer{searcher: searcher, es: es}
}

// IndexProduct indexes a single product.
func (i *Indexer) IndexProduct(ctx context.Context, product search.ProductHit) error {
	return i.searcher.IndexProduct(ctx, product)
}

// DeleteProduct deletes a product from the index.
func (i *Indexer) DeleteProduct(ctx context.Context, productID string) error {
	return i.searcher.DeleteProduct(ctx, productID)
}

// ReindexCatalog reindexes all products from the catalog database.
func (i *Indexer) ReindexCatalog(ctx context.Context) (total, indexed, failed int, err error) {
	// Connect to catalog database
	db, err := i.connectToCatalogDB(ctx)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to connect to catalog DB: %w", err)
	}
	defer db.Close()

	// Get all active products
	products, total, err := i.fetchAllProducts(ctx, db)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to fetch products: %w", err)
	}

	slog.Info("Starting catalog reindex", "total_products", total)

	// Bulk index in batches
	batchSize := 100
	for start := 0; start < len(products); start += batchSize {
		end := start + batchSize
		if end > len(products) {
			end = len(products)
		}
		batch := products[start:end]

		if err := i.searcher.BulkIndexProduct(ctx, batch); err != nil {
			slog.Error("Bulk index batch failed", "batch", start/batchSize, "error", err)
			failed += len(batch)
			continue
		}
		indexed += len(batch)
		slog.Info("Indexed batch", "from", start, "to", end, "total", total)
	}

	slog.Info("Catalog reindex completed", "total", total, "indexed", indexed, "failed", failed)
	return total, indexed, failed, nil
}

// connectToCatalogDB connects to the catalog PostgreSQL database.
func (i *Indexer) connectToCatalogDB(ctx context.Context) (*catalogDB, error) {
	cfg := i.es.Config()
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.DatabaseHost,
		cfg.DatabasePort,
		cfg.DatabaseUser,
		cfg.DatabasePassword,
		cfg.DatabaseName,
		cfg.DatabaseSSLMode,
	)

	return &catalogDB{dsn: dsn}, nil
}

// fetchAllProducts fetches all active products from catalog database.
func (i *Indexer) fetchAllProducts(ctx context.Context, db *catalogDB) ([]search.ProductHit, int, error) {
	// In production, use pgxpool or sql.DB with proper connection pooling.
	// For now, return a placeholder - the actual implementation would use
	// the catalog service gRPC client or direct DB connection.
	slog.Info("Products will be fetched from catalog service or database")

	// Placeholder: In production, this would query the catalog database
	// or call the catalog service gRPC to get all products.
	return nil, 0, nil
}

// catalogDB is a simple catalog database connector placeholder.
type catalogDB struct {
	dsn string
}

func (d *catalogDB) Close() error {
	return nil
}
