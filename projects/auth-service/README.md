# Auth Service

Auth Service - микросервис аутентификации и авторизации для маркетплейса.

## Функционал

- **Регистрация** пользователей (email, password)
- **Авторизация** (email, password) -> JWT (Access + Refresh tokens)
- **Валидация** JWT токенов (middleware)
- **Logout** (blacklisting Refresh token)
- **Восстановление пароля** (заглушка для email)

## Безопасность

- Хэширование паролей (bcrypt)
- JWT с expiration time (15m Access, 7d Refresh)
- Rate limiting (middleware)
- Redis для blacklisting токенов

## Структура проекта

```
auth-service/
├── cmd/
│   └── server/
│       └── main.go              # Точка входа
├── internal/
│   ├── config/
│   │   └── config.go            # Конфигурация
│   ├── handler/
│   │   └── auth_handler.go      # gRPC handlers
│   ├── middleware/
│   │   └── auth_middleware.go   # JWT middleware, rate limiter
│   ├── model/
│   │   └── user.go              # Модели данных
│   ├── repository/
│   │   ├── user_repository.go        # PostgreSQL repository
│   │   └── refresh_token_repository.go # Redis repository
│   ├── service/
│   │   └── auth_service.go    # Бизнес-логика
│   └── token/
│       └── jwt.go              # JWT generation/validation
├── proto/
│   └── auth/
│       └── v1/
│           └── auth.proto      # gRPC service definition
├── tests/
│   ├── unit/                  # Unit tests
│   └── integration/           # Integration tests
├── scripts/
├── config.yaml                # Конфигурация
├── docker-compose.yml         # Docker services
├── Dockerfile                 # Docker image
├── Makefile                   # Build commands
├── go.mod                     # Go dependencies
└── README.md                  # Документация
```

## Быстрый старт

### 1. Запуск через Docker Compose

```bash
cd projects/auth-service
docker-compose up -d
```

### 2. Локальный запуск

```bash
# Запуск PostgreSQL и Redis
docker-compose up -d postgres redis

# Запуск сервиса
make run
```

### 3. Переменные окружения

| Переменная | Описание | По умолчанию |
|---|---|---|
| `GRPC_PORT` | Порт gRPC сервера | `50052` |
| `DB_HOST` | Хост PostgreSQL | `localhost` |
| `DB_PORT` | Порт PostgreSQL | `5432` |
| `DB_USER` | Пользователь PostgreSQL | `postgres` |
| `DB_PASSWORD` | Пароль PostgreSQL | `postgres` |
| `DB_NAME` | Имя БД | `auth_db` |
| `DB_SSL_MODE` | Режим SSL | `disable` |
| `REDIS_HOST` | Хост Redis | `localhost` |
| `REDIS_PORT` | Порт Redis | `6379` |
| `JWT_ACCESS_SECRET` | Секрет для access token | `auth-service-secret-access-key-change-in-production` |
| `JWT_REFRESH_SECRET` | Секрет для refresh token | `auth-service-secret-refresh-key-change-in-production` |
| `JWT_ACCESS_EXPIRATION` | Время жизни access token (сек) | `900` (15 мин) |
| `JWT_REFRESH_EXPIRATION` | Время жизни refresh token (сек) | `604800` (7 дней) |
| `LOG_LEVEL` | Уровень логирования | `info` |

## gRPC API

### AuthService

#### Register

Регистрация нового пользователя.

**Request:**
```protobuf
RegisterRequest {
  email: "user@example.com"
  password: "securePassword123"
  first_name: "John"
  last_name: "Doe"
}
```

**Response:**
```protobuf
RegisterResponse {
  id: "550e8400-e29b-41d4-a716-446655440000"
  email: "user@example.com"
  first_name: "John"
  last_name: "Doe"
  created_at: "2024-01-01T00:00:00Z"
}
```

#### Login

Авторизация пользователя.

**Request:**
```protobuf
LoginRequest {
  email: "user@example.com"
  password: "securePassword123"
}
```

