# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0-MVP] — 2026-07-26

### MVP Complete

**Final MVP Statistics:**
- 16/16 core tasks completed (TASK-001 through TASK-016)
- 10 microservices deployed and integrated
- 136 Go source files, 24,479 lines of Go code
- Full CI/CD pipeline (lint → test → build → security scan)
- Monitoring stack (Prometheus + Grafana)
- End-to-end integration test suite across all services

### Added
- **MVP Complete Release** — All core marketplace functionality delivered
- Marketplace MVP platform with catalog browsing, authentication, search, cart, orders, payments, notifications, user profiles, seller onboarding, and BFF aggregation layer
- Infrastructure: GitLab CI/CD, Prometheus/Grafana monitoring, Docker Compose orchestration
- Integration test suite covering all service interactions via testcontainers
- OpenAPI 3.0 specifications for all REST services, gRPC proto definitions for gRPC services

---

## [Unreleased]

### Added
- **CI/CD Pipeline** (`infra/cicd/`, `.gitlab-ci.yml`)
  - GitLab CI/CD pipeline with lint, test, build, and security scan stages
  - Docker image build and push for all microservices
  - Automated integration test execution in CI
  - Environment-based deployment (staging → production)
  - Security scanning (golangci-lint, dependency checks)
  - Multi-stage Dockerfiles for optimized builds
- **Integration Tests** (`projects/integration-tests/`)
  - End-to-end test suite across all microservices
  - Go test + testcontainers framework
  - Infrastructure: PostgreSQL, Redis, Kafka (Docker Compose test containers)
  - Coverage: Catalog, Auth, Search, Cart, Order, Payment, Notification, User, Seller, BFF services
  - Test Types: Service integration tests, cross-service flow tests, API contract tests
  - CI Ready: Configured for GitLab CI pipeline execution
- **Monitoring Stack** (`monitoring/`)
  - Prometheus + Grafana monitoring infrastructure
  - Prometheus configuration for all microservices metrics collection
  - Grafana dashboards for service health, latency, error rates, and throughput
  - Alerting rules for critical service states
  - Docker Compose integration for local development and testing
- **BFF Service** (`projects/bff-service/`)
  - Go 1.21 microservice for frontend aggregation
  - REST API (Gin, port 8091)
  - PostgreSQL 16 integration via pgx pool and GORM
  - Redis 7 for session state and response caching
  - Unified API endpoints for BFF-Frontend
  - Response composition from multiple microservices (Catalog, Search, Cart, Auth, User, Seller)
  - Rate limiting and request batching
  - OpenAPI 3.0 specification (`openapi/spec.yaml`)
  - Dockerfile + docker-compose.yml (service + postgres + redis)
  - Unit and integration test structure
  - Data Model: Cached responses in Redis (TTL configurable); session state in Redis

- **Search Service** (`projects/search-service/`)
  - Go 1.21 microservice for product text search
  - PostgreSQL 16 full-text search integration via pgx pool and GORM
  - Redis 7 caching layer
  - Search by product name, description, category, brand, and tags
  - Pagination support
  - OpenAPI 3.0 specification (`openapi/spec.yaml`)
  - Dockerfile + docker-compose.yml
  - Unit and integration test structure
- **Auth Service** (`projects/auth-service/`)
  - Go 1.21 microservice for authentication and authorization
  - JWT access + refresh token management with rotation
  - OAuth2 (authorization code flow, client credentials flow)
  - User registration, login, and profile management
  - PostgreSQL 16 integration via pgx pool and GORM
  - Redis 7 for token blacklist and rate limiting
  - OpenAPI 3.0 specification (`openapi/spec.yaml`)
  - SQL migrations (users, oauth_clients, oauth_authorization_codes, oauth_access_tokens, oauth_refresh_tokens, token_blacklist)
  - Dockerfile + docker-compose.yml
  - Unit and integration test structure
- **Order Service** (`projects/order-service/`)
  - Go 1.21 microservice for order lifecycle management
  - gRPC API (OrderService) — order placement, status transitions, order history
  - PostgreSQL 16 integration via pgx pool and GORM
  - Redis 7 for idempotency keys and order state caching
  - Status flow: pending → confirmed → paid → shipped → delivered
  - Integration with Cart Service (checkout), Catalog Service (product lookup), Auth Service (user identity)
  - gRPC proto definitions (`proto/order/v1/order.proto`)
  - Dockerfile + docker-compose.yml (service + postgres + redis)
  - Unit and integration test structure
  - Order idempotency keys with 1h TTL in Redis
