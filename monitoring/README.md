# Monitoring & Observability Stack

Единый стек мониторинга для Marketplace микросервисов.

## Архитектура

```
┌─────────────┐     ┌──────────────┐     ┌─────────────┐
│  Services    │────>│  Prometheus  │────>│   Grafana   │
│ (10 шт.)    │     │  (Collector) │     │ (Dashboard) │
└─────────────┘     └──────────────┘     └─────────────┘
                            │
                    ┌───────┴────────┐
                    │  Alertmanager  │
                    │  (Alerts)      │
                    └────────────────┘

┌─────────────────┐     ┌──────────────────┐
│  Node Exporter  │────>│  Prometheus      │
│  (Host Metrics) │     │                  │
└─────────────────┘     └──────────────────┘

┌─────────────────┐     ┌──────────────────┐
│ Blackbox Exporter│──> │ Prometheus       │
│  (Health Checks) │     │                  │
└─────────────────┘     └──────────────────┘
```

## Компоненты

| Компонент | Порт | Описание |
|-----------|------|----------|
| Prometheus | 9090 | Сбор метрик и алертинг |
| Grafana | 3000 | Визуализация дашбордов |
| Node Exporter | 9100 | Метрики хоста (CPU, RAM, Disk, Network) |
| Blackbox Exporter | 9115 | Health check внешних сервисов |

## Сервисы мониторинга

| Сервис | Порт | Endpoint |
|--------|------|----------|
| catalog-service | 8080 | /health, /metrics |
| auth-service | 8082 | /health, /metrics |
| search-service | 8081 | /health, /metrics |
| cart-service | 8081 | /health, /metrics |
| order-service | 8083 | /health, /metrics |
| payment-service | 8084 | /health, /metrics |
| notification-service | 8086 | /health, /metrics |
| user-service | 8087 | /health, /metrics |
| seller-service | 8085 | /health, /metrics |
| bff-service | 8085 | /health, /metrics |

## Структура

```
monitoring/
├── docker-compose.yml              # Единый стек мониторинга
├── prometheus/
│   ├── prometheus.yml              # Конфигурация scrape
│   └── alerting_rules.yml          # Правила алертинга
├── grafana/
│   ├── dashboards/
│   │   ├── marketplace-overview.json    # Общий обзор
│   │   ├── infrastructure-node-metrics.json  # Метрики хоста
│   │   ├── http-requests-latency.json   # HTTP метрики
│   │   └── go-runtime-metrics.json      # Go runtime
│   └── provisioning/
│       ├── datasources/
│       │   └── datasources.yml      # Auto-provisioning Prometheus
│       └── dashboards/
│           └── dashboards.yml       # Auto-provisioning dashboards
├── blackbox/
│   └── blackbox.yml               # Конфиг Blackbox Exporter
└── README.md
```

## Дашборды Grafana

### 1. Marketplace Service Overview (`marketplace-overview`)
Общий дашборд для мониторинга всех сервисов Marketplace.

**Панели:**
- **Request Rate by Service** — скорость запросов по сервисам и статус-кодам
- **Request Latency (p50, p95, p99)** — перцентили задержек
- **Error Rate (5xx)** — процент ошибок 5xx
- **Service Uptime** — доступность сервисов (up == 1)
- **Node Memory Usage** — использование памяти узлов
- **Node CPU Usage** — использование CPU узлов
- **Service Health Check (Blackbox)** — статус health check
- **Process Memory Usage** — потребление памяти процессами
- **Goroutines Count** — количество горутин
- **Open File Descriptors** — открытые файловые дескрипторы
- **Network Receive** — входящий сетевой трафик
- **Active Alerts** — активные алерты

### 2. Infrastructure / Node Metrics (`infrastructure-node-metrics`)
Метрики инфраструктуры и хостов.

**Панели:**
- **CPU Usage by Mode** — CPU по типам (user, system, iowait)
- **Memory Usage** — использование памяти (used, cached, buffers)
- **Disk Usage** — использование дискового пространства
- **Disk I/O** — чтение/запись дисков
- **Network Traffic** — входящий/исходящий сетевой трафик
- **System Load & FD** — load average и файловые дескрипторы

### 3. HTTP Requests & Latency (`http-requests-latency`)
Детальные HTTP метрики.

**Панели:**
- **Request Rate by Status Code** — скорость запросов по статус-кодам
- **Error Rate (5xx)** — процент серверных ошибок
- **Client Error Rate (4xx)** — процент клиентских ошибок
- **Request Latency Distribution** — распределение задержек (p50/p90/p95/p99)
- **Latency by HTTP Method** — задержка по методам (GET, POST, PUT, DELETE)
- **Latency by Endpoint** — задержка по endpoint'ам
- **Total Requests (Last 5m)** — общее количество запросов за 5 минут
- **HTTP Health Check Status Codes** — статус коды health check

### 4. Go Runtime Metrics (`go-runtime-metrics`)
Метрики runtime Go приложений.

**Панели:**
- **Goroutines Count** — количество горутин
- **GC Count** — количество сборщиков мусора
- **Memory Stats** — статистика памяти Go (alloc, heap, sys, idle, inuse)
- **GC Duration** — длительность GC
- **Memory Allocation Rate** — скорость выделения памяти
- **Process Memory** — resident и virtual memory процессов
- **Open File Descriptors** — открытые файловые дескрипторы
- **CPU Time** — время CPU

