# Seller Service

Маркетплейс Seller Service — микросервис для управления продавцами, их профилями, товарами, заказами и статистикой.

## Архитектура

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│ Auth Service │────▶│             │     │ Catalog     │
│              │     │             │────▶│ Service     │
└─────────────┘     │             │     │             │
                     │             │     └─────────────┘
┌─────────────┐     │ Seller      │
│ Order       │────▶│             │
│ Service     │     │             │
└─────────────┘     └─────────────┘
                      ▲
                      │
                  ┌─────────┐
                  │ gRPC    │
                  │Client   │
                  └─────────┘
```

## Стек

- **Язык**: Go 1.21
- **Протокол**: gRPC
- **База данных**: PostgreSQL 16
- **Контейнеризация**: Docker + Docker Compose

## Структура проекта

```
projects/seller-service/
├── cmd/
│   └── server/
│       └── main.go              # Точка входа
├── internal/
│   ├── config/
│   │   └── config.go            # Конфигурация
│   ├── handler/
│   │   └── handler.go           # gRPC handler
│   ├── model/
│   │   └── model.go             # Модели данных
│   ├── repository/
│   │   ├── seller_repo.go       # Seller repository
│   │   ├── account_repo.go      # Account repository
│   │   └── document_repo.go     # Document repository
│   ├── service/
│   │   └── seller_service.go    # Бизнес-логика
│   ├── catalog_client/
│   │   └── client.go            # Клиент к Catalog Service
│   └── order_client/
│       └── client.go            # Клиент к Order Service
├── proto/
│   └── seller/
│       └── v1/
│           └── seller.proto     # gRPC спецификация
├── go.mod
├── go.sum
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## Жизненный цикл продавца

```
┌─────────────┐
│   PENDING   │ ← Регистрация (RegisterSeller)
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  VERIFIED   │ ← Проверка документов (VerifySellerDocument)
└──────┬──────┘
       │
       ▼
┌─────────────┐
│   ACTIVE    │ ← Активный продавец
└──────┬──────┘
       │
       ├──▶ ┌─────────────┐
       │    │ SUSPENDED   │ ← Временная блокировка
       │    └──────┬──────┘
       │           │
       │           ▼
       │    ┌─────────────┐
       │    │   ACTIVE    │ ← Разблокировка
       │    └─────────────┘
       │
       └──▶ ┌─────────────┐
              │ REJECTED   │ ← Отказ в регистрации
              └─────────────┘
              
              └──▶ ┌─────────────┐
                     │ DEACTIVATED │ ← Удаление
                     └─────────────┘
```

## API

### gRPC Endpoints

| Method | Description |
|--------|-------------|
| `RegisterSeller` | Регистрация нового продавца |
| `GetSeller` | Получение информации о продавце |
| `GetSellerByUserId` | Получение продавца по user_id |
| `UpdateSeller` | Обновление профиля продавца |
| `UpdateSellerStatus` | Изменение статуса продавца |
| `DeleteSeller` | Удаление продавца |
| `CreateSellerAccount` | Создание банковского счета |
| `GetSellerAccount` | Получение банковского счета |
| `UpdateSellerAccount` | Обновление банковского счета |
| `UploadSellerDocument` | Загрузка документа |
| `GetSellerDocument` | Получение документа |
| `ListSellerDocuments` | Список документов |
| `VerifySellerDocument` | Проверка документа |
| `GetSellerProducts` | Получение товаров продавца |
| `UpdateProductStatus` | Изменение статуса товара |
| `GetSellerOrders` | Получение заказов продавца |
| `UpdateOrderStatus` | Изменение статуса заказа |
| `GetSellerStats` | Статистика продавца |

### Health Check

- `GET /health` — Проверка здоровья
- `GET /ready` — Проверка готовности

## Модели данных

### Sellers

| Поле | Тип | Описание |
|------|-----|----------|
| id | UUID | Уникальный идентификатор |
| user_id | VARCHAR | ID пользователя |
| business_name | VARCHAR | Название бизнеса |
| business_description | TEXT | Описание бизнеса |
| tax_id | VARCHAR | Налоговый ID |
| logo_url | TEXT | URL логотипа |
| status | VARCHAR | Статус (pending/active/suspended/rejected/deactivated) |
| rating | DOUBLE PRECISION | Рейтинг (0-5) |
| total_ratings | INTEGER | Количество оценок |
| total_sales | BIGINT | Количество продаж |
| total_products | BIGINT | Количество товаров |
| verification_doc_url | TEXT | URL проверочного документа |

### Seller Accounts

