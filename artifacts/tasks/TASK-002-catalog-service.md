---
id: TASK-002
title: Catalog Service — Core Implementation
type: task
status: todo
version: 0.1.0
created: 2026-07-26
updated: 2026-07-26
owner: andre
agent: orchestrator
branch: feature/TASK-002-catalog-service
gitlab_issue: ""
gitlab_mr: ""
related_requirements:
  - REQ-010
  - REQ-011
  - REQ-012
related_tests: []
---

# TASK-002 — Catalog Service: Core Implementation

## 1. Context

Catalog Service is the **first service** to be implemented in Phase 1 (MVP Foundation). It provides the product and category data layer that all other services depend on:

- **Search Service** (TASK-004) indexes products from Catalog.
- **Cart Service** (TASK-010) reads product details via Catalog.
- **BFF-Frontend** (TASK-007) displays catalog data to users.
- **Pricing Service** (TASK-016) reads product base prices.

This is a **critical-path** task — delays here block Phase 1 and Phase 2.

## 2. Goal

Implement a production-ready Catalog Service that:

1. Manages products with full CRUD operations.
2. Manages categories with a hierarchical tree (depth >= 3).
3. Supports product tagging and attribute storage.
4. Exposes a well-documented REST API (OpenAPI spec).
5. Stores data in PostgreSQL with proper indexing.
6. Implements caching with Redis for hot product queries.
7. Passes all quality gates (lint, typecheck, unit, integration, security).

## 3. Scope

### In scope

- **Product entity** with fields:
  - `id` (UUID), `seller_id` (UUID FK), `name`, `description`, `sku`, `base_price` (decimal), `currency` (ISO 4217), `status` (draft/published/archived), `created_at`, `updated_at`
  - `attributes` (JSONB) for flexible product attributes (color, size, material, etc.)
  - `images` (JSONB array) for product image URLs
- **Category entity** with fields:
  - `id` (UUID), `name`, `slug`, `parent_id` (UUID FK, nullable), `level` (int), `path` (text, e.g., `/electronics/phones/smartphones/`)
  - `is_active` (bool)
- **Tag entity** with fields:
  - `id` (UUID), `name` (unique), `slug` (unique)
- **Product-Category** many-to-many relationship.
- **Product-Tag** many-to-many relationship.
- **REST API endpoints** (OpenAPI spec required):
  - `GET /api/v1/categories` — list categories (with tree structure, pagination, filters)
  - `GET /api/v1/categories/{id}` — get category detail with children
  - `GET /api/v1/categories/tree` — full category tree
  - `POST /api/v1/categories` — create category (admin/seller)
  - `PATCH /api/v1/categories/{id}` — update category
  - `DELETE /api/v1/categories/{id}` — soft delete category
  - `GET /api/v1/products` — list products (pagination, filters: category_id, tag_ids, min_price, max_price, status, seller_id)
  - `GET /api/v1/products/{id}` — get product detail
  - `POST /api/v1/products` — create product (seller)
  - `PATCH /api/v1/products/{id}` — update product
  - `DELETE /api/v1/products/{id}` — soft delete product
  - `GET /api/v1/products/{id}/similar` — get similar products (by category/tags)
  - `GET /api/v1/tags` — list tags
  - `GET /api/v1/tags/search?q=` — search tags
- **Database migrations** (PostgreSQL) with:
  - Proper indexes on `products(sku)`, `products(status)`, `products(seller_id)`, `categories(path)`, `categories(parent_id)`
  - Full-text search index on `products(name, description)`
  - Foreign key constraints with ON DELETE CASCADE / SET NULL
- **Redis caching**:
  - Cache product detail (TTL: 5 min)
  - Cache category tree (TTL: 10 min)
  - Cache invalidation on product/category update
- **OpenAPI 3.0 specification** in `projects/catalog-service/openapi/spec.yaml`
- **Unit tests** for service layer (>= 80% line coverage)
- **Integration tests** for API endpoints (>= 80% line coverage)
- **Dockerfile** for the service
- **Health check** endpoint: `GET /health`
- **Structured logging** (JSON format)
- **Metrics** (Prometheus exposition format): request count, latency, cache hit rate

### Out of scope

- Image upload/storage (handled by MinIO in a future task)
- Product search/relevance (handled by Search Service, TASK-004)
- Dynamic pricing (handled by Pricing Service, TASK-016)
- Inventory management (handled by Inventory Service, TASK-014)
- Review/rating data (handled by Review-Rating Service, TASK-022)
- Admin approval workflow (deferred to Phase 3)
- Multi-language support (deferred to Phase 3)

## 4. Acceptance Criteria

