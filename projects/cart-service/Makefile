.PHONY: build run test clean docker-up docker-down docker-build grpc-generate

APP_NAME=cart-service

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

grpc-generate:
	@echo "Generating gRPC code..."
	protoc --proto_path=proto \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/cart/v1/cart.proto
