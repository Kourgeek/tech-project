# BFF Service (TASK-012)

Backend-for-Frontend aggregation service for the Marketplace platform. Built with Go (Gin framework), gRPC clients, and Redis caching.

## Architecture

```
                    +-----------+
                    | Frontend  |
                    +-----+-----+
                          |
                          | REST / JSON
                          v
              +-----------------------+
              |    BFF Service       |
              |  (port 8085)         |
              |                       |
              |  +----------------+   |
              |  | Middleware:    |   |
              |  | - JWT Auth     |   |
              |  | - Rate Limit   |   |
              |  | - CORS         |   |
              |  | - Request Log  |   |
              |  +----------------+   |
              |                       |
              |  +----------------+   |
              |  | Redis Cache    |   |
              |  | (aggregated    |   |
              |  |  responses)    |   |
              |  +----------------+   |
              +-----------------------+
                     /    |    \    \
                    /     |     \    \
          gRPC /     /      |      \     \
                  /       |       \     \
    +-----------+  +-----+--+  +----+---+  +----------+
    | Catalog   |  | Auth  |  | Cart   |  | Order    |
    | Service   |  |       |  |        |  | Service  |
    +-----------+  +-------+  +--------+  +----------+
         |            |          |           |
    +-----------+  +-------+  +--------+  +----------+
    | Search    |  |User   |  |Payment |  |Notification
    | Service   |  |Svc   |  |Svc     |  |Svc       |
    +-----------+  +-------+  +--------+  +----------+
                                       |
                                +-----------+
                                | Seller   |
                                | Service  |
                                +-----------+
```

## Quick Start

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- Redis (optional, for caching)

### Local Development

```bash
# Copy environment file
cp .env.example .env

# Build
make build

# Run
make run
```

### Docker Compose

```bash
# Start BFF + Redis
make docker-up

# Stop
make docker-down
```

### Environment Variables

See `.env.example` for all configuration options.

## API Reference

OpenAPI spec: [docs/openapi/bff.yaml](docs/openapi/bff.yaml)

### Endpoints

#### Auth (public)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/auth/login` | User login |
| POST | `/api/v1/auth/register` | User registration |

#### Products (public)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/products?query=&category=&brand=&min_price=&max_price=&sort=&page=&size=` | Product catalog |
| GET | `/api/v1/products/:id` | Product details |

#### Cart (authenticated)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/cart` | Get user cart |
| POST | `/api/v1/cart/items` | Add item to cart |

#### Orders (authenticated)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/orders` | Create order (checkout) |
| GET | `/api/v1/orders` | Order history |
| GET | `/api/v1/checkout/:orderId/status` | Order status |

#### User (authenticated)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/users/me` | User profile + addresses + wishlist |

#### Seller (public)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/sellers/:id` | Seller profile + products |

#### Notifications (authenticated)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/notifications` | User notifications |

#### Health

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/ready` | Readiness check |

## Request/Response Examples

### Login

```bash
curl -X POST http://localhost:8085/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

Response:
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "dGhpcyBpcyBhIHJlZnJlc2g...",
  "token_type": "bearer",
  "expires_in": 3600
}
```

### Get Products

```bash
curl "http://localhost:8085/api/v1/products?query=headphones&category=electronics&sort=price_asc&page=1&size=20"
```

Response:
```json
{
  "products": [
    {
      "id": "prod_001",
      "name": "Wireless Headphones Pro",
      "description": "Premium noise-cancelling headphones",
      "price": 299.99,
      "currency": "USD",
      "category": "electronics",
      "brand": "Sony",
      "quantity": 50,
      "image_url": "https://cdn.example.com/headphones.jpg",
      "avg_rating": 4.5,
      "review_count": 128,
      "seller_id": "seller_001",
      "seller_name": "TechStore",
      "is_active": true,
      "created_at": 1700000000
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 1,
    "total_pages": 1
  }
}
```

### Create Order (Checkout)

```bash
curl -X POST http://localhost:8085/api/v1/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "cart_id": "cart_abc123",
    "shipping_address": {
      "full_name": "John Doe",
      "line1": "123 Main St",
      "city": "New York",
      "postal_code": "10001",
      "country": "US",
      "phone": "+1234567890"
    },
    "payment_method": "stripe"
  }'