- **Cart Service** (`projects/cart-service/`)
  - Go 1.21 microservice for persistent shopping cart
  - gRPC API (CartService) — 7 RPCs for cart operations
  - Redis 7 persistence (cart items as JSON in Redis hashes)
  - Cart CRUD, save for later, move to saved items
  - Product validation via Catalog Service (pricing & availability)
  - gRPC proto definitions (`proto/cart/v1/cart.proto`)
  - Dockerfile + docker-compose.yml (service + redis)
  - Unit and integration test structure
  - Cart TTL: 24h; saved items TTL: 30d
- **Catalog Service** (`projects/catalog-service/`)
  - Go 1.21 microservice for product, category, and brand management
  - Dual API: REST (Gin, port 8080) + gRPC (port 50051)
  - PostgreSQL 16 integration via pgx pool and GORM
  - Redis 7 caching layer
  - OpenAPI 3.0 specification (`openapi/spec.yaml`)
  - gRPC proto definitions (`proto/catalog/v1/catalog.proto`)
  - SQL migrations (categories, tags, products)
  - Dockerfile (multi-stage build) + docker-compose.yml
  - Unit and integration test structure
  - Makefile with build, test, docker, and migration targets
  - Prometheus metrics endpoint (`/metrics`)
  - Health check endpoint (`/health`)
  - Logging middleware, panic recovery middleware
  - Brand management (CRUD)
- **Payment Service** (`projects/payment-service/`)
  - Go 1.21 microservice for payment processing
  - REST API (Gin, port 8087)
  - PostgreSQL 16 integration via pgx pool and GORM
  - Redis 7 for payment idempotency keys and session state
  - Payment gateway integration (Stripe / PayPal)
  - Payment processing, refund handling, status tracking
  - OpenAPI 3.0 specification (`openapi/spec.yaml`)
  - SQL migrations for payment records
  - Dockerfile + docker-compose.yml (service + postgres + redis)
  - Unit and integration test structure
  - Integration with Order Service (payment confirmation) and Auth Service (user identity)
- **Notification Service** (`projects/notification-service/`)
  - Go 1.21 microservice for email & push notifications
  - REST API (Gin, port 8088)
  - PostgreSQL 16 integration via pgx pool and GORM
  - Redis 7 for notification queue and deduplication
  - Email notifications (order confirmation, payment status, account updates)
  - Push notification support
  - Notification preferences and notification history
  - OpenAPI 3.0 specification (`openapi/spec.yaml`)
  - Dockerfile + docker-compose.yml (service + postgres + redis)
  - Unit and integration test structure
  - Integration with Order Service (order confirmation), Payment Service (payment status), Auth Service (user preferences)
- **User Service** (`projects/user-service/`)
  - Go 1.21 microservice for user registration & profile management
  - REST API (Gin, port 8089)
  - PostgreSQL 16 integration via pgx pool and GORM
  - Redis 7 for user sessions and profile caching
  - User registration, login, profile CRUD
  - Address management (shipping/billing addresses)
  - User preferences storage
  - OpenAPI 3.0 specification (`openapi/spec.yaml`)
  - SQL migrations (users, profiles, addresses, preferences)
  - Dockerfile + docker-compose.yml (service + postgres + redis)
  - Unit and integration test structure
  - Integration with Auth Service (user identity), Notification Service (preference sync)
  - Data Model: User profiles in PostgreSQL; sessions in Redis (TTL 24h)
- **Seller Service** (`projects/seller-service/`)
  - Go 1.21 microservice for seller onboarding & portal API
  - REST API (Gin, port 8090)
  - PostgreSQL 16 integration via pgx pool and GORM
  - Redis 7 for seller sessions and KYC state caching
  - Seller onboarding with KYC verification flow
  - Product listing management (CRUD)
  - Seller profile CRUD and store configuration
  - OpenAPI 3.0 specification (`openapi/spec.yaml`)
  - SQL migrations (sellers, kyc_records, store_configs)
  - Dockerfile + docker-compose.yml (service + postgres + redis)
  - Unit and integration test structure
  - Integration with Auth Service (seller identity), User Service (profile linkage), Catalog Service (product listing)
  - Data Model: Seller profiles in PostgreSQL; KYC state in Redis (TTL 24h)

## [0.1.0] — 2026-07-26

### Added
- Project scaffolding
- ROADMAP.md (3-phase plan: MVP, Transactions, Scale)
- SPECIFICATION_SDD.md (architecture specification)
- PROJECT_MAP.md (service registry)
- infra/ (GitLab, monitoring, CI/CD)
- .gitlab-ci.yml (CI pipeline templates)
- Makefile (root-level)
- docker-compose.yml (root-level)
