.PHONY: help build run test docker-up docker-down lint clean

help:
	@echo "Available commands:"
	@echo "  make build       - build the binary"
	@echo "  make run         - run locally"
	@echo "  make test        - run tests"
	@echo "  make docker-up   - start with docker-compose"
	@echo "  make docker-down - stop docker-compose"
	@echo "  make lint        - run golangci-lint"
	@echo "  make clean       - remove build artifacts"

build:
	go build -o bin/bff-server ./cmd/server/main.go

run:
	go run ./cmd/server/main.go

test:
	go test ./... -v -cover

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down -v

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/
	go clean
