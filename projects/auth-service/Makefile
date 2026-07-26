.PHONY: build run test clean docker-up docker-down docker-build migrate-up migrate-down proto

APP_NAME=auth-service
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_USER ?= postgres
DB_PASSWORD ?= postgres
DB_NAME ?= auth_db

build:
	@echo "Building $(APP_NAME)..."
	go build -o bin/$(APP_NAME) ./cmd/server

run:
	@echo "Running $(APP_NAME)..."
	go run ./cmd/server/

test:
	@echo "Running tests..."
	go test ./tests/... -v -count=1

test-unit:
	@echo "Running unit tests..."
	go test ./tests/unit/... -v -count=1

test-integration:
	@echo "Running integration tests..."
	go test ./tests/integration/... -v -count=1

test-coverage:
	@echo "Running tests with coverage..."
	go test ./tests/... -v -count=1 -coverprofile=coverage.out
	go tool cover -html=coverage.out

lint:
	@echo "Running linter..."
	golangci-lint run ./...

format:
	@echo "Formatting code..."
	go fmt ./...

tidy:
	@echo "Tidying go.mod..."
	go mod tidy

proto:
	@echo "Generating protobuf code..."
	protoc --proto_path=proto --go_out=proto --go-grpc_out=proto proto/auth/v1/auth.proto

clean:
	@echo "Cleaning up..."
	rm -rf bin/
	rm -f coverage.out

docker-build:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):latest .

docker-up:
	@echo "Starting services..."
	docker-compose up -d

docker-down:
	@echo "Stopping services..."
	docker-compose down

docker-logs:
	docker-compose logs -f

migrate-up:
	@echo "Running migrations..."
	@echo "Migrations are handled automatically on startup"

migrate-down:
	@echo "Down migrations not yet implemented"
