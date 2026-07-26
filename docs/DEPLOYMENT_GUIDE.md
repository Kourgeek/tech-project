# Deployment Guide — HyperScale Marketplace MVP

> Полное руководство по деплою всех сервисов платформы.

---

## Table of Contents

1. [Quick Start](#quick-start)
2. [Local Development](#local-development)
3. [Production Deployment (Kubernetes Helm)](#production-deployment-kubernetes-helm)
4. [Monitoring Setup](#monitoring-setup)
5. [Troubleshooting](#troubleshooting)

---

## Quick Start

### Prerequisites

| Tool | Minimum Version |
|------|----------------|
| Docker | 24.0 |
| Docker Compose | 2.20 |
| Kubernetes (for production) | 1.28+ |
| Helm | 3.14+ |
| kubectl | 1.28+ |
| Go | 1.21+ |
| Node.js | 18+ |
| Python | 3.11+ |

### Deploy All Services with Docker Compose

```bash
# Clone the project
cd basic_project

# Start all MVP services (catalog, search, postgres, elasticsearch, kibana, cart, redis)
docker-compose up -d

# Verify services
docker-compose ps
```

**Services started:**

| Service | Port | Description |
|---------|------|-------------|
| catalog-service | 50051 (gRPC), 8080 (REST) | Product, category, brand management |
| postgres | 5432 | PostgreSQL 16 — catalog data |
| search-service | 50052 (gRPC), 8081 (REST) | Product text search |
| elasticsearch | 9200 | Elasticsearch 8.12.0 — search index |
| kibana | 5601 | Kibana — log visualization |
| cart-service | 8081 (REST), 50053 (gRPC) | Shopping cart |
| redis-cart | 6380 | Redis 7 — cart persistence |

### Quick Health Checks

```bash
# Catalog service health
curl http://localhost:8080/health

# Search service health
curl http://http://localhost:8081/health

# Cart service health
curl http://localhost:8081/health

# Elasticsearch
curl http://localhost:9200/_cluster/health

# PostgreSQL
docker exec catalog-postgres pg_isready -U catalog

# Redis
docker exec cart-redis redis-cli ping
```

---

## Local Development

### Per-Service Development

#### Catalog Service

```bash
cd projects/catalog-service

# Build
make build

# Run locally (requires PostgreSQL :5432 and Redis :6379)
make run

# Run with Docker
make docker-up

# Apply migrations
make migrate-up

# Stop
make docker-down

# View logs
make docker-logs
```

#### Auth Service

```bash
cd projects/auth-service

make build
make run
make docker-up
make migrate-up
make docker-down
```

#### Cart Service

```bash
cd projects/cart-service

make build
make run
make docker-up
make docker-down
```

#### Order Service

```bash
cd projects/order-service

make build
make proto          # Generate protobuf code
make run
make docker-up
make docker-down
```

#### Search Service

```bash
cd projects/search-service

make build
make run
make docker-up
make docker-down
```

#### Payment Service

```bash
cd projects/payment-service

make build
make run
make docker-up
make docker-down
```

#### Notification Service

```bash
cd projects/notification-service

make build
make run
make docker-up
make docker-down
```

#### User Service

```bash
cd projects/user-service

make build
make run
make docker-up
make docker-down
```

#### Seller Service

```bash
cd projects/seller-service

make build
make run
make docker-up
make docker-down
```

#### BFF Service

```bash
cd projects/bff-service

make build
make run
make docker-up
make docker-down
```

### Running All Services Locally

```bash
# From project root
make verify    # lint + test + security + docs check
make lint      # golangci-lint on all services
make test      # go test on all services
make security  # trivy security scan

# Start GitLab locally (optional)
make gitlab-up
# Available at http://localhost:8929

# Stop GitLab
make gitlab-down
```

### Local Infrastructure Services

```bash
# PostgreSQL only
docker run -d --name marketplace-postgres \
  -e POSTGRES_USER=marketplace \
  -e POSTGRES_PASSWORD=marketplace \
  -e POSTGRES_DB=marketplace \
  -p 5432:5432 \
  postgres:16-alpine

# Redis only
docker run -d --name marketplace-redis \
  -p 6379:6379 \
  redis:7-alpine

# Elasticsearch only
docker run -d --name marketplace-es \
  -e "discovery.type=single-node" \
  -e "xpack.security.enabled=false" \
  -e "ES_JAVA_OPTS=-Xms512m -Xmx512m" \
  -p 9200:9200 \
  -p 9300:9300 \
  elasticsearch:8.12.0

# Kafka (for order service)
# Use the docker-compose from infra/docker/ directory
```

---

## Production Deployment (Kubernetes Helm)

### Architecture Overview

```
                          ┌──────────────┐
                          │  Ingress /   │
                          │  Load Balancer│
                          └──────┬───────┘
                                 │
              ┌──────────────────┼──────────────────┐
              │                  │                  │
              v                  v                  v
     ┌──────────────┐  ┌──────────────┐  ┌──────────────┐
     │  BFF Service │  │  Auth Service│  │  Seller API  │
     │  (HTTP 8091) │  │  (gRPC 50052)│  │  (HTTP 8090) │
     └──────┬───────┘  └──────┬───────┘  └──────┬───────┘
            │                 │                 │
            └─────────────────┼─────────────────┘
                              │
              ┌───────────────┼───────────────┐
              │               │               │
              v               v               v
     ┌──────────────┐  ┌──────────────┐  ┌──────────────┐
     │ Catalog      │  │  Order       │  │  Payment     │
     │  (gRPC 50051)│  │  (gRPC)      │  │  (HTTP 8087) │
     └──────┬───────┘  └──────┬───────┘  └──────┬───────┘
            │                 │                 │
            └─────────────────┼─────────────────┘
                              │
              ┌───────────────┼───────────────┐
              │               │               │
              v               v               v
     ┌──────────────┐  ┌──────────────┐  ┌──────────────┐
     │  Cart        │  │ Notification │  │  Kafka       │
     │  (Redis)     │  │  (Redis)     │  │  Cluster     │
     └──────────────┘  └──────────────┘  └──────────────┘
                              │
              ┌───────────────┼───────────────┐
              │               │               │
              v               v               v
     ┌──────────────┐  ┌──────────────┐  ┌──────────────┐
     │ PostgreSQL   │  │ Elasticsearch│  │   Redis      │
     │   (16)       │  │   (8.12)     │  │    (7)       │
     └──────────────┘  └──────────────┘  └──────────────┘
```

### Prerequisites for Kubernetes

```bash
# Install Helm
# https://helm.sh/docs/intro/install/

# Configure kubectl for your cluster
kubectl config use-context <your-cluster>

# Create namespace
kubectl create namespace marketplace

# Create secrets (adjust values for production)
kubectl create secret generic marketplace-secrets \
  --from-literal=jwt-secret='<your-jwt-secret>' \
  --from-literal=redis-password='<your-redis-password>' \
  --from-literal=stripe-api-key='<your-stripe-key>' \
  -n marketplace

# Create ConfigMap for shared config
kubectl create configmap marketplace-config \
  --from-file=infra/cicd/config \
  -n marketplace
```

### Helm Charts Structure

```
infra/k8s/
├── base/
│   ├── catalog-service/
│   ├── auth-service/
│   ├── cart-service/
│   ├── order-service/
│   ├── payment-service/
│   ├── notification-service/
│   ├── user-service/
│   ├── seller-service/
│   ├── search-service/
│   ├── bff-service/
│   └── common/
│       ├── postgres.yaml
│       ├── redis.yaml
│       └── elasticsearch.yaml
└── overlays/
    ├── staging/
    └── production/
```

### Deploy with Helm

#### Staging Environment

```bash
# Navigate to the service directory
cd infra/k8s/base/catalog-service

# Build the Helm chart
helm package .

# Install to staging
helm install catalog-service ./catalog-service-*.tgz \
  --namespace marketplace-staging \
  --set replicaCount=2 \
  --set resources.requests.memory="256Mi" \
  --set resources.requests.cpu="100m" \
  --set resources.limits.memory="512Mi" \
  --set resources.limits.cpu="500m" \
  --set image.tag=staging \
  --set env.DB_HOST=postgres-marketplace \
  --set env.REDIS_HOST=redis-marketplace \
  --set env.LOG_LEVEL=debug

# Verify deployment
kubectl rollout status deployment/catalog-service -n marketplace-staging
kubectl get pods -n marketplace-staging
```

#### Production Environment

```bash
# Deploy all services
for service in catalog auth cart order payment notification user seller bff search; do
  helm install $service ./infra/k8s/base/$service \
    --namespace marketplace \
    --set replicaCount=3 \
    --set resources.requests.memory="512Mi" \
    --set resources.requests.cpu="250m" \
    --set resources.limits.memory="1Gi" \
    --set resources.limits.cpu="1000m" \
    --set image.tag=latest
done

# Verify all deployments
kubectl get deploy -n marketplace
kubectl get svc -n marketplace
kubectl get pods -n marketplace
```

### Kustomize Alternative

```bash
# Apply base manifests with Kustomize overlay
kubectl apply -k infra/k8s/overlays/staging/

# Production overlay
kubectl apply -k infra/k8s/overlays/production/

# Verify
kubectl get all -n marketplace
```

### Ingress Configuration

```yaml
# infra/k8s/base/ingress.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: marketplace-ingress
  annotations:
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/rate-limit: "100"
spec:
  rules:
    - host: api.marketplace.local
      http:
        paths:
          - path: /api/v1/catalog
            pathType: Prefix
            backend:
              service:
                name: catalog-service
                port:
                  number: 8080
          - path: /api/v1/auth
            pathType: Prefix
            backend:
              service:
                name: auth-service
                port:
                  number: 8082
          - path: /api/v1/cart
            pathType: Prefix
            backend:
              service:
                name: cart-service
                port:
                  number: 8081
          - path: /api/v1/orders
            pathType: Prefix
            backend:
              service:
                name: order-service
                port:
                  number: 8083
          - path: /api/v1/search
            pathType: Prefix
            backend:
              service:
                name: search-service
                port:
                  number: 8081
          - path: /api/v1/bff
            pathType: Prefix
            backend:
              service:
                name: bff-service
                port:
                  number: 8091
  tls:
    - hosts:
        - api.marketplace.local
      secretName: marketplace-tls
```

### Horizontal Pod Autoscaler

```yaml
# infra/k8s/base/hpa.yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: marketplace-hpa
  namespace: marketplace
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: bff-service
  minReplicas: 3
  maxReplicas: 10
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
    - type: Resource
      resource:
        name: memory
        target:
          type: Utilization
          averageUtilization: 80
```

---

## Monitoring Setup

### Prometheus + Grafana Stack

#### Start Monitoring Stack

```bash
cd monitoring
docker-compose up -d

# Verify components
curl http://localhost:9090/-/healthy      # Prometheus
curl http://localhost:3000/api/health       # Grafana
curl http://localhost:9100/metrics          # Node Exporter
curl http://localhost:9115/-/healthy        # Blackbox Exporter
```

#### Access Dashboards

| Interface | URL | Credentials |
|-----------|-----|-------------|
| Grafana | http://localhost:3000 | admin / admin |
| Prometheus | http://localhost:9090 | - |
| Node Exporter | http://localhost:9100/metrics | - |
| Blackbox Exporter | http://localhost:9115 | - |
| Kibana | http://localhost:5601 | - |

### Grafana Dashboards

| Dashboard | Description |
|-----------|-------------|
| Marketplace Overview | Request rate, latency, error rate, uptime per service |
| HTTP Requests & Latency | Detailed HTTP metrics with p50/p95/p99 percentiles |
| Go Runtime Metrics | Goroutines, GC, memory stats for Go services |
| Infrastructure / Node Metrics | CPU, memory, disk, network per node |
| Service Health Checks | Blackbox health check results |

### Alert Rules

| Alert | Condition | Severity |
|-------|-----------|----------|
| ServiceDown | `up == 0` for 2m | critical |
| ServiceHighLatency | p95 latency > 500ms for 5m | warning |
| ServiceHighErrorRate | 5xx rate > 5% for 5m | critical |
| HighMemoryUsage | Node memory > 80% for 5m | warning |
| HighCPUUsage | Node CPU > 80% for 5m | warning |
| ContainerHighMemoryUsage | Container memory > 85% of limit | warning |
| ContainerRestarts | Container restarted in 15m | warning |
| KafkaConsumerLag | Consumer lag > 10000 messages | warning |
| DatabaseConnectionPoolExhausted | Connection pool > 90% | critical |
| SlowQueries | Slow queries rate > 0.1/s | warning |

### Adding a New Service to Monitoring

```yaml
# 1. Add scrape config to monitoring/prometheus/prometheus.yml
  - job_name: "new-service"
    scrape_interval: 10s
    static_configs:
      - targets: ["new-service:8080"]
        labels:
          service: "new-service"
          tier: "backend"
    metrics_path: /metrics

# 2. Add health check target to blackbox section
      - "http://new-service:8080/health"

# 3. Ensure service exposes /health, /ready, /metrics endpoints
```

---

## Troubleshooting

### Docker Compose Issues

#### Service won't start

```bash
# Check logs
docker-compose logs <service-name>

# Check if port is in use
netstat -ano | findstr :<port>

# Restart a specific service
docker-compose up -d --force-recreate <service-name>

# Full restart
docker-compose down
docker-compose up -d
```

#### PostgreSQL connection refused

```bash
# Check if PostgreSQL is healthy
docker exec catalog-postgres pg_isready -U catalog

# Check logs
docker logs catalog-postgres

# Wait for PostgreSQL to be ready (depends_on handles this automatically)
```

#### Elasticsearch health check failing

```bash
# Check ES logs
docker logs elasticsearch

# Test ES manually
curl http://localhost:9200/_cluster/health

# If ES is not ready, wait and retry
# The healthcheck retries 20 times with 10s interval
```

### Kubernetes Issues

#### Pod not starting

```bash
# Check pod status
kubectl get pods -n marketplace

# Check pod events
kubectl describe pod <pod-name> -n marketplace

# Check logs
kubectl logs <pod-name> -n marketplace

# Check previous logs (if crashing loop)
kubectl logs <pod-name> -n marketplace --previous
```

#### Service not reachable

```bash
# Check service endpoints
kubectl get svc -n marketplace
kubectl get endpoints -n marketplace

# Test connectivity from within cluster
kubectl run --rm -it --restart=Never debug \
  --image=busybox -- sh -c "wget -qO- http://<service>:<port>/health"

# Check network policies
kubectl get networkpolicy -n marketplace
```

#### Helm deployment issues

```bash
# Check release status
helm list -n marketplace
helm status <release-name> -n marketplace

# Rollback to previous version
helm rollback <release-name> <revision> -n marketplace

# Upgrade with values override
helm upgrade <release-name> ./chart \
  --set image.tag=v1.2.0 \
  --set replicaCount=3 \
  -n marketplace

# Debug template rendering
helm template <release-name> ./chart -n marketplace
```

### CI/CD Issues

#### Lint fails

```bash
# Run lint locally
make lint-all

# Or for specific service
cd projects/<service-name>
golangci-lint run
```

#### Tests fail

```bash
# Run tests for specific service
cd projects/<service-name>
go test ./... -v

# Run with coverage
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

#### Docker build fails

```bash
# Build locally
cd projects/<service-name>
docker build -t <service-name>:test .

# Check Docker daemon
docker info

# Clear build cache
docker builder prune -f
```

### Monitoring Issues

#### Prometheus not scraping targets

```bash
# Check Prometheus targets
curl http://localhost:9090/api/v1/targets | jq '.data.activeTargets[] | .labels.job, .health'

# Check Prometheus logs
docker logs prometheus

# Check connectivity from Prometheus container
docker exec prometheus curl -s http://catalog-service:8080/health
```

#### Grafana not connecting to Prometheus

```bash
# Check Grafana logs
docker logs grafana

# Test connectivity
docker exec grafana curl -s http://prometheus:9090/api/v1/status/config

# Restart Grafana
docker-compose restart grafana
```

#### Alerts not firing

```bash
# Check alert rules
curl http://localhost:9090/api/v1/rules

# Check active alerts
curl http://localhost:9090/api/v1/alerts

# Verify Alertmanager config
curl http://localhost:9093/-/healthy
```

### Common Error Fixes

| Error | Cause | Fix |
|-------|-------|-----|
| `connection refused` | Service not started | `docker-compose up -d <service>` |
| `port already in use` | Port conflict | Change port in docker-compose.yml |
| `database is not ready` | DB health check not passed | Wait, check `docker logs postgres` |
| `image not found` | Docker image missing | `docker-compose build` |
| `OOMKilled` | Memory limit too low | Increase resources in K8s/Helm values |
| `CrashLoopBackOff` | Application error | `kubectl logs <pod>`, check logs |
| `ImagePullBackOff` | Registry auth issue | `kubectl describe pod`, check secrets |
| `pending` (pod) | No node resources | Check node capacity, scale cluster |
