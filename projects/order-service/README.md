# Order Service

Order Service - Управление заказами маркетплейса. gRPC сервис для создания, отслеживания и управления заказами.

## Архитектура

```
┌─────────────┐     ┌──────────────┐     ┌─────────────┐
│ Cart Service│────▶│              │────▶│Catalog      │
│ (gRPC)      │     │  Order       │     │ Service     │
└─────────────┘     │  Service     │     │ (gRPC)      │
                    │              │     └─────────────┘
                    └──────┬───────┘
                           │
              ┌────────────▼────────────┐
              │       PostgreSQL         │
              │  (orders, order_items,   │
              │   order_status_history)  │
              └─────────────────────────┘
                           │
              ┌────────────▼────────────┐
              │        Kafka             │
              │  (order.created,         │
              │   order.status_changed)  │
              └─────────────────────────┘
```

## Жизненный цикл заказа

```
PENDING ──▶ CONFIRMED ──▶ PROCESSING ──▶ SHIPPED ──▶ DELIVERED ──▶ COMPLETED
   │                                                              │
   │                                                              ▼
   └────── CANCELLED ◀──── REFUNDING ◀──── REFUNDED ◀────────────┘
```

### Допустимые переходы статусов:

| Из статуса    | В статус       | Описание                          |
|---------------|----------------|-----------------------------------|
| PENDING       | CONFIRMED      | Подтверждение заказа              |
| PENDING       | CANCELLED      | Отмена пользователем              |
| CONFIRMED     | PROCESSING     | Начало обработки                  |
| PROCESSING    | SHIPPED        | Отправка                          |
| PROCESSING    | REFUNDING      | Инициация возврата                |
| SHIPPED       | DELIVERED      | Доставка                          |
| DELIVERED     | COMPLETED      | Завершение                        |
| REFUNDING     | REFUNDED       | Возврат завершён                  |

## API

### CreateOrder
Создание заказа из корзины.

**Request:**
```protobuf
CreateOrderRequest {
  user_id: "usr_abc123"
  cart_id: "cart_xyz789"
  shipping_address: {
    full_name: "Иван Петров"
    line1: "ул. Ленина, 42"
    city: "Москва"
    postal_code: "101000"
    country: "RU"
    phone: "+7-999-123-4567"
  }
  payment_method: "card"
}
```

**Response:**
```protobuf
Order {
  id: "ord_abc123"
  user_id: "usr_abc123"
  cart_id: "cart_xyz789"
  status: "PENDING"
  total_amount: 15000.00
  currency: "RUB"
  items: [
    {
      product_id: "prod_001"
      product_name: "iPhone 15"
      sku: "IPHONE15-128"
      quantity: 1
      unit_price: 12000.00
      total_price: 12000.00
    }
  ]
  created_at: 1715000000
  updated_at: 1715000000
}
```

### GetOrder
Получение деталей заказа.

**Request:**
```protobuf
GetOrderRequest {
  order_id: "ord_abc123"
}
```

### GetUserOrders
История заказов пользователя.

**Request:**
```protobuf
GetUserOrdersRequest {
  user_id: "usr_abc123"
  page: 1
  page_size: 20
  status: "PENDING"  // optional filter
}
```

**Response:**
```protobuf
GetUserOrdersResponse {
  orders: [Order, ...]
  pagination: {
    page: 1
    page_size: 20
    total: 15
    total_pages: 1
  }
}
```

### CancelOrder
Отмена заказа.

**Request:**
```protobuf
CancelOrderRequest {
  order_id: "ord_abc123"
  user_id: "usr_abc123"
  reason: "Передумал"
}
```

**Response:**
```protobuf
CancelOrderResponse {
  success: true
  message: "Order cancelled successfully"
}
```

### UpdateOrderStatus
Обновление статуса заказа (внутреннее/админ API).

**Request:**
```protobuf
UpdateOrderStatusRequest {
  order_id: "ord_abc123"
  status: "SHIPPED"
}
```

## Структура проекта

```
projects/order-service/
├── cmd/
│   └── server/
│       └── main.go              # Точка входа
├── internal/
│   ├── config/
│   │   └── config.go            # Конфигурация
│   ├── order/
│   │   ├── model.go             # Модели и статусы
│   │   ├── repository.go        # DB операции
│   │   └── service.go           # Бизнес-логика
│   ├── kafka_publisher/
│   │   └── publisher.go         # Публикация событий
│   ├── cart_client/
│   │   └── client.go            # Клиент Cart Service
│   ├── catalog_client/
│   │   └── client.go            # Клиент Catalog Service
│   └── handler/
│       └── handler.go           # gRPC handlers
├── proto/
│   └── order/
│       └── v1/
│           └── order.proto      # gRPC protobuf spec
├── config.yaml                  # Конфигурация
├── docker-compose.yml           # Docker orchestration
├── Dockerfile                   # Docker image
├── Makefile                     # Build commands
├── go.mod                       # Go dependencies
└── README.md                    # Документация
```

## PostgreSQL схемы