- [ ] Product CRUD endpoints pass all integration tests (100% endpoint coverage)
- [ ] Category tree API returns correct hierarchy for depth >= 3
- [ ] Tag search returns correct fuzzy matches
- [ ] OpenAPI spec is valid and documents all endpoints
- [ ] PostgreSQL migrations are reversible (up + down)
- [ ] Redis cache hit rate >= 60% under simulated load
- [ ] Unit tests: line coverage >= 80%, branch >= 70%, function >= 85%
- [ ] Integration tests: all API endpoints tested with valid and invalid inputs
- [ ] Docker image builds successfully
- [ ] Health check returns 200 OK with service status
- [ ] Prometheus metrics endpoint accessible at `/metrics`
- [ ] Security scan: 0 critical, 0 high findings
- [ ] Lint and typecheck pass
- [ ] Documentation: README with API usage examples

## 5. Technical Specifications

### 5.1. Technology Stack

| Component | Choice | Justification |
|---|---|---|
| Language | Go 1.21+ | High performance, low latency, strong concurrency |
| Web Framework | Gin or Fiber | Lightweight, fast HTTP router |
| ORM | GORM or sqlx | GORM for rapid development; sqlx for query precision |
| Database | PostgreSQL 16 | Relational data, JSONB for attributes |
| Cache | Redis 7 | Fast key-value store for caching |
| Message Broker | Kafka | Event publishing for catalog changes (future) |
| Config | Viper | Multi-source configuration (env, file, flags) |
| Logging | zerolog | Fast, structured JSON logging |
| Metrics | prometheus/client_golang | Standard Go metrics library |
| OpenAPI | swaggo/swag | Go-native OpenAPI generation |
| Testing | testify | Standard Go testing framework |

### 5.2. Database Schema (PostgreSQL)

```sql
-- Categories
CREATE TABLE categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL UNIQUE,
    parent_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    level INT NOT NULL DEFAULT 0,
    path TEXT NOT NULL DEFAULT '/',
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_categories_path ON categories(path);
CREATE INDEX idx_categories_parent ON categories(parent_id);
CREATE INDEX idx_categories_slug ON categories(slug);

-- Tags
CREATE TABLE tags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    slug VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Products
CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    seller_id UUID NOT NULL REFERENCES sellers(id) ON DELETE CASCADE,
    name VARCHAR(500) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    sku VARCHAR(100) NOT NULL UNIQUE,
    base_price DECIMAL(15, 2) NOT NULL CHECK (base_price >= 0),
    currency VARCHAR(3) NOT NULL DEFAULT 'USD',
    attributes JSONB NOT NULL DEFAULT '{}',
    images JSONB NOT NULL DEFAULT '[]',
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_products_seller ON products(seller_id);
CREATE INDEX idx_products_status ON products(status);
CREATE INDEX idx_products_sku ON products(sku);
CREATE INDEX idx_products_attributes ON products USING gin(attributes);
CREATE INDEX idx_products_search ON products USING gin(to_tsvector('english', name || ' ' || description));

-- Product-Category junction
CREATE TABLE product_categories (
    product_id UUID REFERENCES products(id) ON DELETE CASCADE,
    category_id UUID REFERENCES categories(id) ON DELETE CASCADE,
    PRIMARY KEY (product_id, category_id)
);

-- Product-Tag junction
CREATE TABLE product_tags (
    product_id UUID REFERENCES products(id) ON DELETE CASCADE,
    tag_id UUID REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (product_id, tag_id)
);
```

### 5.3. Project Structure

```
projects/catalog-service/
├── PROJECT.md
├── module.yaml
├── README.md
├── Dockerfile
├── Makefile
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── database/
│   │   ├── postgres.go
│   │   └── migrations/
│   │       ├── 001_create_categories.up.sql
│   │       ├── 001_create_categories.down.sql
│   │       ├── 002_create_tags.up.sql
│   │       ├── 002_create_tags.down.sql
│   │       ├── 003_create_products.up.sql
│   │       └── 003_create_products.down.sql
│   ├── cache/
│   │   └── redis.go
│   ├── handler/
│   │   ├── category_handler.go
│   │   ├── product_handler.go
│   │   └── tag_handler.go
│   ├── model/
│   │   ├── category.go
│   │   ├── product.go
│   │   └── tag.go
│   ├── repository/
│   │   ├── category_repository.go
│   │   ├── product_repository.go
│   │   └── tag_repository.go
│   ├── service/
│   │   ├── category_service.go
│   │   ├── product_service.go
│   │   └── tag_service.go
│   ├── middleware/
│   │   ├── logging.go
│   │   ├── metrics.go
│   │   └── panic_recovery.go
│   └── router/
│       └── router.go
├── openapi/
│   └── spec.yaml
├── tests/
│   ├── unit/
│   │   ├── product_service_test.go
│   │   ├── category_service_test.go
│   │   └── tag_service_test.go
│   └── integration/
│       ├── product_api_test.go
│       ├── category_api_test.go
│       └── tag_api_test.go
├── scripts/
│   └── migrate.sh
└── artifacts/
    └── (project-specific artifacts)
```

### 5.4. API Response Examples

**GET /api/v1/products**

