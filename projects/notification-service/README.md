# Notification Service

Notification Service - Уведомления маркетплейса. gRPC сервис для отправки email, push и SMS уведомлений.

## Архитектура

```
┌──────────────┐     ┌──────────────────┐     ┌──────────────┐
│ Order Service│────▶│                  │     │ Kafka        │
│ (events)     │     │  Notification    │◀────│ Topics:      │
└──────────────┘     │  Service         │     │ - order.created│
                     │                  │     │ - payment.*    │
                     └──────┬───────────┘     └──────────────┘
                            │
              ┌─────────────┼─────────────┐
              │             │             │
        ┌─────▼─────┐ ┌────▼────┐ ┌─────▼─────┐
        │   SMTP     │ │ Firebase│ │  Twilio   │
        │  (Email)   │ │ (Push)  │ │  (SMS)    │
        └────────────┘ └─────────┘ └───────────┘
                            │
                     ┌─────▼─────┐
                     │ PostgreSQL│
                     │(notifications,│
                     │ preferences) │
                     └────────────┘
```

## Жизненный цикл уведомления

```
PENDING ──▶ SENT ──▶ DELIVERED
    │
    └──▶ FAILED
```

## API

### SendNotification

Отправка уведомления пользователю.

**Request:**
```protobuf
SendNotificationRequest {
  user_id: "usr_abc123"
  type: "order.created"
  channel: "email"
  template: "order.created"
  data: {
    order_id: "ord_123"
    total_amount: "15000.00"
    currency: "RUB"
    item_count: "2"
    email: "user@example.com"
  }
}
```

**Response:**
```protobuf
Notification {
  id: "notif_xyz789"
  user_id: "usr_abc123"
  type: "order.created"
  channel: "email"
  template: "order.created"
  title: "Ваш заказ #ord_123 создан"
  body: "Здравствуйте!\nВаш заказ #ord_123 успешно создан.\n..."
  recipient: "user@example.com"
  status: "SENT"
  created_at: 1715000000
  delivered_at: 0
  metadata: {
    order_id: "ord_123"
    total_amount: "15000.00"
  }
}
```

### GetUserNotifications

История уведомлений пользователя.

**Request:**
```protobuf
GetUserNotificationsRequest {
  user_id: "usr_abc123"
  page: 1
  page_size: 20
  type: "order.created"  // optional filter
}
```

**Response:**
```protobuf
GetUserNotificationsResponse {
  notifications: [Notification, ...]
  pagination: {
    page: 1
    page_size: 20
    total: 15
    total_pages: 1
  }
}
```

### UpdateNotificationPreferences

Обновление предпочтений уведомлений.

**Request:**
```protobuf
UpdateNotificationPreferencesRequest {
  user_id: "usr_abc123"
  channel: "email"
  enabled: true
}
```

**Response:**
```protobuf
NotificationPreferences {
  user_id: "usr_abc123"
  email: {
    enabled: true
    email_addresses: ["user@example.com"]
  }
  push: {
    enabled: true
    device_tokens: ["token_abc"]
  }
  sms: {
    enabled: false
    phone_numbers: []
  }
  updated_at: 1715000000
}
```

## Шаблоны уведомлений

| Тип события | Тема | Описание |
|-------------|------|----------|
| `order.created` | "Ваш заказ #{{order_id}} создан" | Подтверждение создания заказа |
| `order.status_changed` | "Ваш заказ #{{order_id}} - {{to_status}}" | Изменение статуса заказа |
| `payment.completed` | "Платеж #{{payment_id}} успешно оплачен" | Успешная оплата |
| `payment.failed` | "Платеж #{{payment_id}} не прошел" | Ошибка оплаты |

### Переменные шаблонов

| Переменная | Описание |
|------------|----------|
| `{{order_id}}` | ID заказа |
| `{{payment_id}}` | ID платежа |
| `{{total_amount}}` | Общая сумма |
| `{{currency}}` | Валюта |
| `{{item_count}}` | Количество товаров |
| `{{from_status}}` | Предыдущий статус |
| `{{to_status}}` | Новый статус |
| `{{amount}}` | Сумма платежа |
| `{{reason}}` | Причина ошибки |

## Kafka события

### order.created
```json
{
  "order_id": "ord_abc123",
  "user_id": "usr_abc123",
  "cart_id": "cart_xyz789",
  "total_amount": "15000.00",
  "currency": "RUB",
  "item_count": "2"
}
```

### order.status_changed
```json
{
  "order_id": "ord_abc123",
  "user_id": "usr_abc123",
  "from_status": "PENDING",
  "to_status": "SHIPPED"
}
```

### payment.completed
```json
{
  "payment_id": "pay_abc123",
  "user_id": "usr_abc123",
  "amount": "15000.00"
}
```

### payment.failed
```json
{
  "payment_id": "pay_abc123",
  "user_id": "usr_abc123",
  "amount": "15000.00",
  "reason": "Insufficient funds"
}
```

## Структура проекта

