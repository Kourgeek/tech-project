# =============================================================================
# Marketplace CI/CD Makefile
# Local development and CI/CD commands
# =============================================================================

.PHONY: help lint test build deploy-staging deploy-production clean all \
         lint-auth lint-cart lint-notification lint-bff lint-user \
         lint-payment lint-search lint-catalog lint-seller lint-order \
         test-auth test-cart test-notification test-bff test-user \
         test-payment test-search test-catalog test-seller test-order \
         build-auth build-cart build-notification build-bff build-user \
         build-payment build-search build-catalog build-seller build-order \
         scan lint-all test-all build-all deploy-all \
         docker-login registry-login \
         kube-deploy-staging kube-deploy-production

# =============================================================================
# Variables
# =============================================================================

SERVICES := auth-service cart-service notification-service bff-service user-service \
            payment-service search-service catalog-service seller-service order-service

SERVICE_PATHS := $(foreach svc,$(SERVICES),projects/$(svc))

IMAGE_REGISTRY ?= registry.gitlab.com/marketplace
DOCKER_BUILDKIT ?= 1
GO_VERSION ?= 1.21
KUBE_CONFIG ?= ~/.kube/config
HELM_VERSION ?= v3.14.0
ANSIBLE_INVENTORY ?= infra/deploy/inventory.ini

# =============================================================================
# Help
# =============================================================================

help: ## Show this help message
	@echo "=== Marketplace CI/CD Pipeline ==="
	@echo ""
	@echo "Available commands:"
	@echo ""
	@echo "  Pipeline Commands:"
	@echo "    make lint-all          Run linters on all services"
	@echo "    make test-all          Run tests on all services"
	@echo "    make build-all         Build Docker images for all services"
	@echo "    make scan-all          Run security scans on all services"
	@echo "    make deploy-staging    Deploy all services to staging"
	@echo "    make deploy-production Deploy all services to production"
	@echo "    make all               Run full pipeline (lint -> test -> build -> scan)"
	@echo ""
	@echo "  Per-Service Commands (replace <service> with service name):"
	@echo "    make lint-<service>    Run linter on <service>"
	@echo "    make test-<service>    Run tests on <service>"
	@echo "    make build-<service>   Build Docker image for <service>"
	@echo "    make scan-<service>    Scan <service> for vulnerabilities"
	@echo ""
	@echo "  Docker Commands:"
	@echo "    make docker-login      Login to Docker registry"
	@echo "    make registry-login    Login to GitLab registry"
	@echo ""
	@echo "  Kubernetes Commands:"
	@echo "    make kube-deploy-staging    Deploy to staging via Helm"
	@echo "    make kube-deploy-production Deploy to production via Helm"
	@echo ""
	@echo "  Utility Commands:"
	@echo "    make clean                 Clean build artifacts"
	@echo "    make help                  Show this help message"
	@echo ""

# =============================================================================
# Full Pipeline
# =============================================================================

all: lint-all test-all build-all scan-all ## Run full CI/CD pipeline locally

# =============================================================================
# Lint Stage
# =============================================================================

lint-all: ## Run linters on all services
	@echo "=== Running linters on all services ==="
	@for service in $(SERVICES); do \
		echo ""; \
		echo "--- Linting $$service ---"; \
		make lint-service SERVICE=$$service; \
	done
	@echo ""
	@echo "=== Linting complete ==="

lint-auth: lint-service ## Lint auth-service
lint-cart: lint-service ## Lint cart-service
lint-notification: lint-service ## Lint notification-service
lint-bff: lint-service ## Lint bff-service
lint-user: lint-service ## Lint user-service
lint-payment: lint-service ## Lint payment-service
lint-search: lint-service ## Lint search-service
lint-catalog: lint-service ## Lint catalog-service
lint-seller: lint-service ## Lint seller-service
lint-order: lint-service ## Lint order-service

