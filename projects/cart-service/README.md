# Cart Service

Shopping cart microservice for the marketplace platform. Manages user shopping carts with Redis persistence and synchronizes across devices.

## Architecture

```
┌─────────────┐     gRPC      ┌──────────────┐
│  Cart API   │◄─────────────►│ Cart Service │
│  (gRPC)     │               │ (Go)         │
└─────────────┘               └──────┬───────┘
                                      │
                              ┌───────┴───────┐
                              │               │
                        ┌─────▼─────┐  ┌─────▼──────┐
                        │  Redis    │  │ Catalog Svc│
                        │ (Cart)    │  │ (gRPC)     │
                        └───────────┘  └────────────┘
```

## Features

- **GetCart** - Retrieve user's shopping cart with product details
- **AddItem** - Add product to cart (creates new entry or increments quantity)
- **UpdateItem** - Update quantity of existing cart item
- **RemoveItem** - Remove specific item from cart
- **ClearCart** - Remove all items from cart
- **SaveForLater** - Move item to saved for later list
- **MoveToCart** - Move saved item back to cart

## Data Storage

### Redis Keys

| Key Pattern | Type | TTL | Description |
|-------------|------|-----|-------------|
| `cart:{user_id}` | Hash | 24h | Shopping cart items |
| `saved:{user_id}` | Hash | 30d | Saved for later items |

### Cart Item Structure

```json
{
  "id": "uuid",
  "user_id": "string",
  "product_id": "string",
  "product_name": "string",
  "product_sku": "string",
  "product_image_url": "string",
  "unit_price": 99.99,
  "quantity": 2,
  "subtotal": 199.98,
  "status": "in_cart",
  "created_at": 1699999999,
  "updated_at": 1699999999
}
```

## gRPC API

### Service Definition

```protobuf
service CartService {
  rpc GetCart(GetCartRequest) returns (Cart);
  rpc AddItem(AddItemRequest) returns (CartItem);
  rpc UpdateItem(UpdateItemRequest) returns (CartItem);
  rpc RemoveItem(RemoveItemRequest) returns (Empty);
  rpc ClearCart(ClearCartRequest) returns (Empty);
  rpc SaveForLater(SaveForLaterRequest) returns (SavedItem);
  rpc MoveToCart(MoveToCartRequest) returns (CartItem);
}
```

### Request/Response Examples

#### GetCart

**Request:**
```protobuf
GetCartRequest {
  user_id: "user-123"
}
```

**Response:**
```protobuf
Cart {
  user_id: "user-123"
  items: [
    CartItem {
      id: "item-1"
      product_id: "product-456"
      product_name: "Wireless Mouse"
      unit_price: 29.99
      quantity: 2
      subtotal: 59.98
    }
  ]
  total_items: 2
  total_price: 59.98
}
```

#### AddItem

**Request:**
```protobuf
AddItemRequest {
  user_id: "user-123"
  product_id: "product-789"
  quantity: 1
}
```

**Response:**
```protobuf
CartItem {
  id: "item-2"
  product_id: "product-789"
  product_name: "USB-C Cable"
  unit_price: 12.99
  quantity: 1
  subtotal: 12.99
  status: "in_cart"
}
```

#### UpdateItem

**Request:**
```protobuf
UpdateItemRequest {
  user_id: "user-123"
  product_id: "product-456"
  quantity: 5
}
```

**Response:**
```protobuf
CartItem {
  id: "item-1"
  product_id: "product-456"
  quantity: 5
  subtotal: 149.95
}
```

#### RemoveItem

**Request:**
```protobuf
RemoveItemRequest {
  user_id: "user-123"
  product_id: "product-456"
}
```

**Response:**
```protobuf
Empty {}
```

#### ClearCart

**Request:**
```protobuf
ClearCartRequest {
  user_id: "user-123"
}
```

**Response:**
```protobuf
Empty {}
```

#### SaveForLater

**Request:**
```protobuf
SaveForLaterRequest {
  user_id: "user-123"
  product_id: "product-456"
}
```

**Response:**
```protobuf
SavedItem {
  id: "item-1"
  product_id: "product-456"
  product_name: "Wireless Mouse"
  unit_price: 29.99
  quantity: 2
  status: "saved"
  saved_at: 1699999999
}
```

#### MoveToCart

**Request:**
```protobuf
MoveToCartRequest {
  user_id: "user-123"
  product_id: "product-456"
}
```

**Response:**
```protobuf
CartItem {
  id: "item-1"
  product_id: "product-456"
  product_name: "Wireless Mouse"
  unit_price: 29.99
  quantity: 2
  status: "in_cart"
}
```

## Project Structure

