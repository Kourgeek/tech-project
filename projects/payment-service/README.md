# Payment Service

Микросервис для обработки платежей маркетплейса.

## Функционал

- Создание платежных транзакций
- Оплата через Stripe / YooMoney (заглушка для MVP)
- Проверка статуса платежа
- Возврат средств (refund)
- История платежей пользователя
- Обработка webhook от платежных провайдеров
- Подписка на события Kafka (`order.confirmed`)

## Архитектура

```
┌─────────────┐     ┌──────────────────┐     ┌─────────────┐
│  Order       │     │  Payment         │     │ Stripe /   │
│  Service     │────▶│  Service         │────▶│  YooMoney  │
│              │     │                  │     │             │
│ order.       │     │ payment.         │     │             │
│ confirmed    │     │ created          │     │             │
└─────────────┘     │ payment.         │     │             │
                    │ completed        │     │             │
                    └────────┬─────────┘     └─────────────┘
                             │
                     ┌──────▼─────────┐
                     │    Kafka       │
                     │  marketplace-  │
                     │    events      │
                     └──────┬─────────┘
                            │
                     ┌──────▼─────────┐
                     │  Notification  │
                     │  Service       │
                     └────────────────┘
```

## API

### gRPC Endpoints

| Метод | Описание |
|-------|----------|
| `CreatePayment` | Создать платежную транзакцию |
| `ConfirmPayment` | Подтвердить оплату через провайдера |
| `GetPayment` | Получить статус платежа |
| `RefundPayment` | Инициировать возврат средств |
| `GetUserPayments` | История платежей пользователя |
| `Webhook` | Обработка webhook от провайдера |

### HTTP Health Check

```
GET /health
```

## Модели данных

### Payment

| Поле | Тип | Описание |
|------|-----|----------|
| id | uuid | UUID платежа |
| order_id | uuid | UUID заказа |
| user_id | uuid | UUID пользователя |
| amount | bigint | Сумма в минимальных единицах валюты |
| currency | varchar(3) | Код валюты (USD, EUR, RUB) |
| status | varchar(50) | Статус платежа |
| provider | varchar(50) | Платежный провайдер |
| provider_payment_id | varchar(255) | ID платежа у провайдера |
| provider_error | text | Ошибка провайдера |
| payment_method_id | uuid | UUID метода оплаты |
| created_at | timestamptz | Дата создания |
| updated_at | timestamptz | Дата обновления |
| paid_at | timestamptz | Дата оплаты |

### PaymentMethod

| Поле | Тип | Описание |
|------|-----|----------|
| id | uuid | UUID метода оплаты |
| user_id | uuid | UUID пользователя |
| type | varchar(50) | Тип (card, bank_transfer, e_wallet, crypto) |
| last_four | varchar(4) | Последние 4 цифры карты |
| expiry | varchar(7) | Срок действия (MM/YY) |
| is_default | boolean | По умолчанию |
| created_at | timestamptz | Дата создания |

### Refund

| Поле | Тип | Описание |
|------|-----|----------|
| id | uuid | UUID возврата |
| payment_id | uuid | UUID платежа |
| user_id | uuid | UUID пользователя |
| amount | bigint | Сумма возврата |
| currency | varchar(3) | Код валюты |
| status | varchar(50) | Статус (pending, succeeded, failed) |
| provider_refund_id | varchar(255) | ID возврата у провайдера |
| reason | text | Причина возврата |
| created_at | timestamptz | Дата создания |
| refunded_at | timestamptz | Дата возврата |

## Статусы платежей

| Статус | Описание |
|--------|----------|
| `pending` | Ожидает создания |
| `created` | Платеж создан |
| `processing` | Обработка |
| `completed` | Успешно оплачен |
| `failed` | Ошибка |
| `refunded` | Возвращен полностью |
| `partially_refunded` | Возвращен частично |
| `cancelled` | Отменен |

## Payment Flow

```
1. Order Service → Kafka (order.confirmed)
2. Payment Service → Kafka consumer → creates Payment (status: pending)
3. Payment Service → Stripe/YooMoney → creates PaymentIntent
4. Payment Service → updates Payment (status: created)
5. Payment Service → publishes payment.created event
6. User → confirms payment via provider
7. Stripe/YooMoney → webhook → payment_intent.succeeded
8. Payment Service → updates Payment (status: completed)
9. Payment Service → publishes payment.completed event
10. Notification Service → sends confirmation to user
```

## Быстрый старт

### Требования

- Go 1.21+
- Docker & Docker Compose
- PostgreSQL 16+
- Kafka 3.5+

### Локальный запуск

```bash
# Скопировать env файл
cp .env.example .env

# Запустить зависимости
docker-compose up -d postgres kafka zookeeper

# Запустить сервис
go run ./cmd/server/
```

### Запуск через Docker

```bash
docker-compose up -d
```

### Проверка

```bash
# Health check
curl http://localhost:8081/health

# gRPC health check
grpcurl -plaintext localhost:50052 grpc.health.v1.Health/check
```

## Конфигурация