### orders
```sql
CREATE TABLE orders (
    id                  UUID PRIMARY KEY,
    user_id             VARCHAR(255) NOT NULL,
    cart_id             VARCHAR(255) NOT NULL,
    status              VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    total_amount        DECIMAL(15,2) NOT NULL,
    currency            VARCHAR(10) NOT NULL DEFAULT 'RUB',
    items               JSONB NOT NULL,
    shipping_address    JSONB NOT NULL,
    payment_method      VARCHAR(50),
    tracking_number     VARCHAR(255),
    cancelled_by        VARCHAR(255),
    cancellation_reason TEXT,
    created_at          TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at          TIMESTAMP WITH TIME ZONE NOT NULL,
    completed_at        TIMESTAMP WITH TIME ZONE,
    cancelled_at        TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_orders_user_id ON orders(user_id);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_user_status ON orders(user_id, status);
```

### order_items
```sql
CREATE TABLE order_items (
    id          UUID PRIMARY KEY,
    order_id    UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id  VARCHAR(255) NOT NULL,
    product_name VARCHAR(255) NOT NULL,
    sku         VARCHAR(255) NOT NULL,
    quantity    INTEGER NOT NULL,
    unit_price  DECIMAL(15,2) NOT NULL,
    total_price DECIMAL(15,2) NOT NULL,
    image_url   VARCHAR(500)
);

CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_product_id ON order_items(product_id);
```

### order_status_history
```sql
CREATE TABLE order_status_history (
    id          UUID PRIMARY KEY,
    order_id    UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    from_status VARCHAR(50),
    to_status   VARCHAR(50) NOT NULL,
    changed_by  VARCHAR(255),
    reason      TEXT,
    changed_at  TIMESTAMP WITH TIME ZONE NOT NULL
);

CREATE INDEX idx_order_status_history_order_id ON order_status_history(order_id);
CREATE INDEX idx_order_status_history_changed_at ON order_status_history(changed_at);
```

## Kafka события

### order.created
```json
{
  "order_id": "ord_abc123",
  "user_id": "usr_abc123",
  "cart_id": "cart_xyz789",
  "total_amount": 15000.00,
  "currency": "RUB",
  "item_count": 2,
  "status": "PENDING",
  "timestamp": 1715000000,
  "items": [
    {
      "product_id": "prod_001",
      "product_name": "iPhone 15",
      "sku": "IPHONE15-128",
      "quantity": 1,
      "unit_price": 12000.00,
      "total_price": 12000.00
    }
  ]
}
```

### order.status_changed
```json
{
  "order_id": "ord_abc123",
  "user_id": "usr_abc123",
  "from_status": "PENDING",
  "to_status": "CONFIRMED",
  "changed_by": "system",
  "reason": "",
  "timestamp": 1715000100
}
```

## Инфраструктура

### Связь с другими сервисами

| Сервис          | Протокол | Порт    | Описание                      |
|-----------------|----------|---------|-------------------------------|
| Cart Service    | gRPC     | 50050   | Получение данных корзины      |
| Catalog Service | gRPC     | 50051   | Проверка наличия товаров      |
| PostgreSQL      | TCP      | 5433    | Хранение заказов              |
| Kafka           | TCP      | 9092    | Публикация событий            |

## Запуск

### Локально

```bash
# 1. Запустить инфраструктуру
docker-compose up -d postgres zookeeper kafka

# 2. Сгенерировать protobuf
make proto

# 3. Собрать
make build

# 4. Запустить сервис
./bin/order-service
```

### Docker

```bash
# Запустить всё (service + postgres + kafka)
make docker-up

# Просмотр логов
make docker-logs

# Остановка
make docker-down
```

### Переменные окружения

| Переменная                        | По умолчанию          | Описание                    |
|----------------------------------|-----------------------|-----------------------------|
| GRPC_PORT                        | 50053                 | Порт gRPC сервера           |
| DB_HOST                          | localhost             | Хост PostgreSQL             |
| DB_PORT                          | 5432                  | Порт PostgreSQL             |
| DB_USER                          | postgres              | Пользователь PostgreSQL     |
| DB_PASSWORD                      | postgres              | Пароль PostgreSQL           |
| DB_NAME                          | order_db              | Имя базы данных             |
| DB_SSL_MODE                      | disable               | SSL режим                   |
| KAFKA_BROKERS                    | localhost:9092        | Kafka брокеры               |
| KAFKA_ORDER_CREATED_TOPIC        | order.created         | Топик order.created         |
| KAFKA_ORDER_STATUS_CHANGED_TOPIC | order.status_changed  | Топик order.status_changed  |
| CART_SERVICE_HOST                | localhost             | Хост Cart Service           |
| CART_SERVICE_PORT                | 50050                 | Порт Cart Service           |
| CATALOG_SERVICE_HOST             | localhost             | Хост Catalog Service        |
| CATALOG_SERVICE_PORT             | 50051                 | Порт Catalog Service        |
| LOG_LEVEL                        | info                  | Уровень логирования         |

## Makefile команды

```bash
make build          # Собрать бинарник
make run            # Запустить локально
make test           # Запустить тесты
make proto          # Сгенерировать protobuf
make docker-build   # Собрать Docker образ
make docker-up      # Запустить Docker
make docker-down    # Остановить Docker
make tidy           # Обновить go.mod
make lint           # Запустить линтер
make clean          # Очистить
```
