.PHONY: build run test clean docker-build docker-up docker-down proto

APP_NAME=search-service
VERSION ?= 1.0.0

build:
	@echo "Building $(APP_NAME)..."
	go build -o bin/$(APP_NAME) ./cmd/server

run:
	@echo "Running $(APP_NAME)..."
	go run ./cmd/server/

test:
	@echo "Running tests..."
	go test ./... -v -count=1

test-unit:
	@echo "Running unit tests..."
	go test ./tests/unit/... -v -count=1

test-coverage:
	@echo "Running tests with coverage..."
	go test ./... -v -count=1 -coverprofile=coverage.out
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
	@echo "Generating protobuf files..."
	protoc --proto_path=proto --go_out=proto/gen --go_opt=paths=source_relative \
		--go-grpc_out=proto/gen --go-grpc_opt=paths=source_relative \
		proto/search/v1/search.proto

clean:
	@echo "Cleaning up..."
	rm -rf bin/
	rm -f coverage.out

docker-build:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):$(VERSION) .

docker-up:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

docker-down:
	@echo "Stopping services..."
	docker-compose down

docker-logs:
	docker-compose logs -f

health-check:
	@echo "Checking service health..."
	curl -s http://localhost:8081/health | jq . || echo "Service not available"
