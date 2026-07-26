# Catalog Service

Product, Category, and Brand management microservice for HyperScale Marketplace.

## Tech Stack

| Component | Technology |
|-----------|-----------|
| Language | Go 1.21 |
| HTTP Framework | Gin |
| RPC | gRPC (protobuf) |
| Database | PostgreSQL 16 (pgx pool + GORM) |
| Cache | Redis 7 |
| Observability | Prometheus metrics, JSON logging |

## Architecture

```
┌─────────────┐     ┌─────────────┐
│  REST API   │     │   gRPC      │
│  (Gin)      │     │  (protobuf) │
│  :8080      │     │  :50051     │
└──────┬──────┘     └──────┬──────┘
       │                    │
       └────────┬───────────┘
                │
     ┌──────────┼──────────┐
     │          │          │
     v          v          v
  Handler    Service    Middleware
     │          │          │
     └──────────┼──────────┘
                │
     ┌──────────┼──────────┐
     │          │          │
     v          v          v
  Repository  Cache      Auth
     │          │
     v          v
  PostgreSQL  Redis
```

## Quick Start

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- PostgreSQL 16 (or use docker-compose)
- Redis 7 (or use docker-compose)

### Run with Docker

```bash
# Start all services (catalog + postgres + redis)
make docker-up

# View logs
make docker-logs

# Stop services
make docker-down
```

### Run Locally

```bash
# Build
make build

# Run (requires local PostgreSQL on :5432 and Redis on :6379)
make run

# Run with custom DB config
DB_HOST=localhost DB_PORT=5432 DB_USER=postgres DB_PASSWORD=postgres DB_NAME=catalog_db make run
```

### Database Migrations

```bash
# Apply migrations
make migrate-up

# Rollback migrations
make migrate-down
```

## API Reference

### REST API (port 8080)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| GET | `/metrics` | Prometheus metrics |
| GET | `/api/v1/categories` | List categories |
| GET | `/api/v1/categories/tree` | Get category tree |
| GET | `/api/v1/categories/active` | Get active categories |
| GET | `/api/v1/categories/:id` | Get category by ID |
| POST | `/api/v1/categories` | Create category |
| PATCH | `/api/v1/categories/:id` | Update category |
| DELETE | `/api/v1/categories/:id` | Soft delete category |
| GET | `/api/v1/products` | List products |
| GET | `/api/v1/products/:id` | Get product by ID |
| GET | `/api/v1/products/sku/:sku` | Get product by SKU |
| GET | `/api/v1/products/:id/similar` | Get similar products |
| POST | `/api/v1/products` | Create product |
| PATCH | `/api/v1/products/:id` | Update product |
| DELETE | `/api/v1/products/:id` | Soft delete product |
| GET | `/api/v1/tags` | List tags |
| GET | `/api/v1/tags/search` | Search tags |
| GET | `/api/v1/tags/:id` | Get tag by ID |
| POST | `/api/v1/tags` | Create tag |
| PATCH | `/api/v1/tags/:id` | Update tag |
| DELETE | `/api/v1/tags/:id` | Delete tag |

### gRPC

Proto file: `proto/catalog/v1/catalog.proto`

Service: `catalog.v1.CatalogService`

Methods: `CreateCategory`, `UpdateCategory`, `DeleteCategory`, `GetCategory`, `ListCategories`, `GetCategoryTree`, `CreateProduct`, `UpdateProduct`, `DeleteProduct`, `GetProduct`, `ListProducts`, `CreateTag`, `UpdateTag`, `DeleteTag`, `GetTag`, `ListTags`

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `GRPC_PORT` | `50051` | gRPC server port |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `catalog` | PostgreSQL user |
| `DB_PASSWORD` | `catalog` | PostgreSQL password |
| `DB_NAME` | `catalog` | PostgreSQL database |
| `DB_SSL_MODE` | `disable` | PostgreSQL SSL mode |
| `REDIS_HOST` | `localhost` | Redis host |
| `REDIS_PORT` | `6379` | Redis port |
| `REDIS_PASSWORD` | `""` | Redis password |
| `REDIS_DB` | `0` | Redis database |
| `LOG_LEVEL` | `info` | Log level (debug/info/warn/error) |

See `.env.example` for reference.

## Makefile Targets

| Target | Description |
|--------|-------------|
| `make build` | Build binary to `bin/catalog-service` |
| `make run` | Run the service |
| `make test` | Run all tests |
| `make test-unit` | Run unit tests |
| `make test-integration` | Run integration tests |
| `make test-coverage` | Run tests with coverage report |
| `make lint` | Run golangci-lint |
| `make format` | Format code with go fmt |
| `make tidy` | Tidy go.mod |
| `make clean` | Clean build artifacts |
| `make docker-build` | Build Docker image |
| `make docker-up` | Start docker-compose services |
| `make docker-down` | Stop docker-compose services |
| `make docker-logs` | Follow docker-compose logs |
| `make migrate-up` | Apply database migrations |
| `make migrate-down` | Rollback database migrations |

## Project Structure

```
projects/catalog-service/
├── cmd/
│   └── server/
│       └── main.go          # Application entry point
├── internal/
│   ├── cache/               # Redis cache layer
│   ├── config/              # Configuration loader
│   ├── database/            # DB connection & migrations
│   │   └── migrations/      # SQL migration files
│   ├── handler/             # HTTP/gRPC handlers
│   ├── middleware/          # Logging, metrics, panic recovery
│   ├── model/               # Domain models
│   ├── repository/          # Database repositories
│   ├── router/              # HTTP router setup (Gin)
│   └── service/             # Business logic
├── openapi/
│   └── spec.yaml            # OpenAPI 3.0 specification
├── proto/
│   ├── catalog/v1/          # Protobuf definitions
│   └── gen/                 # Generated Go code
├── scripts/
│   └── migrate.sh           # Migration runner
├── tests/
│   ├── unit/                # Unit tests
│   └── integration/         # Integration tests
├── config.yaml              # Default configuration
├── docker-compose.yml       # Docker services
├── Dockerfile               # Multi-stage Docker build
├── go.mod / go.sum          # Go dependencies
├── Makefile                 # Build automation
├── module.yaml              # Service metadata
└── .env.example             # Environment variables template
```

## Quality Gates

- **Code coverage**: Target >= 80%
- **Linting**: golangci-lint (configured via `.mockery.yaml`)
- **Testing**: Unit + integration test structure in place
- **Docker**: Multi-stage build, non-root user, health check

## Related Services

- **Auth Service** (TASK-006) — JWT authentication, needed for catalog management
- **Search Service** (TASK-004) — Text search across products
- **BFF-Frontend** (TASK-007) — Consumes catalog API for product listing