| Переменная | Описание | По умолчанию |
|-----------|----------|-------------|
| PORT | HTTP порт | 8081 |
| GRPC_PORT | gRPC порт | 50052 |
| DB_HOST | Хост PostgreSQL | localhost |
| DB_PORT | Порт PostgreSQL | 5432 |
| DB_USER | Пользователь PostgreSQL | postgres |
| DB_PASSWORD | Пароль PostgreSQL | postgres |
| DB_NAME | Имя БД | payment_db |
| DB_SSL_MODE | Режим SSL | disable |
| STRIPE_SECRET_KEY | API ключ Stripe | sk_test_placeholder |
| STRIPE_WEBHOOK_SECRET | Secret webhook Stripe | whsec_placeholder |
| YOOMONEY_SHOP_ID | ID магазина YooMoney | - |
| YOOMONEY_TOKEN | Токен YooMoney | - |
| KAFKA_BROKERS | Брокеры Kafka | localhost:9092 |
| KAFKA_TOPIC | Топик Kafka | marketplace-events |
| LOG_LEVEL | Уровень логирования | info |

## gRPC примеры

### CreatePayment

**Request:**
```json
{
  "order_id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "650e8400-e29b-41d4-a716-446655440001",
  "payment_method_id": "750e8400-e29b-41d4-a716-446655440002",
  "currency": "RUB",
  "amount": 500000,
  "provider": "PAYMENT_PROVIDER_STRIPE"
}
```

**Response:**
```json
{
  "id": "850e8400-e29b-41d4-a716-446655440003",
  "order_id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "650e8400-e29b-41d4-a716-446655440001",
  "amount": 500000,
  "currency": "RUB",
  "status": "PAYMENT_STATUS_CREATED",
  "provider": "PAYMENT_PROVIDER_STRIPE",
  "provider_payment_id": "",
  "created_at": { "seconds": 1700000000, "nanos": 0 },
  "updated_at": { "seconds": 1700000000, "nanos": 0 }
}
```

### ConfirmPayment

**Request:**
```json
{
  "payment_id": "850e8400-e29b-41d4-a716-446655440003",
  "provider_data": {
    "payment_method_id": "pm_123456"
  }
}
```

**Response:**
```json
{
  "id": "850e8400-e29b-41d4-a716-446655440003",
  "order_id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "650e8400-e29b-41d4-a716-446655440001",
  "amount": 500000,
  "currency": "RUB",
  "status": "PAYMENT_STATUS_COMPLETED",
  "provider": "PAYMENT_PROVIDER_STRIPE",
  "provider_payment_id": "pi_stub_1700000001",
  "paid_at": { "seconds": 1700000001, "nanos": 0 },
  "created_at": { "seconds": 1700000000, "nanos": 0 },
  "updated_at": { "seconds": 1700000001, "nanos": 0 }
}
```

### RefundPayment

**Request:**
```json
{
  "payment_id": "850e8400-e29b-41d4-a716-446655440003",
  "amount": 250000,
  "reason": "Partial refund - item out of stock"
}
```

**Response:**
```json
{
  "id": "950e8400-e29b-41d4-a716-446655440004",
  "payment_id": "850e8400-e29b-41d4-a716-446655440003",
  "user_id": "650e8400-e29b-41d4-a716-446655440001",
  "amount": 250000,
  "currency": "RUB",
  "status": "succeeded",
  "provider_refund_id": "re_stub_1700000002",
  "reason": "Partial refund - item out of stock",
  "created_at": { "seconds": 1700000002, "nanos": 0 },
  "refunded_at": { "seconds": 1700000002, "nanos": 0 }
}
```

### GetUserPayments

**Request:**
```json
{
  "user_id": "650e8400-e29b-41d4-a716-446655440001",
  "page": 1,
  "page_size": 20
}
```

**Response:**
```json
{
  "payments": [
    {
      "id": "850e8400-e29b-41d4-a716-446655440003",
      "order_id": "550e8400-e29b-41d4-a716-446655440000",
      "user_id": "650e8400-e29b-41d4-a716-446655440001",
      "amount": 500000,
      "currency": "RUB",
      "status": "PAYMENT_STATUS_COMPLETED",
      "provider": "PAYMENT_PROVIDER_STRIPE",
      "created_at": { "seconds": 1700000000, "nanos": 0 },
      "updated_at": { "seconds": 1700000001, "nanos": 0 }
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 1
  }
}
```

## Структура проекта

```
projects/payment-service/
├── cmd/
│   └── server/
│       └── main.go              # Точка входа
├── internal/
│   ├── config/
│   │   └── config.go           # Конфигурация
│   ├── database/
│   │   └── database.go         # Migrations, GORM
│   ├── model/
│   │   └── payment.go          # Модели данных
│   ├── repository/
│   │   ├── payment_repository.go
│   │   ├── payment_method_repository.go
│   │   └── refund_repository.go
│   ├── service/
│   │   └── payment_service.go  # Бизнес-логика
│   ├── stripe_client/
│   │   ├── stripe_client.go    # Stripe API client
│   │   └── yoomoney_client.go  # YooMoney API client
│   ├── kafka/
│   │   ├── consumer/
│   │   │   └── consumer.go     # Kafka consumer
│   │   └── producer/
│   │       └── producer.go     # Kafka producer
│   └── handler/
│       └── handler.go          # gRPC handler
├── proto/
│   ├── payment/
│   │   └── v1/
│   │       └── payment.proto   # gRPC proto spec
│   └── gen/
│       └── payment/
│           └── v1/
│               ├── payment.pb.go
│               └── payment_grpc.pb.go
├── scripts/
├── tests/
│   ├── unit/
│   └── integration/
├── config.yaml
├── docker-compose.yml
├── Dockerfile
├── Makefile
├── go.mod
├── .env.example
├── .gitignore
└── README.md
```

## License

Internal use only.