```

Response:
```json
{
  "order_id": "ord_xyz789",
  "user_id": "usr_abc123",
  "status": "pending",
  "total_amount": 309.98,
  "currency": "USD",
  "created_at": 1700300000
}
```

### Get User Profile

```bash
curl http://localhost:8085/api/v1/users/me \
  -H "Authorization: Bearer <token>"
```

Response:
```json
{
  "user": {
    "id": "usr_abc123",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "phone": "+1234567890",
    "avatar_url": "",
    "role": "user",
    "created_at": 1690000000
  },
  "addresses": [],
  "wishlist": []
}
```

## Service Structure

```
projects/bff-service/
├── cmd/
│   └── server/
│       └── main.go              # Entry point
├── internal/
│   ├── cache/
│   │   └── redis_cache.go       # Redis cache wrapper
│   ├── client/
│   │   └── grpc_client.go       # gRPC clients for all services
│   ├── config/
│   │   └── config.go            # Configuration loader
│   ├── handler/
│   │   ├── auth_handler.go      # Auth endpoints
│   │   ├── cart_handler.go      # Cart endpoints
│   │   ├── notification_handler.go
│   │   ├── order_handler.go     # Order/checkout endpoints
│   │   ├── product_handler.go   # Product endpoints
│   │   ├── seller_handler.go    # Seller endpoints
│   │   └── user_handler.go      # User endpoints
│   └── middleware/
│       ├── cors.go              # CORS middleware
│       ├── jwt.go               # JWT authentication
│       ├── logging.go           # Request logging
│       └── rate_limit.go        # Rate limiting
├── proto/
│   └── bff/
│       └── v1/
│           └── bff.proto        # Internal gRPC spec
├── docs/
│   └── openapi/
│       └── bff.yaml             # OpenAPI 3.0 spec
├── .env.example
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── Makefile
└── README.md
```

## Middleware Pipeline

```
Request -> RequestID -> RequestLogger -> CORS -> RateLimit -> JWT Auth -> Handler
```

1. **RequestID** - Generates/propagates unique request ID
2. **RequestLogger** - Logs method, path, status, duration, client IP
3. **CORS** - Handles preflight and cross-origin headers
4. **RateLimit** - Token bucket rate limiting (100 req/s default)
5. **JWT Auth** - Validates Bearer token (skips auth/login routes)

## Caching Strategy

- **Cache key prefix**: `bff:`
- **Cacheable responses**: Product catalog, product details, seller profiles
- **TTL**: Configurable per endpoint
- **Cache-aside pattern**: Check cache -> miss: fetch from gRPC -> write cache
- **Cache invalidation**: On cart/order mutations

## Making Requests

### With JWT

```bash
# 1. Login first
TOKEN=$(curl -s -X POST http://localhost:8085/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}' | \
  jq -r '.access_token')

# 2. Use token
curl http://localhost:8085/api/v1/users/me \
  -H "Authorization: Bearer $TOKEN"
```

### Without Auth (public endpoints)

```bash
curl http://localhost:8085/api/v1/products?query=headphones
curl http://localhost:8085/api/v1/sellers/seller_001
```

## Health Checks

```bash
# Liveness
curl http://localhost:8085/health

# Readiness (checks Redis)
curl http://localhost:8085/ready
```

## Makefile Commands

```bash
make build      # Build binary
make run        # Run locally
make test       # Run tests
make docker-up  # Start with docker-compose
make docker-down # Stop docker-compose
make lint       # Run golangci-lint
make clean      # Remove build artifacts
```