```
projects/notification-service/
├── cmd/
│   └── server/
│       └── main.go              # Точка входа
├── internal/
│   ├── config/
│   │   └── config.go            # Конфигурация
│   ├── notification/
│   │   ├── model.go             # Модели
│   │   ├── repository.go        # Хранение
│   │   └── service.go           # Бизнес-логика
│   ├── email/
│   │   └── sender.go            # SMTP email sender
│   ├── push/
│   │   └── sender.go            # Push notifications (stub)
│   ├── sms/
│   │   └── sender.go            # SMS notifications (stub)
│   ├── kafka_consumer/
│   │   └── consumer.go          # Kafka consumer
│   ├── template/
│   │   └── manager.go           # Template management
│   └── handler/
│       └── handler.go           # gRPC handlers
├── proto/
│   └── notification/
│       └── v1/
│           └── notification.proto  # gRPC protobuf spec
├── config.yaml                  # Конфигурация
├── docker-compose.yml           # Docker orchestration
├── Dockerfile                   # Docker image
├── Makefile                     # Build commands
├── go.mod                       # Go dependencies
└── README.md                    # Документация
```

## PostgreSQL схемы

### notifications
```sql
CREATE TABLE notifications (
    id                  UUID PRIMARY KEY,
    user_id             VARCHAR(255) NOT NULL,
    type                VARCHAR(100) NOT NULL,
    channel             VARCHAR(50) NOT NULL,
    template            VARCHAR(100) NOT NULL,
    title               VARCHAR(500) NOT NULL,
    body                TEXT NOT NULL,
    recipient           VARCHAR(255),
    status              VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    metadata            JSONB,
    created_at          TIMESTAMP WITH TIME ZONE NOT NULL,
    delivered_at        TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_type ON notifications(type);
CREATE INDEX idx_notifications_status ON notifications(status);
CREATE INDEX idx_notifications_created_at ON notifications(created_at);
```

### notification_preferences
```sql
CREATE TABLE notification_preferences (
    user_id             VARCHAR(255) PRIMARY KEY,
    email_enabled       BOOLEAN NOT NULL DEFAULT true,
    push_enabled        BOOLEAN NOT NULL DEFAULT true,
    sms_enabled         BOOLEAN NOT NULL DEFAULT false,
    email_addresses     JSONB DEFAULT '[]',
    device_tokens       JSONB DEFAULT '[]',
    phone_numbers       JSONB DEFAULT '[]',
    updated_at          TIMESTAMP WITH TIME ZONE NOT NULL
);
```

## Инфраструктура

### Связь с другими сервисами

| Сервис | Протокол | Порт | Описание |
|--------|----------|------|----------|
| Order Service | Kafka | 9092 | Подписка на события заказов |
| Payment Service | Kafka | 9092 | Подписка на события платежей |
| PostgreSQL | TCP | 5436 | Хранение уведомлений |
| Redis | TCP | 6379 | Кэш (опционально) |
| SMTP | TCP | 587 | Отправка email |
| Firebase | HTTPS | 443 | Push уведомления |
| Twilio | HTTPS | 443 | SMS уведомления |

## Запуск

### Локально

```bash
# 1. Запустить инфраструктуру
docker-compose up -d postgres redis zookeeper kafka smtp

# 2. Сгенерировать protobuf
make proto

# 3. Собрать
make build

# 4. Запустить сервис
./bin/notification-service
```

### Docker

```bash
# Запустить всё (service + postgres + kafka + redis + smtp)
make docker-up

# Просмотр логов
make docker-logs

# Остановка
make docker-down
```

### Переменные окружения

| Переменная | По умолчанию | Описание |
|-----------|-------------|----------|
| GRPC_PORT | 50056 | Порт gRPC сервера |
| DB_HOST | localhost | Хост PostgreSQL |
| DB_PORT | 5432 | Порт PostgreSQL |
| DB_USER | postgres | Пользователь PostgreSQL |
| DB_PASSWORD | postgres | Пароль PostgreSQL |
| DB_NAME | notification_db | Имя базы данных |
| DB_SSL_MODE | disable | SSL режим |
| REDIS_HOST | localhost | Хост Redis |
| REDIS_PORT | 6379 | Порт Redis |
| KAFKA_BROKERS | localhost:9092 | Kafka брокеры |
| KAFKA_TOPIC_ORDER_CREATED | order.created | Топик order.created |
| KAFKA_TOPIC_ORDER_STATUS_CHANGED | order.status_changed | Топик order.status_changed |
| KAFKA_TOPIC_PAYMENT_COMPLETED | payment.completed | Топик payment.completed |
| KAFKA_TOPIC_PAYMENT_FAILED | payment.failed | Топик payment.failed |
| SMTP_HOST | localhost | Хост SMTP сервера |
| SMTP_PORT | 587 | Порт SMTP сервера |
| SMTP_USERNAME | | Логин SMTP |
| SMTP_PASSWORD | | Пароль SMTP |
| SMTP_FROM_EMAIL | noreply@marketplace.local | Адрес отправителя |
| SMTP_ENABLE_TLS | true | Включить TLS |
| PUSH_ENABLED | false | Включить push |
| PUSH_PROVIDER | firebase | Провайдер push |
| SMS_ENABLED | false | Включить SMS |
| SMS_PROVIDER | twilio | Провайдер SMS |
| LOG_LEVEL | info | Уровень логирования |
| LOG_FORMAT | json | Формат логирования |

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
