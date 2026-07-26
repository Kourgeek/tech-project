# Search Service

Full-text product search service powered by Elasticsearch.

## Features

- Full-text search across product name, description, and brand
- Filtering by categories, brands, price range, and rating
- Sorting by price, rating, popularity, and name
- Autocomplete suggestions
- Product indexing and reindexing
- gRPC API

## Architecture

```
┌──────────────┐     ┌─────────────────┐     ┌──────────────┐
│  Catalog      │────▶│  Search Service │────▶│ Elasticsearch│
│  Service      │     │                 │     │              │
└──────────────┘     └─────────────────┘     └──────────────┘
                              │
                              ▼
                         ┌──────────┐
                         │  Kibana  │
                         └──────────┘
```

## Project Structure

```
projects/search-service/
├── cmd/
│   └── server/
│       └── main.go              # Entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration loader
│   ├── es_client/
│   │   └── client.go            # Elasticsearch client wrapper
│   ├── search/
│   │   └── search.go            # Search logic & indexing
│   ├── indexer/
│   │   └── indexer.go           # Catalog reindexing
│   └── handler/
│       └── handler.go           # gRPC service handler
├── proto/
│   ├── search/
│   │   └── v1/
│   │       └── search.proto     # gRPC protobuf spec
│   └── gen/
│       └── search/
│           └── v1/              # Generated protobuf code
├── scripts/
├── tests/
│   └── unit/
├── config.yaml                  # Configuration file
├── docker-compose.yml           # Docker services
├── Dockerfile                   # Docker image
├── Makefile                     # Build commands
├── go.mod                       # Go module
└── README.md
```

## Quick Start

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- protoc & protoc-gen-go, protoc-gen-go-grpc

### Run with Docker Compose

```bash
# Start all services (search-service + elasticsearch + kibana + postgres)
make docker-up

# Check logs
make docker-logs

# Stop services
make docker-down
```

### Run Locally

```bash
# Start Elasticsearch and Kibana
docker-compose up -d elasticsearch kibana

# Wait for Elasticsearch to be ready
sleep 10

# Generate protobuf files
make proto

# Run the service
make run
```

### Build

```bash
make build
```

## gRPC API

### SearchProducts

Search products with filters and sorting.

**Request:**
```protobuf
SearchProductsRequest {
  query: "wireless headphones"
  category_ids: ["cat-123"]
  brand_ids: ["brand-456"]
  min_price: 50.0
  max_price: 500.0
  min_rating: 4.0
  sort_by: "price_asc"
  sort_order: "asc"
  page: 1
  page_size: 20
}
```

**Response:**
```protobuf
SearchProductsResponse {
  products: [
    ProductHit {
      id: "prod-789"
      name: "Wireless Headphones Pro"
      description: "Premium noise-cancelling headphones"
      price: 299.99
      rating: 4.5
      brand_name: "AudioTech"
      score: 1.234
    }
  ]
  pagination: {
    page: 1
    page_size: 20
    total: 1
    total_pages: 1
  }
  aggregations: [
    Aggregation {
      key: "brands"
      field: "brand"
      buckets: [
        AggBucket { key: "brand-456", count: 15 }
      ]
    }
  ]
  took_ms: 12.5
}
```

### SuggestProducts

Get autocomplete suggestions.

**Request:**
```protobuf
SuggestProductsRequest {
  query: "wire"
  limit: 10
}
```

**Response:**
```protobuf
SuggestProductsResponse {
  suggestions: [
    Suggestion { text: "Wireless Headphones", count: 1 },
    Suggestion { text: "Wireless Mouse", count: 1 },
    Suggestion { text: "Wireless Charger", count: 1 }
  ]
}
```

### IndexProduct

Index a single product.

**Request:**
```protobuf
IndexProductRequest {
  product_id: "prod-789"
}
```

**Response:**
```protobuf
IndexProductResponse {
  product_id: "prod-789"
  indexed: true
  message: "product indexed successfully"
}
```

