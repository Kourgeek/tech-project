.PHONY: build run test clean docker-up docker-down docker-build migrate-up proto

APP_NAME=payment-service
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_USER ?= postgres
DB_PASSWORD ?= postgres
DB_NAME ?= payment_db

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

lint:
	@echo "Running linter..."
	golangci-lint run ./...

format:
	@echo "Formatting code..."
	go fmt ./...

tidy:
	@echo "Tidying go.mod..."
	go mod tidy

clean:
	@echo "Cleaning up..."
	rm -rf bin/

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

proto:
	@echo "Generating protobuf code..."
	protoc --go_out=proto/gen --go-grpc_out=proto/gen \
		--go_opt=paths=source_relative \
		--go-grpc_opt=paths=source_relative \
		proto/payment/v1/payment.proto

migrate-up:
	@echo "Running database migrations..."
	@echo "Migrations run automatically on startup"