Response (200 OK):
```json
{
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "seller_id": "660e8400-e29b-41d4-a716-446655440001",
      "name": "Wireless Bluetooth Headphones",
      "description": "Premium noise-cancelling headphones with 30h battery",
      "sku": "WBH-001",
      "base_price": 99.99,
      "currency": "USD",
      "status": "published",
      "categories": [
        { "id": "cat-001", "name": "Electronics", "slug": "electronics" },
        { "id": "cat-002", "name": "Audio", "slug": "electronics/audio" }
      ],
      "tags": [
        { "id": "tag-001", "name": "wireless", "slug": "wireless" },
        { "id": "tag-002", "name": "bluetooth", "slug": "bluetooth" }
      ],
      "created_at": "2026-07-26T10:00:00Z",
      "updated_at": "2026-07-26T10:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "per_page": 20,
    "total": 150,
    "total_pages": 8
  }
}
```

**GET /api/v1/categories/tree**

Response (200 OK):
```json
{
  "data": [
    {
      "id": "cat-001",
      "name": "Electronics",
      "slug": "electronics",
      "level": 0,
      "path": "/electronics/",
      "children": [
        {
          "id": "cat-002",
          "name": "Audio",
          "slug": "electronics/audio",
          "level": 1,
          "path": "/electronics/audio/",
          "children": [
            {
              "id": "cat-003",
              "name": "Headphones",
              "slug": "electronics/audio/headphones",
              "level": 2,
              "path": "/electronics/audio/headphones/",
              "children": []
            }
          ]
        }
      ]
    }
  ]
}
```

## 6. Required Agents

- **orchestrator** — coordinate task execution
- **analyst** — clarify requirements, acceptance criteria
- **developer** — implement code, architecture, API design
- **tester** — write and run tests, generate test reports
- **devops** — Dockerfile, CI integration

## 7. Required Skills

| Skill | ID | Purpose |
|---|---|---|
| architecture_designer | SKL-DEV-001 | Service architecture design |
| code_generator | SKL-DEV-002 | Go code generation |
| api_designer | SKL-DEV-004 | OpenAPI spec design |
| dockerfile_generator | SKL-OPS-001 | Dockerfile generation |
| test_case_generator | SKL-TST-001 | Test case generation |
| unit_test_writer | SKL-TST-002 | Unit test implementation |
| code_reviewer | SKL-DEV-003 | Code review |

## 8. Implementation Steps

1. **Setup** — Create project structure, `module.yaml`, `PROJECT.md`, `README.md`
2. **Database** — Write migrations, set up PostgreSQL connection, implement repositories
3. **Service Layer** — Implement product, category, and tag services
4. **API Handlers** — Implement HTTP handlers for all endpoints
5. **OpenAPI Spec** — Generate OpenAPI 3.0 specification
6. **Caching** — Implement Redis caching layer
7. **Middleware** — Add logging, metrics, panic recovery
8. **Tests** — Write unit and integration tests
9. **Docker** — Create Dockerfile and docker-compose for local dev
10. **Review & Refine** — Code review, fix issues, validate quality gates

## 9. Test Evidence

- [ ] Unit tests: product_service_test.go — CRUD operations, price validation, status transitions
- [ ] Unit tests: category_service_test.go — tree building, path computation, hierarchy validation
- [ ] Unit tests: tag_service_test.go — tag creation, deduplication, search
- [ ] Integration tests: product_api_test.go — all product endpoints with valid/invalid inputs
- [ ] Integration tests: category_api_test.go — tree API, depth validation
- [ ] Integration tests: tag_api_test.go — CRUD and search
- [ ] Docker build passes
- [ ] Health check responds 200
- [ ] Metrics endpoint responds at /metrics

## 10. Definition of Done

- [ ] MR/PR created from `feature/TASK-002-catalog-service`
- [ ] CI pipeline green (lint, typecheck, unit, integration, security)
- [ ] Code review approved by at least 1 reviewer
- [ ] All acceptance criteria checked off
- [ ] Test report created in `artifacts/test-reports/`
- [ ] Artifact status set to `done`
- [ ] CHANGELOG.md updated
- [ ] PROJECT_MAP.md updated with catalog-service status

## 11. Related Tasks

| Task | Relation |
|---|---|
| TASK-004 | Search Service — indexes catalog products |
| TASK-008 | Infrastructure — CI/CD pipeline for catalog service |
| TASK-010 | Cart Service — reads product data from catalog |
| TASK-016 | Pricing Service — reads base prices from catalog |
| TASK-019 | Order Service — references product IDs from catalog |

## 12. Risks & Mitigations

| Risk | Mitigation |
|---|---|
| Complex category tree queries | Use materialized path pattern (path column) for efficient hierarchy queries |
| Large product attribute payloads | Limit JSONB size; add validation in repository layer |
| Cache invalidation consistency | Use write-through caching with explicit invalidation on mutations |
| SKU uniqueness conflicts | Implement pre-check before insert; handle unique violation gracefully |
