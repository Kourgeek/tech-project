.PHONY: test test-coverage test-v test-short test-auth test-catalog test-cart test-order test-bff test-e2e test-race lint fmt docker-up docker-down docker-clean clean help

BFF_URL ?= http://localhost:8080
TEST_TIMEOUT ?= 60s
TEST_SHORT ?= false
TEST_COVERAGE ?= false
TEST_RACE ?= false

test:
	@echo "Running all integration tests..."
	@BFF_URL=$(BFF_URL) \
	TEST_TIMEOUT=$(TEST_TIMEOUT) \
	TEST_SHORT=$(TEST_SHORT) \
	go test ./integration/... -timeout $(TEST_TIMEOUT) -count=1

test-coverage:
	@echo "Running tests with coverage..."
	@BFF_URL=$(BFF_URL) \
	TEST_TIMEOUT=$(TEST_TIMEOUT) \
	TEST_SHORT=$(TEST_SHORT) \
	go test ./integration/... -timeout $(TEST_TIMEOUT) -count=1 -coverprofile=coverage.out
	@echo "Coverage report:"
	@go tool cover -func=coverage.out

test-v:
	@echo "Running all tests with verbose output..."
	@BFF_URL=$(BFF_URL) \
	TEST_TIMEOUT=$(TEST_TIMEOUT) \
	TEST_SHORT=$(TEST_SHORT) \
	go test ./integration/... -timeout $(TEST_TIMEOUT) -count=1 -v

test-short:
	@echo "Running tests in short mode..."
	@BFF_URL=$(BFF_URL) \
	TEST_TIMEOUT=$(TEST_TIMEOUT) \
	go test ./integration/... -timeout $(TEST_TIMEOUT) -count=1 -short

test-auth:
	@echo "Running auth tests..."
	@BFF_URL=$(BFF_URL) \
	TEST_TIMEOUT=$(TEST_TIMEOUT) \
	TEST_SHORT=$(TEST_SHORT) \
	go test ./integration/... -timeout $(TEST_TIMEOUT) -count=1 -v -run TestAuth

test-catalog:
	@echo "Running catalog tests..."
	@BFF_URL=$(BFF_URL) \
	TEST_TIMEOUT=$(TEST_TIMEOUT) \
	TEST_SHORT=$(TEST_SHORT) \
	go test ./integration/... -timeout $(TEST_TIMEOUT) -count=1 -v -run TestCatalog

test-cart:
	@echo "Running cart tests..."
	@BFF_URL=$(BFF_URL) \
	TEST_TIMEOUT=$(TEST_TIMEOUT) \
	TEST_SHORT=$(TEST_SHORT) \
	go test ./integration/... -timeout $(TEST_TIMEOUT) -count=1 -v -run TestCart

test-order:
	@echo "Running order tests..."
	@BFF_URL=$(BFF_URL) \
	TEST_TIMEOUT=$(TEST_TIMEOUT) \
	TEST_SHORT=$(TEST_SHORT) \
	go test ./integration/... -timeout $(TEST_TIMEOUT) -count=1 -v -run TestOrder

test-bff:
	@echo "Running BFF tests..."
	@BFF_URL=$(BFF_URL) \
	TEST_TIMEOUT=$(TEST_TIMEOUT) \
	TEST_SHORT=$(TEST_SHORT) \
	go test ./integration/... -timeout $(TEST_TIMEOUT) -count=1 -v -run TestBFF

test-e2e:
	@echo "Running e2e checkout tests..."
	@BFF_URL=$(BFF_URL) \
	TEST_TIMEOUT=$(TEST_TIMEOUT) \
	TEST_SHORT=$(TEST_SHORT) \
	go test ./integration/... -timeout $(TEST_TIMEOUT) -count=1 -v -run TestE2E

test-race:
	@echo "Running tests with race detector..."
	@BFF_URL=$(BFF_URL) \
	TEST_TIMEOUT=$(TEST_TIMEOUT) \
	go test ./integration/... -timeout $(TEST_TIMEOUT) -count=1 -race

lint:
	@echo "Running golangci-lint..."
	@golangci-lint run ./...

fmt:
	@echo "Formatting Go code..."
	@gofmt -s -w ./

docker-up:
	@echo "Starting test services..."
	@docker compose -f docker-compose.test.yml up -d

docker-down:
	@echo "Stopping test services..."
	@docker compose -f docker-compose.test.yml down

docker-clean:
	@echo "Cleaning up test services..."
	@docker compose -f docker-compose.test.yml down -v --remove-orphans

clean:
	@echo "Cleaning test artifacts..."
	@rm -f coverage.out
	@rm -f *.test
	@echo "Done."

help:
	@echo "Integration Tests Makefile"
	@echo ""
	@echo "Available commands:"
	@echo "  make test          - Run all integration tests"
	@echo "  make test-coverage - Run tests with coverage"
	@echo "  make test-v        - Run all tests with verbose output"
	@echo "  make test-short    - Run tests in short mode (skip slow tests)"
	@echo "  make test-auth     - Run auth tests"
	@echo "  make test-catalog  - Run catalog tests"
	@echo "  make test-cart     - Run cart tests"
	@echo "  make test-order    - Run order tests"
	@echo "  make test-bff      - Run BFF tests"
	@echo "  make test-e2e      - Run e2e checkout tests"
	@echo "  make test-race     - Run tests with race detector"
	@echo "  make lint          - Run golangci-lint"
	@echo "  make fmt           - Format Go code"
	@echo "  make docker-up     - Start test services"
	@echo "  make docker-down   - Stop test services"
	@echo "  make docker-clean  - Stop and remove test services"
	@echo "  make clean         - Clean test artifacts"
	@echo "  make help          - Show this help"
	@echo ""
	@echo "Environment variables:"
	@echo "  BFF_URL       - BFF service URL (default: http://localhost:8080)"
	@echo "  TEST_TIMEOUT  - Test timeout (default: 60s)"
	@echo "  TEST_SHORT    - Run in short mode (default: false)"
	@echo "  TEST_COVERAGE - Enable coverage (default: false)"
	@echo "  TEST_RACE     - Enable race detector (default: false)"