**Response:**
```protobuf
LoginResponse {
  access_token: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  refresh_token: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  access_expires_at: "2024-01-01T00:15:00Z"
  refresh_expires_at: "2024-01-08T00:00:00Z"
  user_id: "550e8400-e29b-41d4-a716-446655440000"
  email: "user@example.com"
  first_name: "John"
  last_name: "Doe"
}
```

#### Refresh

Обновление access токена.

**Request:**
```protobuf
RefreshRequest {
  refresh_token: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response:**
```protobuf
RefreshResponse {
  access_token: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  refresh_token: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  access_expires_at: "2024-01-01T00:15:00Z"
  refresh_expires_at: "2024-01-08T00:00:00Z"
}
```

#### Logout

Выход из системы (blacklisting refresh token).

**Request:**
```protobuf
LogoutRequest {
  refresh_token: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response:**
```protobuf
LogoutResponse {
  success: true
  message: "successfully logged out"
}
```

#### ForgotPassword

Запрос на восстановление пароля.

**Request:**
```protobuf
ForgotPasswordRequest {
  email: "user@example.com"
}
```

**Response:**
```protobuf
ForgotPasswordResponse {
  success: true
  message: "if the email exists, a reset link has been sent"
}
```

## Использование токенов

### Авторизованные запросы

Добавьте заголовок `authorization` с Bearer токеном:

```
authorization: Bearer <access_token>
```

### Пример с grpcurl

```bash
# Регистрация
grpcurl -plaintext -d '{"email":"user@example.com","password":"securePassword123","first_name":"John","last_name":"Doe"}' \
  localhost:50052 auth.v1.AuthService/Register

# Логин
grpcurl -plaintext -d '{"email":"user@example.com","password":"securePassword123"}' \
  localhost:50052 auth.v1.AuthService/Login

# Обновление токена
grpcurl -plaintext -d '{"refresh_token":"<refresh_token>"}' \
  localhost:50052 auth.v1.AuthService/Refresh

# Выход
grpcurl -plaintext -d '{"refresh_token":"<refresh_token>"}' \
  localhost:50052 auth.v1.AuthService/Logout

# Восстановление пароля
grpcurl -plaintext -d '{"email":"user@example.com"}' \
  localhost:50052 auth.v1.AuthService/ForgotPassword
```

### Пример с curl (для тестирования)

```bash
# Регистрация
curl -X POST http://localhost:50052/auth.v1.AuthService/Register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"securePassword123","first_name":"John","last_name":"Doe"}'

# Логин
curl -X POST http://localhost:50052/auth.v1.AuthService/Login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"securePassword123"}'
```

## Команды Makefile

```bash
# Сборка
make build

# Запуск
make run

# Тесты
make test
make test-unit
make test-integration
make test-coverage

# Linting
make lint

# Форматирование
make format

# Генерация protobuf
make proto

# Docker
make docker-build
make docker-up
make docker-down
make docker-logs
```

## Интеграция с Catalog Service

Auth Service взаимодействует с Catalog Service через gRPC:

- **Получение информации о пользователе** (для авторизации продавцов)
- **Валидация токенов** для защищенных эндпоинтов Catalog Service

### Пример вызова из Catalog Service

```go
// В Catalog Service middleware
func (m *AuthMiddleware) AuthRequired(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
    // Извлечение токена
    token := extractToken(md)
    
    // Вызов Auth Service для валидации
    authClient := authv1.NewAuthServiceClient(conn)
    resp, err := authClient.ValidateToken(ctx, &authv1.ValidateTokenRequest{
        Token: token,
    })
    if err != nil {
        return nil, status.Error(codes.Unauthenticated, "invalid token")
    }
    
    // Добавление user_id в контекст
    ctx = context.WithValue(ctx, "user_id", resp.UserId)
    
    return handler(ctx, req)
}
```

## Мониторинг

- **Health Check**: gRPC health service на `/grpc.health.v1.Health/Check`
- **Логирование**: JSON формат, уровень настраивается через `LOG_LEVEL`
- **Метрики**: Prometheus exporter (в разработке)

## Разработка

### Генерация protobuf

```bash
make proto
```

### Запуск тестов

```bash
make test
```

### Код-стайл

```bash
make format
make lint
```

## Лицензия

MIT
