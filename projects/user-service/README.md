# User Service

Микросервис для управления профилями пользователей, адресами доставки и списком избранного (wishlist).

## Архитектура

```
projects/user-service/
├── cmd/server/main.go           # Точка входа, инициализация
├── internal/
│   ├── config/                  # Конфигурация (DB, Redis)
│   ├── model/                   # Модели данных (User, Address, WishlistItem)
│   ├── redis_cache/             # Redis кэш
│   ├── user/
│   │   ├── repository/          # Репозиторий пользователей
│   │   ├── service/             # Бизнес-логика пользователей
│   │   └── handler/             # gRPC handler
│   ├── address/
│   │   ├── repository/          # Репозиторий адресов
│   │   └── service/             # Бизнес-логика адресов
│   └── wishlist/
│       ├── repository/          # Репозиторий wishlist
│       └── service/             # Бизнес-логика wishlist
├── proto/user/v1/user.proto     # gRPC protobuf spec
├── config.yaml                  # Конфигурация
├── docker-compose.yml           # Docker инфраструктура
├── Dockerfile                   # Docker образ
├── Makefile                     # Команды сборки
└── go.mod                       # Go модуль
```

## Стек

- **Go 1.21**
- **gRPC** (protobuf)
- **PostgreSQL 16** (данные)
- **Redis 7** (кэш профилей)
- **GORM** (ORM)

## API (gRPC)

### Профиль пользователя

| Метод | Описание |
|-------|----------|
| `GetUser(userId)` | Получить профиль пользователя |
| `UpdateUser(userId, profile)` | Обновить профиль пользователя |

### Адреса доставки

| Метод | Описание |
|-------|----------|
| `AddAddress(userId, address)` | Добавить адрес доставки |
| `UpdateAddress(userId, addressId, address)` | Обновить адрес |
| `DeleteAddress(userId, addressId)` | Удалить адрес |
| `GetUserAddresses(userId)` | Получить список адресов |

### Wishlist (Избранное)

| Метод | Описание |
|-------|----------|
| `AddToWishlist(userId, productId)` | Добавить товар в избранное |
| `GetUserWishlist(userId)` | Получить список избранного |
| `RemoveFromWishlist(userId, productId)` | Удалить товар из избранного |

## Кэширование

Redis используется для кэширования:
- **Профили пользователей** — TTL 15 мин, ключ `user:profile:{userId}`
- **Адреса доставки** — TTL 10 мин, ключ `user:addresses:{userId}`
- **Wishlist** — TTL 10 мин, ключ `user:wishlist:{userId}`

При обновлении данных кэш инвалидируется.

## Связи между сущностями

```
User (1) ────< (N) Address
User (1) ────< (N) WishlistItem
```

- Один пользователь может иметь много адресов доставки.
- Один пользователь может иметь много записей в wishlist.
- Каждый адрес привязан к одному пользователю.
- Каждая запись wishlist привязана к одному пользователю и одному товару.

## Запуск

### Локальный запуск

1. Запустите PostgreSQL и Redis:

```bash
docker-compose up -d postgres redis
```

2. Запустите сервис:

```bash
go run ./cmd/server/
```

Сервер запустится на порту **50053**.

### Docker

```bash
docker-compose up -d
```

### Остановка

```bash
docker-compose down
```

## Конфигурация

Переменные окружения:

| Переменная | По умолчанию | Описание |
|------------|-------------|----------|
| `GRPC_PORT` | `50053` | Порт gRPC сервера |
| `DB_HOST` | `localhost` | Хост PostgreSQL |
| `DB_PORT` | `5432` | Порт PostgreSQL |
| `DB_USER` | `postgres` | Пользователь БД |
| `DB_PASSWORD` | `postgres` | Пароль БД |
| `DB_NAME` | `user_db` | Имя БД |
| `DB_SSL_MODE` | `disable` | Режим SSL |
| `REDIS_HOST` | `localhost` | Хост Redis |
| `REDIS_PORT` | `6379` | Порт Redis |
| `REDIS_PASSWORD` | `""` | Пароль Redis |
| `REDIS_DB` | `0` | Номер БД Redis |
| `LOG_LEVEL` | `info` | Уровень логирования |

## Примеры gRPC запросов

### GetUser

**Request:**
```protobuf
GetUserRequest {
  user_id: "550e8400-e29b-41d4-a716-446655440000"
}
```

**Response:**
```protobuf
User {
  id: "550e8400-e29b-41d4-a716-446655440000"
  email: "user@example.com"
  phone: "+1234567890"
  first_name: "John"
  last_name: "Doe"
  avatar_url: "https://cdn.example.com/avatar.jpg"
  role: "customer"
  created_at: "2024-01-01T00:00:00Z"
  updated_at: "2024-01-01T00:00:00Z"
}
```

### AddAddress

**Request:**
```protobuf
AddAddressRequest {
  user_id: "550e8400-e29b-41d4-a716-446655440000"
  type: "shipping"
  full_name: "John Doe"
  line1: "123 Main St"
  line2: "Apt 4B"
  city: "New York"
  postal_code: "10001"
  country: "US"
  is_default: true
}
```

**Response:**
```protobuf
Address {
  id: "660e8400-e29b-41d4-a716-446655440001"
  user_id: "550e8400-e29b-41d4-a716-446655440000"
  type: "shipping"
  full_name: "John Doe"
  line1: "123 Main St"
  city: "New York"
  postal_code: "10001"
  country: "US"
  is_default: true
  created_at: "2024-01-01T00:00:00Z"
  updated_at: "2024-01-01T00:00:00Z"
}
```

### AddToWishlist

**Request:**
```protobuf
AddToWishlistRequest {
  user_id: "550e8400-e29b-41d4-a716-446655440000"
  product_id: "prod_abc123"
}
```

**Response:**
```protobuf
WishlistItem {
  id: "770e8400-e29b-41d4-a716-446655440002"
  user_id: "550e8400-e29b-41d4-a716-446655440000"
  product_id: "prod_abc123"
  added_at: "2024-01-01T00:00:00Z"
}
```

## Генерация proto

```bash
make proto
```

## Тесты

```bash
make test-unit
make test-integration
make test-coverage
```
