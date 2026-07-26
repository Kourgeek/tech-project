# Integration Tests

## Overview

Integration tests for the Marketplace platform (10 microservices).

**Microservices tested:** Catalog, Auth, Search, Cart, Order, Payment, Notification, User, Seller, BFF.

## Structure

```
tests/
├── fixtures/           # Test data (JSON)
│   ├── products.json
│   ├── users.json
│   └── addresses.json
├── integration/        # Go integration tests
│   ├── auth_test.go
│   ├── catalog_test.go
│   ├── cart_test.go
│   ├── order_test.go
│   ├── bff_test.go
│   └── e2e_checkout_test.go
├── helpers/            # Test utilities (Go)
│   ├── api_client.go
│   └── test_helpers.go
├── Makefile
└── README.md
```

## Test Scenarios

### 1. Authentication (auth_test.go)
- **Valid Registration** — Create user, verify ID, email, role (user), status (active).
- **Invalid Email** — Register with invalid email format.
- **Weak Password** — Register with weak password.
- **Missing Fields** — Register with empty optional fields.
- **Long Email** — Register with very long email.
- **Valid Login** — Login, verify token type (bearer), expires_in > 0, scope (read write).
- **Invalid Email Login** — Login with non-existent email.
- **Wrong Password Login** — Login with wrong password.
- **Empty Credentials Login** — Login with empty email/password.
- **Long Password Login** — Login with very long password.
- **Token Validation** — Get profile with valid token, invalid token, no token.
- **Response Times** — Login, register response time < 5s.

### 2. Catalog (catalog_test.go)
- **Get Products** — Validate pagination, product ID, name, price, stock, currency.
- **Get Product by ID** — Validate product details structure (product, seller, delivery, reviews).
- **Get Non-Existent Product** — Verify error handling.
- **Search Queries** — Search for wireless, laptop, phone, headphones, camera.
- **Search Empty Query** — Search with empty query.
- **Search Special Characters** — Search for test&search, search|pipe, search<xml, search'quote.
- **Pagination** — Different page sizes (5, 10, 20, 50), different pages (1-3), invalid page numbers.
- **Response Times** — GetProducts, GetProductByID, Search < 5s.

### 3. Cart (cart_test.go)
- **Get Cart** — Validate cart ID, user ID, currency (USD).
- **Add to Cart** — Validate product ID, quantity, unit price, subtotal.
- **Zero Quantity** — Add item with quantity 0.
- **Negative Quantity** — Add item with quantity -1.
- **Large Quantity** — Add item with quantity 999999.
- **Non-Existent Product** — Add non-existent product.
- **Authentication** — Get cart, add to cart without/with invalid token.
- **Response Times** — GetCart, AddToCart < 5s.

### 4. Order (order_test.go)
- **Create Order** — Complete checkout flow, verify order ID, user ID, status (pending), total amount, currency (USD).
- **Order Status Flow** — Create order, verify status.
- **Empty Cart Checkout** — Checkout with empty cart.
- **Invalid Address** — Checkout with empty address fields.
- **Invalid Payment** — Checkout with invalid payment method.
- **Non-Existent Order** — Get status for non-existent order.
- **Empty Order ID** — Get status with empty order ID.
- **Authentication** — Get order status without/with invalid token.
- **Response Times** — Checkout < 10s.

### 5. BFF (bff_test.go)
- **Get Profile** — Validate ID, email, first_name, last_name, role (user), status (active).
- **Get Products** — Validate pagination, product structure.
- **Get Product by ID** — Validate product details structure.
- **Get Cart** — Validate cart ID, user ID, currency.
- **Get Notifications** — Validate notification ID, user ID, message, status (sent).
- **Authentication** — All endpoints without/with invalid token.
- **Edge Cases** — Non-existent product, non-existent order, invalid address, invalid payment, empty cart.
- **Response Times** — GetProfile, GetProducts, GetCart, GetNotifications < 5s.