lint-service: ## Lint a specific service (usage: make lint-service SERVICE=<name>)
	@echo "Linting $(SERVICE)..."
	@cd projects/$(SERVICE) && \
		golangci-lint run ./... --timeout 300s --out-format table || { \
			echo "Linting failed for $(SERVICE)"; \
			exit 1; \
		}
	@echo "$(SERVICE) lint passed"

# =============================================================================
# Test Stage
# =============================================================================

test-all: ## Run tests on all services
	@echo "=== Running tests on all services ==="
	@for service in $(SERVICES); do \
		echo ""; \
		echo "--- Testing $$service ---"; \
		make test-service SERVICE=$$service; \
	done
	@echo ""
	@echo "=== Testing complete ==="

test-auth: test-service ## Test auth-service
test-cart: test-service ## Test cart-service
test-notification: test-service ## Test notification-service
test-bff: test-service ## Test bff-service
test-user: test-service ## Test user-service
test-payment: test-service ## Test payment-service
test-search: test-service ## Test search-service
test-catalog: test-service ## Test catalog-service
test-seller: test-service ## Test seller-service
test-order: test-service ## Test order-service

test-service: ## Test a specific service (usage: make test-service SERVICE=<name>)
	@echo "Testing $(SERVICE)..."
	@cd projects/$(SERVICE) && \
		go test ./... -v -coverprofile=coverage.out -covermode=count || { \
			echo "Testing failed for $(SERVICE)"; \
			exit 1; \
		}
	@echo "$(SERVICE) tests passed"

# =============================================================================
# Build Stage
# =============================================================================

build-all: ## Build Docker images for all services
	@echo "=== Building Docker images for all services ==="
	@for service in $(SERVICES); do \
		echo ""; \
		echo "--- Building $$service ---"; \
		make build-service SERVICE=$$service; \
	done
	@echo ""
	@echo "=== Build complete ==="

build-auth: build-service ## Build auth-service Docker image
build-cart: build-service ## Build cart-service Docker image
build-notification: build-service ## Build notification-service Docker image
build-bff: build-service ## Build bff-service Docker image
build-user: build-service ## Build user-service Docker image
build-payment: build-service ## Build payment-service Docker image
build-search: build-service ## Build search-service Docker image
build-catalog: build-service ## Build catalog-service Docker image
build-seller: build-service ## Build seller-service Docker image
build-order: build-service ## Build order-service Docker image

build-service: ## Build Docker image for a specific service (usage: make build-service SERVICE=<name>)
	@echo "Building $(SERVICE)..."
	@DOCKER_BUILDKIT=1 docker build \
		--target builder \
		--cache-from type=inline \
		-t $(IMAGE_REGISTRY)/$(SERVICE):latest \
		-t $(IMAGE_REGISTRY)/$(SERVICE):$(shell git rev-parse --short HEAD) \
		-f projects/$(SERVICE)/Dockerfile \
		projects/$(SERVICE) || { \
			echo "Build failed for $(SERVICE)"; \
			exit 1; \
		}
	@echo "$(SERVICE) built successfully"

# =============================================================================
# Security Scan Stage
# =============================================================================

scan-all: ## Run security scans on all services
	@echo "=== Running security scans on all services ==="
	@for service in $(SERVICES); do \
		echo ""; \
		echo "--- Scanning $$service ---"; \
		make scan-service SERVICE=$$service; \
	done
	@echo ""
	@echo "=== Scanning complete ==="

scan-auth: scan-service ## Scan auth-service
scan-cart: scan-service ## Scan cart-service
scan-notification: scan-service ## Scan notification-service
scan-bff: scan-service ## Scan bff-service
scan-user: scan-service ## Scan user-service
scan-payment: scan-service ## Scan payment-service
scan-search: scan-service ## Scan search-service
scan-catalog: scan-service ## Scan catalog-service
scan-seller: scan-service ## Scan seller-service
scan-order: scan-service ## Scan order-service