```
cart-service/
├── cmd/
│   └── server/
│       └── main.go           # Entry point
├── internal/
│   ├── cart/                 # Cart business logic
│   │   ├── service.go        # Core cart operations
│   │   └── handler.go        # gRPC handlers
│   ├── catalog_client/       # Catalog service client
│   │   ├── http_client.go    # HTTP client
│   │   └── grpc_client.go    # gRPC client
│   ├── config/
│   │   └── config.go         # Configuration
│   └── redis_client/
│       └── redis_client.go   # Redis operations
├── proto/
│   ├── cart/
│   │   └── v1/
│   │       └── cart.proto    # gRPC proto definition
│   └── gen/
│       └── cart/
│           └── v1/           # Generated code
├── tests/
│   ├── unit/
│   └── integration/
├── config.yaml               # Configuration file
├── docker-compose.yml        # Docker services
├── Dockerfile                # Docker image
├── Makefile                  # Build commands
├── go.mod                    # Go module
└── README.md                 # This file
```

## Configuration

| Environment Variable | Default | Description |
|---------------------|---------|-------------|
| `GRPC_PORT` | 50053 | gRPC server port |
| `SERVER_PORT` | 8081 | HTTP server port |
| `DB_HOST` | localhost | PostgreSQL host |
| `DB_PORT` | 5432 | PostgreSQL port |
| `DB_USER` | postgres | PostgreSQL user |
| `DB_PASSWORD` | postgres | PostgreSQL password |
| `DB_NAME` | cart_db | PostgreSQL database |
| `DB_SSL_MODE` | disable | PostgreSQL SSL mode |
| `REDIS_HOST` | localhost | Redis host |
| `REDIS_PORT` | 6379 | Redis port |
| `REDIS_PASSWORD` | (empty) | Redis password |
| `REDIS_DB` | 1 | Redis database number |
| `REDIS_CART_TTL` | 86400 | Cart TTL in seconds (24h) |
| `REDIS_SAVED_TTL` | 2592000 | Saved items TTL (30d) |
| `CATALOG_SERVICE_HOST` | localhost | Catalog service host |
| `CATALOG_SERVICE_PORT` | 50051 | Catalog service gRPC port |
| `LOG_LEVEL` | info | Log level (debug, info, warn, error) |

## Quick Start

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- gRPC tools (`protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`)

### Run with Docker

```bash
# Start Redis dependency
docker-compose up -d redis

# Start the service
docker-compose up -d

# Check logs
docker-compose logs -f cart-service
```

### Run Locally

```bash
# Start Redis
docker run -d -p 6379:6379 --name cart-redis redis:7-alpine

# Set environment variables
export REDIS_HOST=localhost
export REDIS_PORT=6379
export CATALOG_SERVICE_HOST=localhost
export CATALOG_SERVICE_PORT=50051
export LOG_LEVEL=info

# Run
make run

# Build
make build
```

### Generate gRPC Code

```bash
make grpc-generate
```

## Health Check

```bash
# gRPC health check
grpcurl -plaintext localhost:50053 grpc.health.v1.Health/Check

# Or using curl
curl http://localhost:8081/health
```

## Testing

```bash
# Run all tests
make test

# Run unit tests
make test-unit

# Run integration tests
make test-integration

# Run with coverage
make test-coverage
```

## API Testing with grpcurl

```bash
# GetCart
grpcurl -plaintext -d '{"user_id": "user-123"}' localhost:50053 cart.v1.CartService/GetCart

# AddItem
grpcurl -plaintext -d '{"user_id": "user-123", "product_id": "product-456", "quantity": 2}' localhost:50053 cart.v1.CartService/AddItem

# UpdateItem
grpcurl -plaintext -d '{"user_id": "user-123", "product_id": "product-456", "quantity": 5}' localhost:50053 cart.v1.CartService/UpdateItem

# RemoveItem
grpcurl -plaintext -d '{"user_id": "user-123", "product_id": "product-456"}' localhost:50053 cart.v1.CartService/RemoveItem

# ClearCart
grpcurl -plaintext -d '{"user_id": "user-123"}' localhost:50053 cart.v1.CartService/ClearCart

# SaveForLater
grpcurl -plaintext -d '{"user_id": "user-123", "product_id": "product-456"}' localhost:50053 cart.v1.CartService/SaveForLater

# MoveToCart
grpcurl -plaintext -d '{"user_id": "user-123", "product_id": "product-456"}' localhost:50053 cart.v1.CartService/MoveToCart
```

## Error Codes

| gRPC Status | Description |
|-------------|-------------|
| `INVALID_ARGUMENT` | Missing or invalid request parameters |
| `NOT_FOUND` | Cart or item not found |
| `FAILED_PRECONDITION` | Product not active or unavailable |
| `INTERNAL` | Internal server error |

## Integration with Catalog Service

The cart service validates products against the catalog service before adding them to the cart:

1. **Product validation** - Checks product exists and is active
2. **Price verification** - Gets current price from catalog
3. **Product details** - Fetches name, SKU, images for display

## Notes

- Cart data persists in Redis with configurable TTL
- Saved items have longer TTL (30 days)
- Cart syncs across devices via user_id
- All operations are atomic within Redis
- gRPC catalog client is a placeholder - implement with catalog proto for production
