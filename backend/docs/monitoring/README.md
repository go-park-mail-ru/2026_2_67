# Мониторинг и метрики (Prometheus + Node Exporter + Grafana)

## Архитектура

Сбор метрик построен по **pull-модели**:
1. Все 4 Go-сервисов (`auth`, `catalog`, `order`, `onlineconf`) держат счётчики и гистограммы в оперативной памяти и отдают их по `GET /metrics`.
2. **`prometheus`** (`:9090`) каждые 5 секунд опрашивает `/metrics` у всех Go-сервисов и экспортёров nginx и узла и сохраняет историю временных рядов в Docker volume `prometheus_data` (TSDB).
3. **`node-exporter`** (`:9100` внутри сети `vibe_net`) собирает метрики хост-машины (CPU, RAM, диск).
4. **`grafana`** (`:3000`) запрашивает данные из Prometheus (PromQL) и отображает их на едином дашборде **Vibe Market — Services & Host Metrics**.

---

Nginx отдаёт статистику внутри сети на `app:8081/stub_status`. Экспортёр публикует `nginx_up`, `nginx_connections_active` и `nginx_http_requests_total` на `nginx-exporter:9113/metrics`. Разбивку по маршрутам, HTTP-кодам и времени ответа дают Go-сервисы.

## Реализация в Go (`backend/pkg/metrics`)

- **`backend/pkg/metrics/http.go`**:
  - `HTTPMiddleware(serviceName)` — оборачивает HTTP-роутер, перехватывает статус ответа и замеряет длительность.
  - `normalizePath(rawPath)` — заменяет числовые сегменты на `{id}` (`/api/v1/products/42` → `/api/v1/products/{id}`), чтобы не взрывать кардинальность лейблов.
  - `Handler()` — отдаёт `promhttp.Handler()` (запросы на `/metrics` не учитываются в бизнес-метриках).
- **`backend/pkg/metrics/grpc.go`**:
  - `UnaryServerInterceptor(serviceName)` — перехватывает входящие gRPC-вызовы в `auth`, `catalog`, `order`, фиксирует gRPC-код и время выполнения.

---

## Какие метрики собираются

### 1. HTTP-метрики (все 4 Go-сервисов)

| Метрика | Тип | Labels | Что считает |
|---|---|---|---|
| `http_requests_total` | Counter | `service`, `method`, `path`, `status` | Общее число запросов (хиты) и ошибок (`status=~"4..|5.."`) |
| `http_request_duration_seconds` | Histogram | `service`, `method`, `path` | Распределение времени ответа (p50 / p95 / p99) |

### 2. gRPC-метрики (`auth`, `catalog`, `order`)

| Метрика | Тип | Labels | Что считает |
|---|---|---|---|
| `grpc_requests_total` | Counter | `service`, `method`, `code` | Число и коды ответов межсервисных gRPC-вызовов |
| `grpc_request_duration_seconds` | Histogram | `service`, `method` | Время выполнения gRPC-вызовов |

### 3. Метрики ресурсов машины (`node-exporter`)

| Метрика | Что считает |
|---|---|
| `node_cpu_seconds_total` | Загрузка CPU (%) |
| `node_memory_MemTotal_bytes`, `node_memory_MemAvailable_bytes` | Использование оперативной памяти (%) |
| `node_filesystem_size_bytes`, `node_filesystem_avail_bytes` | Занятость корневого диска (%) |

### 4. Go Runtime (из коробки через `promhttp.Handler()`)
- `go_goroutines`, `go_memstats_alloc_bytes`, `process_cpu_seconds_total` и др.

---

## Конфигурация и запуск

- Конфиг Prometheus: `deployments/monitoring/prometheus.yml`
- Провижининг Grafana:
  - Datasource: `deployments/monitoring/grafana/provisioning/datasources/prometheus.yml`
  - Dashboard provider: `deployments/monitoring/grafana/provisioning/dashboards/dashboard.yml`
  - Единый дашборд: `deployments/monitoring/grafana/dashboards/vibe_market.json`

### Prometheus & Grafana
1. **Prometheus Targets:** `http://localhost:8050/targets` — все 6 целей (`nginx`, `auth`, `catalog`, `order`, `onlineconf`, `node-exporter`) должны быть в статусе `UP`.
2. **Grafana:** `http://localhost:8051` → Dashboards → **Vibe Market — Services & Host Metrics** (`/d/vibe-market-overview`).