| Поле | Тип | Описание |
|------|-----|----------|
| id | UUID | Уникальный идентификатор |
| seller_id | UUID | ID продавца |
| bank_name | VARCHAR | Название банка |
| account_number | VARCHAR | Номер счета |
| routing_number | VARCHAR | Маршрутный номер |
| account_holder_name | VARCHAR | Имя владельца |
| status | VARCHAR | Статус (pending/approved/rejected) |

### Seller Documents

| Поле | Тип | Описание |
|------|-----|----------|
| id | UUID | Уникальный идентификатор |
| seller_id | UUID | ID продавца |
| type | VARCHAR | Тип документа (business_license/tax_certificate/id) |
| file_url | TEXT | URL файла |
| status | VARCHAR | Статус (pending/approved/rejected) |
| verification_notes | TEXT | Заметки проверки |

## Запуск

### 1. Через Docker Compose

```bash
cd projects/seller-service
docker-compose up -d
```

### 2. Локально

```bash
# Запустите PostgreSQL
docker run -d --name seller-db \
  -e POSTGRES_DB=seller_db \
  -e POSTGRES_USER=seller \
  -e POSTGRES_PASSWORD=seller_password \
  -p 5432:5432 \
  postgres:16-alpine

# Запустите сервис
cd projects/seller-service
go run ./cmd/server
```

### 3. Через Dockerfile

```bash
cd projects/seller-service
docker build -t seller-service .
docker run -p 8085:8085 -p 9090:9090 seller-service
```

### Переменные окружения

| Переменная | По умолчанию | Описание |
|------------|-------------|----------|
| PORT | 8085 | Порт HTTP |
| GRPC_PORT | 9090 | Порт gRPC |
| HTTP_PORT | 8085 | Порт health check |
| ENV | development | Окружение |
| LOG_LEVEL | info | Уровень логирования |
| DB_HOST | localhost | Хост PostgreSQL |
| DB_PORT | 5432 | Порт PostgreSQL |
| DB_USER | seller | Пользователь БД |
| DB_PASSWORD | seller_password | Пароль БД |
| DB_NAME | seller_db | Имя БД |
| DB_SSLMODE | disable | Режим SSL |
| CATALOG_HOST | localhost | Хост Catalog Service |
| CATALOG_PORT | 8080 | Порт Catalog Service |
| ORDER_HOST | localhost | Хост Order Service |
| ORDER_PORT | 8081 | Порт Order Service |
| AUTH_HOST | localhost | Хост Auth Service |
| AUTH_PORT | 8082 | Порт Auth Service |

## Примеры gRPC запросов

### Регистрация продавца

**Request:**
```protobuf
RegisterSellerRequest {
  user_id: "usr-123"
  business_name: "My Shop"
  business_description: "Best products"
  tax_id: "TAX-12345"
}
```

**Response:**
```protobuf
Seller {
  id: "seller-456"
  user_id: "usr-123"
  business_name: "My Shop"
  business_description: "Best products"
  tax_id: "TAX-12345"
  status: "pending"
  rating: 0
  total_sales: 0
}
```

### Получение продавца

**Request:**
```protobuf
GetSellerRequest {
  seller_id: "seller-456"
}
```

**Response:**
```protobuf
Seller {
  id: "seller-456"
  user_id: "usr-123"
  business_name: "My Shop"
  status: "active"
  rating: 4.5
  total_sales: 1250
  total_products: 42
}
```

### Получение статистики

**Request:**
```protobuf
GetSellerStatsRequest {
  seller_id: "seller-456"
  period: "monthly"
}
```

**Response:**
```protobuf
SellerStats {
  seller_id: "seller-456"
  total_orders: 1250
  pending_orders: 15
  processing_orders: 30
  shipped_orders: 100
  delivered_orders: 1100
  cancelled_orders: 5
  total_revenue: 125000.00
  average_order_value: 100.00
  rating: 4.5
  total_ratings: 350
  total_products: 42
  active_products: 38
  monthly_revenue: 12500.00
  monthly_orders: 125
  revenue_growth_rate: 5.2
}
```

### Загрузка документа

**Request:**
```protobuf
UploadSellerDocumentRequest {
  seller_id: "seller-456"
  type: "business_license"
  file_url: "https://storage.example.com/docs/license.pdf"
}
```

**Response:**
```protobuf
SellerDocument {
  id: "doc-789"
  seller_id: "seller-456"
  type: "business_license"
  file_url: "https://storage.example.com/docs/license.pdf"
  status: "pending"
}
```

## Тестирование

```bash
go test ./... -v
```

## Лицензия

MIT