### 6. End-to-End Checkout (e2e_checkout_test.go)
- **Registration** — Register user, verify ID, email, role, status.
- **Login** — Login, verify token type, expires_in, scope.
- **Search** — Search for wireless products, validate product structure.
- **Product Details** — Get product by ID, validate structure.
- **Add to Cart** — Add item to cart, validate subtotal.
- **Get Cart** — Validate cart ID, user ID, currency.
- **Checkout** — Complete checkout, verify order ID, status (pending), total, currency.
- **Order Status** — Get order status, verify order ID.
- **Notifications** — Get notifications, validate structure.
- **Profile** — Get profile, verify all fields.
- **Edge Cases** — Invalid token, no token, empty cart, invalid address, invalid payment.
- **Response Times** — Registration, Login, Search, GetCart, Checkout < 5-10s.

## Prerequisites

1. **Docker & Docker Compose** — For running test services.
2. **Go 1.21+** — For running tests.
3. **Services Running** — All 10 microservices must be running via `docker-compose.test.yml`.

## Quick Start

### 1. Start test services
```bash
cd tests
docker compose -f docker-compose.test.yml up -d
```

### 2. Run all integration tests
```bash
cd tests
make test
```

### 3. Run specific test
```bash
cd tests
go test ./integration/... -v -run TestAuth_Register
go test ./integration/... -v -run TestCatalog_CRUD
go test ./integration/... -v -run TestCart_CRUD
go test ./integration/... -v -run TestOrder_Create
go test ./integration/... -v -run TestBFF_Endpoints
go test ./integration/... -v -run TestE2E_CheckoutFlow
```

### 4. Run with coverage
```bash
cd tests
make test-coverage
```

### 5. Stop test services
```bash
cd tests
docker compose -f docker-compose.test.yml down
```

## Makefile Commands

| Command | Description |
|---------|-------------|
| `make test` | Run all integration tests |
| `make test-coverage` | Run tests with coverage |
| `make test-v` | Run all tests with verbose output |
| `make test-short` | Run tests in short mode (skip slow tests) |
| `make test-auth` | Run auth tests |
| `make test-catalog` | Run catalog tests |
| `make test-cart` | Run cart tests |
| `make test-order` | Run order tests |
| `make test-bff` | Run BFF tests |
| `make test-e2e` | Run e2e checkout tests |
| `make test-race` | Run tests with race detector |
| `make lint` | Run golangci-lint |
| `make fmt` | Format Go code |
| `make docker-up` | Start test services |
| `make docker-down` | Stop test services |
| `make docker-clean` | Stop and remove test services |
| `make clean` | Clean test artifacts |
| `make help` | Show help |

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `BFF_URL` | BFF service URL | `http://localhost:8080` |
| `TEST_TIMEOUT` | Test timeout | `60s` |
| `TEST_SHORT` | Run in short mode | `false` |
| `TEST_COVERAGE` | Enable coverage | `false` |
| `TEST_RACE` | Enable race detector | `false` |

## Test Flags

- `-short` — Skip slow tests (Docker-dependent).
- `-v` — Verbose output.
- `-run <regex>` — Run specific tests.
- `-count=1` — Disable test caching.
- `-timeout <duration>` — Set test timeout.

## Fixture Data

### products.json
- 10 test products with IDs, names, prices, stock, currency, status.

### users.json
- 3 test users with IDs, emails, passwords, names, roles, statuses.

### addresses.json
- 3 test addresses with IDs, user IDs, full names, lines, cities, postal codes, countries.

## Troubleshooting

### Services not starting
```bash
cd tests
docker compose -f docker-compose.test.yml logs
```

### Tests failing with connection errors
- Verify all services are running: `docker compose -f docker-compose.test.yml ps`
- Check BFF URL: `echo $BFF_URL`
- Restart services: `make docker-down && make docker-up`

### Slow tests
- Run in short mode: `make test-short`
- Check service health: `docker compose -f docker-compose.test.yml ps`

## Notes

- Tests skip gracefully if services are unavailable.
- Use `-v` flag for detailed output.
- Use `-run` flag to run specific test suites.
- Tests use test users from `fixtures/users.json`.
- Tests clear cart after checkout tests to avoid state pollution.