### ReindexCatalog

Reindex all products from Catalog Service.

**Request:**
```protobuf
ReindexCatalogRequest {}
```

**Response:**
```protobuf
ReindexCatalogResponse {
  total_products: 1000
  indexed: 998
  failed: 2
  message: "reindex completed with 2 failures"
}
```

## Elasticsearch Index

### Index Name

`products` (configurable via `ES_INDEX_NAME`)

### Mappings

| Field | Type | Analyzer | Notes |
|-------|------|----------|-------|
| id | keyword | - | Unique product ID |
| name | text | standard | + keyword sub-field + autocomplete |
| description | text | standard | Full-text search |
| sku | keyword | - | Stock keeping unit |
| category_id | keyword | - | Primary category |
| category_ids | keyword | - | All categories |
| brand_id | keyword | - | Brand ID |
| brand_name | text | standard | + keyword sub-field |
| price | double | - | Product price |
| compare_at_price | double | - | Original price |
| rating | double | - | Average rating (0-5) |
| review_count | integer | - | Number of reviews |
| status | keyword | - | Product status |
| is_active | boolean | - | Active flag |
| is_featured | boolean | - | Featured flag |

### Custom Analyzer

The index uses a custom **autocomplete** analyzer with n-gram tokenizer (2-20 chars) for fast prefix matching.

## Configuration

| Environment Variable | Default | Description |
|---------------------|---------|-------------|
| GRPC_PORT | 50052 | gRPC server port |
| HTTP_PORT | 8081 | HTTP health check port |
| ES_HOSTS | http://localhost:9200 | Elasticsearch hosts (comma-separated) |
| ES_INDEX_NAME | products | Elasticsearch index name |
| ES_USERNAME | | Elasticsearch username |
| ES_PASSWORD | | Elasticsearch password |
| ES_SNIFF | false | Enable node sniffing |
| ES_HEALTHCHECK_ENABLED | true | Enable health check |
| ES_HEALTHCHECK_INTERVAL | 30s | Health check interval |
| DB_HOST | localhost | Catalog database host |
| DB_PORT | 5432 | Catalog database port |
| DB_USER | postgres | Catalog database user |
| DB_PASSWORD | postgres | Catalog database password |
| DB_NAME | catalog_db | Catalog database name |
| LOG_LEVEL | info | Log level (debug, info, warn, error) |

## Health Check

```bash
# gRPC health check
grpcurl -plaintext localhost:50052 grpc.health.v1.Health/Check

# HTTP health check
curl http://localhost:8081/health
```

## Development

### Generate Protobuf

```bash
make proto
```

### Run Tests

```bash
make test
```

### Lint

```bash
make lint
```

### Format

```bash
make format
```

## API Usage Examples

### Using grpcurl

```bash
# Search products
grpcurl -plaintext -d '{"query":"wireless","page":1,"page_size":10}' \
  localhost:50052 search.v1.SearchService/SearchProducts

# Get suggestions
grpcurl -plaintext -d '{"query":"head","limit":5}' \
  localhost:50052 search.v1.SearchService/SuggestProducts

# Index a product
grpcurl -plaintext -d '{"product_id":"prod-123"}' \
  localhost:50052 search.v1.SearchService/IndexProduct

# Reindex catalog
grpcurl -plaintext -d '{}' \
  localhost:50052 search.v1.SearchService/ReindexCatalog
```

### Using curl with gRPC-Web

```bash
curl -X POST http://localhost:50052/search.v1.SearchService/SearchProducts \
  -H "Content-Type: application/grpc-web-text" \
  -d '{"query":"wireless headphones","page":1,"page_size":20}'
```

## Kibana

Access Kibana at `http://localhost:5601` to explore the `products` index.

1. Go to **Stack Management > Index Patterns**
2. Create index pattern: `products`
3. Explore documents in **Discover**