### 5. Service Health Checks (`blackbox-health-checks`)
Результаты health check через Blackbox Exporter.

**Панели:**
- **Service Status** — статус каждого сервиса (зеленый/красный)
- **Probe Duration** — длительность health check
- **HTTP Status Code** — HTTP статус коды health check
- **SSL Certificate** — статус SSL сертификатов
- **HTTP Duration Phases** — фазы HTTP запроса

## Алерты

### Service Availability

| Alert | Condition | Severity | Description |
|-------|-----------|----------|-------------|
| **ServiceDown** | `up == 0` for 2m | `critical` | Сервис недоступен более 2 минут |
| **ServiceHighLatency** | p95 latency > 500ms for 5m | `warning` | Высокая задержка p95 > 500ms |
| **ServiceHighErrorRate** | 5xx rate > 5% for 5m | `critical` | Высокий процент ошибок > 5% |

### Resource Usage

| Alert | Condition | Severity | Description |
|-------|-----------|----------|-------------|
| **HighMemoryUsage** | Node memory > 80% for 5m | `warning` | Высокое использование памяти хоста |
| **HighCPUUsage** | Node CPU > 80% for 5m | `warning` | Высокое использование CPU хоста |

### Container Metrics

| Alert | Condition | Severity | Description |
|-------|-----------|----------|-------------|
| **ContainerHighMemoryUsage** | Container memory > 85% of limit | `warning` | Контейнер использует > 85% лимита памяти |
| **ContainerRestarts** | Container restarted in 15m | `warning` | Контейнер перезапустился |

### Kafka & Database

| Alert | Condition | Severity | Description |
|-------|-----------|----------|-------------|
| **KafkaConsumerLag** | Consumer lag > 10000 messages | `warning` | Большое отставание consumer'а Kafka |
| **DatabaseConnectionPoolExhausted** | Connection pool > 90% | `critical` | Пул соединений БД почти исчерпан |
| **SlowQueries** | Slow queries rate > 0.1/s | `warning` | Высокая скорость медленных запросов |

## Запуск

### 1. Запуск мониторинга

```bash
cd monitoring
docker-compose up -d
```

### 2. Проверка компонентов

```bash
# Prometheus
curl http://localhost:9090/-/healthy

# Grafana
curl http://localhost:3000/api/health

# Node Exporter
curl http://localhost:9100/metrics

# Blackbox Exporter
curl http://localhost:9115/-/healthy
```

### 3. Доступ к интерфейсам

| Интерфейс | URL | Логин | Пароль |
|-----------|-----|-------|--------|
| Grafana | http://localhost:3000 | admin | admin |
| Prometheus | http://localhost:9090 | - | - |
| Node Exporter | http://localhost:9100/metrics | - | - |
| Blackbox Exporter | http://localhost:9115 | - | - |

### 4. Проверка scrape targets

```bash
# Prometheus targets
curl http://localhost:9090/api/v1/targets | jq '.data.activeTargets[] | .labels.job, .health'

# Blackbox probe
curl "http://localhost:9115/probe?target=http://catalog-service:8080/health&module=http_2xx"
```

### 5. Остановка

```bash
cd monitoring
docker-compose down
```

### 6. Очистка данных

```bash
cd monitoring
docker-compose down -v
```

## Настройка Alertmanager

Для отправки алертов настройте `alertmanager.yml`:

```yaml
global:
  resolve_timeout: 5m

route:
  group_by: ['alertname', 'severity']
  group_wait: 10s
  group_interval: 10s
  repeat_interval: 1h
  receiver: 'email'

receivers:
  - name: 'email'
    email_configs:
      - to: 'ops@marketplace.com'
        from: 'alerts@marketplace.com'
        smarthost: 'smtp.marketplace.com:587'
        auth_username: 'alerts@marketplace.com'
        auth_password: 'your-password'
```

## Кастомизация

### Добавление нового сервиса

1. Добавьте scrape config в `prometheus/prometheus.yml`:
```yaml
  - job_name: "new-service"
    scrape_interval: 10s
    static_configs:
      - targets: ["new-service:8080"]
        labels:
          service: "new-service"
```

2. Добавьте target в blackbox exporter section.

3. Добавьте health endpoint `/health` и `/ready` в сервис.

4. Добавьте `/metrics` endpoint с Go prometheus client.

### Обновление дашбордов

Дашборды автоматически провижируются из `grafana/dashboards/`. Для добавления нового дашборда:

1. Создайте JSON файл в `grafana/dashboards/`.
2. Перезапустите Grafana: `docker-compose restart grafana`

## Troubleshooting

### Prometheus не видит targets

```bash
# Проверьте логи
docker logs prometheus

# Проверьте connectivity
docker exec prometheus curl -s http://catalog-service:8080/health
```

### Grafana не подключается к Prometheus

```bash
# Проверьте connectivity
docker exec grafana curl -s http://prometheus:9090/api/v1/status/config

# Перезапустите Grafana
docker-compose restart grafana
```

### Алерты не срабатывают

```bash
# Проверьте правила
curl http://localhost:9090/api/v1/rules

# Проверьте активные алерты
curl http://localhost:9090/api/v1/alerts
```
