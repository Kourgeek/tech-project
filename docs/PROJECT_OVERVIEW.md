# HyperScale Marketplace — Project Overview

> Полное описание архитектуры, сервисов и технологий платформы HyperScale Marketplace.

---

## Table of Contents

1. [Architecture](#architecture)
2. [Services](#services)
3. [API Reference](#api-reference)
4. [Technology Stack](#technology-stack)
5. [Infrastructure](#infrastructure)
6. [Roadmap](#roadmap)

---

## Architecture

```
                            +-------------+
                            |  Frontend   |
                            |  (React)    |
                            +------+------+
                                   |
                                   | REST / HTTPS (port 8085)
                                   v
                    +-----------------------------+
                    |      BFF Service            |
                    |   (Backend for Frontend)    |
                    |  JWT / RateLimit / CORS     |
                    +-----------------------------+
                    /        |         |         \
                   /         |         |          \
                  v          v         v           v
        +------------+  +--------+  +-------+  +---------+
        | Catalog    |  | Auth   |  | Cart  |  | User    |
        | Service    |  | Svc    |  | Svc   |  | Service |
        +------------+  +--------+  +-------+  +---------+
               |           |          |           |
               v           v          v           v
        +------------+  +--------+  +-------+  +---------+
        | Search     |  | Order  |  |Payment|  |Notif.   |
        | Service    |  | Svc    |  | Svc   |  | Service |
        +------------+  +--------+  +-------+  +---------+
               |           |          |
               v           v          v
        +------------+  +--------+  +---------+
        | Seller     |  |Monitor-|  | CI/CD   |
        | Service    |  | ing    |  | Pipeline|
        +------------+  +--------+  +---------+
```

### Data Flow

```
1. User → BFF → Auth → JWT Token
2. User → BFF → Catalog → Products (cached in Redis)
3. User → BFF → Search → Elasticsearch
4. User → BFF → Cart → Redis
5. User → BFF → Order → Cart + Payment + Notification
6. Seller → BFF → Seller → Products → Catalog
```

---

## Services

### 1. Catalog Service
- **Location**: `projects/catalog-service/`
- **Language**: Go 1.21
- **Architecture**: gRPC + REST (Gin)
- **Database**: PostgreSQL 16 + Redis 7
- **Ports**: 50051 (gRPC), 8080 (REST)
- **Features**: Product CRUD, categories, brands, inventory management, image upload
- **Integration**: Search Service, Seller Service

### 2. Auth Service
- **Location**: `projects/auth-service/`
- **Language**: Go 1.21
- **Architecture**: REST (Gin)
- **Database**: PostgreSQL 16
- **Cache**: Redis 7 (sessions, JWT blacklist)
- **Ports**: 8083 (HTTP)
- **Features**: Registration, login, JWT, refresh tokens, password reset, OAuth2
- **Integration**: User Service, Notification Service

### 3. Search Service
- **Location**: `projects/search-service/`
- **Language**: Go 1.21
- **Architecture**: REST (Gin)
- **Database**: Elasticsearch 8.12.0 + Kibana
- **Ports**: 50052 (gRPC), 8082 (REST)
- **Features**: Full-text search, autocomplete, filters, aggregations
- **Integration**: Catalog Service (indexing)

### 4. Cart Service
- **Location**: `projects/cart-service/`
- **Language**: Go 1.21
- **Architecture**: REST (Gin) + gRPC
- **Database**: Redis 7
- **Ports**: 8081 (REST), 50053 (gRPC)
- **Features**: Cart CRUD, price calculation, quantity validation
- **Integration**: Catalog Service (price validation)

### 5. Order Service
- **Location**: `projects/order-service/`
- **Language**: Go 1.21
- **Architecture**: REST (Gin)
- **Database**: PostgreSQL 16
- **Ports**: 8084 (HTTP)
- **Features**: Order creation, status management, history
- **Integration**: Cart Service, Payment Service, Notification Service

### 6. Payment Service
- **Location**: `projects/payment-service/`
- **Language**: Go 1.21
- **Architecture**: REST (Gin)
- **Database**: PostgreSQL 16
- **Ports**: 8086 (HTTP)
- **Features**: Payment processing, Stripe integration, refunds, invoices
- **Integration**: Order Service, Notification Service

### 7. Notification Service
- **Location**: `projects/notification-service/`
- **Language**: Go 1.21
- **Architecture**: gRPC + REST
- **Database**: PostgreSQL 16
- **Cache**: Redis 7
- **Ports**: 50054 (gRPC), 8087 (HTTP)
- **Features**: Email, push notifications, notification preferences
- **Integration**: Order Service, Auth Service

### 8. User Service
- **Location**: `projects/user-service/`
- **Language**: Go 1.21
- **Architecture**: gRPC
- **Database**: PostgreSQL 16
- **Cache**: Redis 7
- **Ports**: 50051 (gRPC)
- **Features**: Profile CRUD, addresses, wishlist
- **Integration**: Auth Service, Catalog Service

### 9. Seller Service
- **Location**: `projects/seller-service/`
- **Language**: Go 1.21
- **Architecture**: REST (Gin) + gRPC
- **Database**: PostgreSQL 16
- **Cache**: Redis 7
- **Ports**: 8085 (HTTP), 9090 (gRPC)
- **Features**: Seller onboarding, KYC, product management, stats
- **Integration**: Auth Service, Catalog Service, Order Service

### 10. BFF Service
- **Location**: `projects/bff-service/`
- **Language**: Go 1.21
- **Architecture**: REST (Gin)
- **Cache**: Redis 7
- **Ports**: 8085 (HTTP)
- **Features**: API aggregation, JWT auth, rate limiting, CORS, caching
- **Integration**: All 9 services above

---

## API Reference

### BFF API (External)

| Method | Endpoint | Description | Auth |
|--------|----------|-------------|------|
| POST | /api/v1/auth/login | User login | No |
| POST | /api/v1/auth/register | User registration | No |
| GET | /api/v1/products | Browse products | No |
| GET | /api/v1/products/:id | Product details | No |
| GET | /api/v1/products/search | Search products | No |
| GET | /api/v1/cart | Get cart | JWT |
| POST | /api/v1/cart/items | Add to cart | JWT |
| PUT | /api/v1/cart/items/:productId | Update cart item | JWT |
| DELETE | /api/v1/cart/items/:productId | Remove from cart | JWT |
| POST | /api/v1/orders | Create order (checkout) | JWT |
| GET | /api/v1/orders | Order history | JWT |
| GET | /api/v1/orders/:id | Order details | JWT |
| GET | /api/v1/users/me | User profile | JWT |
| GET | /api/v1/sellers/:id | Seller profile | No |
| GET | /api/v1/notifications | User notifications | JWT |

### Catalog gRPC API

| Method | Request | Response |
|--------|---------|----------|
| GetProduct | GetProductRequest | Product |
| GetProducts | GetProductsRequest | ProductsList |
| CreateProduct | CreateProductRequest | Product |
| UpdateProduct | UpdateProductRequest | Product |
| DeleteProduct | DeleteProductRequest | Empty |
| SearchProducts | SearchProductsRequest | ProductsList |

### Auth REST API

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/v1/auth/register | Register new user |
| POST | /api/v1/auth/login | Login |
| POST | /api/v1/auth/refresh | Refresh token |
| POST | /api/v1/auth/logout | Logout |
| POST | /api/v1/auth/forgot-password | Send reset email |
| POST | /api/v1/auth/reset-password | Reset password |

---

## Technology Stack

| Layer | Technology |
|-------|-----------|
| **Language** | Go 1.21 |
| **Framework** | Gin (REST), gRPC |
| **Databases** | PostgreSQL 16, Redis 7, Elasticsearch 8 |
| **Communication** | gRPC (internal), REST (external) |
| **Containerization** | Docker, Docker Compose |
| **Orchestration** | Kubernetes (Helm) |
| **CI/CD** | GitLab CI/CD |
| **Monitoring** | Prometheus, Grafana |
| **Search** | Elasticsearch 8.12.0 |
| **Testing** | Go test, testcontainers |
| **Linting** | golangci-lint |
| **Security** | Trivy, JWT, OAuth2 |

---

## Infrastructure

### Services Overview

| Service | Port | Database | Cache | Status |
|---------|------|----------|-------|--------|
| Catalog | 50051 (gRPC), 8080 (REST) | PostgreSQL 16 | Redis 7 | done |
| Auth | 8083 | PostgreSQL 16 | Redis 7 | done |
| Search | 50052 (gRPC), 8082 (REST) | Elasticsearch 8 | — | done |
| Cart | 8081 (REST), 50053 (gRPC) | — | Redis 7 | done |
| Order | 8084 | PostgreSQL 16 | — | done |
| Payment | 8086 | PostgreSQL 16 | — | done |
| Notification | 50054 (gRPC), 8087 (HTTP) | PostgreSQL 16 | Redis 7 | done |
| User | 50051 (gRPC) | PostgreSQL 16 | Redis 7 | done |
| Seller | 8085 (HTTP), 9090 (gRPC) | PostgreSQL 16 | Redis 7 | done |
| BFF | 8085 (HTTP) | — | Redis 7 | done |
| Monitoring | 9090 (Prom), 3000 (Grafana) | — | — | done |

### Quick Start Commands

```bash
# Start all services
docker-compose up -d

# Start monitoring
cd monitoring && docker-compose up -d

# Start tests
cd tests && docker-compose -f docker-compose.test.yml up -d

# Stop everything
docker-compose down -v
```

---

## Roadmap

### Completed (MVP)
- [x] Catalog Service
- [x] Auth Service
- [x] Search Service
- [x] Cart Service
- [x] Order Service
- [x] Payment Service
- [x] Notification Service
- [x] User Service
- [x] Seller Service
- [x] BFF Service
- [x] Monitoring & Observability
- [x] Integration Tests
- [x] CI/CD Pipeline

### Next Steps
1. **Seller Portal** — web interface for sellers
2. **Review System** — product reviews and ratings
3. **Recommendation Engine** — ML-based product recommendations
4. **Shipping Service** — delivery tracking and logistics
5. **Multi-language Support** — i18n for global market
6. **Mobile Apps** — iOS and Android clients
7. **Analytics Dashboard** — business intelligence
8. **A/B Testing Platform** — conversion optimization

---

## Contact

For questions, contributions, or support:
- **Repository**: `C:\Users\andre\Desktop\basic_project\`
- **Documentation**: `docs/`
- **Deployment Guide**: `docs/DEPLOYMENT_GUIDE.md`
- **ROADMAP**: `ROADMAP.md`