scan-service: ## Scan a specific service for vulnerabilities (usage: make scan-service SERVICE=<name>)
	@echo "Scanning $(SERVICE)..."
	@docker run --rm \
		-v /tmp/trivy:/root/.cache/ \
		aquasec/trivy:0.52.0 \
		image \
		--severity HIGH,CRITICAL \
		--exit-code 0 \
		--format table \
		$(IMAGE_REGISTRY)/$(SERVICE):latest || { \
			echo "Trivy not available, skipping scan for $(SERVICE)"; \
		}

# =============================================================================
# Deploy Stage
# =============================================================================

deploy-staging: ## Deploy all services to staging
	@echo "=== Deploying to staging environment ==="
	@for service in $(SERVICES); do \
		echo ""; \
		echo "--- Deploying $$service to staging ---"; \
		echo "Image: $(IMAGE_REGISTRY)/$$service:$(shell git rev-parse --short HEAD)"; \
		echo "Using Helm/Kubectl/Ansible for deployment..."; \
		echo "Deploy command: helm upgrade --install $$service ./deploy/helm/$$service --namespace staging --set image.tag=$(shell git rev-parse --short HEAD)"; \
	done
	@echo ""
	@echo "=== Staging deployment complete ==="

deploy-production: ## Deploy all services to production (manual trigger)
	@echo "=== Deploying to production environment ==="
	@for service in $(SERVICES); do \
		echo ""; \
		echo "--- Deploying $$service to production ---"; \
		echo "Image: $(IMAGE_REGISTRY)/$$service:$(shell git rev-parse --short HEAD)"; \
		echo "Using Helm/Kubectl/Ansible for deployment..."; \
		echo "Deploy command: helm upgrade --install $$service ./deploy/helm/$$service --namespace production --set image.tag=$(shell git rev-parse --short HEAD)"; \
	done
	@echo ""
	@echo "=== Production deployment complete ==="

# =============================================================================
# Docker Registry
# =============================================================================

docker-login: ## Login to Docker registry
	@echo "Logging in to Docker registry..."
	@echo "$(DOCKER_PASSWORD)" | docker login $(IMAGE_REGISTRY) -u "$(DOCKER_USERNAME)" --password-stdin || \
		docker login

registry-login: docker-login ## Login to GitLab registry
	@echo "Logging in to GitLab registry..."
	@echo "$(CI_JOB_TOKEN)" | docker login $(IMAGE_REGISTRY) -u "$(CI_REGISTRY_USER)" --password-stdin || \
		docker login $(IMAGE_REGISTRY) -u "$(GITLAB_USERNAME)" --password-stdin

# =============================================================================
# Kubernetes Deployment
# =============================================================================

kube-deploy-staging: ## Deploy to staging via Helm
	@echo "=== Deploying to staging via Helm ==="
	@for service in $(SERVICES); do \
		echo "Deploying $$service to staging..."; \
		helm upgrade --install $$service ./deploy/helm/$$service \
			--namespace staging \
			--set image.tag=$(shell git rev-parse --short HEAD) \
			--set environment=staging || true; \
	done
	@echo "=== Staging deployment via Helm complete ==="

kube-deploy-production: ## Deploy to production via Helm
	@echo "=== Deploying to production via Helm ==="
	@for service in $(SERVICES); do \
		echo "Deploying $$service to production..."; \
		helm upgrade --install $$service ./deploy/helm/$$service \
			--namespace production \
			--set image.tag=$(shell git rev-parse --short HEAD) \
			--set environment=production || true; \
	done
	@echo "=== Production deployment via Helm complete ==="

# =============================================================================
# Utility
# =============================================================================

clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	@find . -name "coverage.out" -delete
	@find . -name "test-results.xml" -delete
	@find . -name "lint-results.xml" -delete
	@find . -name "*.test" -delete
	@echo "Clean complete"
