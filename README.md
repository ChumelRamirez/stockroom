# Stockroom

[![CI](https://github.com/ChumelRamirez/stockroom/actions/workflows/ci.yml/badge.svg)](https://github.com/ChumelRamirez/stockroom/actions/workflows/ci.yml)

An inventory and order management platform built as three small services in three languages, sharing MongoDB, packaged with Docker and deployed to Kubernetes with Helm.

| Service | Stack | What it does |
|---|---|---|
| [`inventory-service`](inventory-service) | Go 1.25, standard library `net/http`, MongoDB Go driver v2 | Products and stock levels. Reserves stock atomically so two orders can never take the same unit. |
| [`orders-service`](orders-service) | Java 21, Spring Boot 4, Spring Data MongoDB | Places and cancels orders, calls the inventory service, and produces sales reports with MongoDB aggregation pipelines. |
| [`web`](web) | Angular 22 (standalone components, signals, `httpResource`) | Admin dashboard: KPIs, inventory management, order entry. |

## Architecture

```mermaid
flowchart LR
    B[Browser] --> W[web<br/>nginx + Angular]
    W -- /api/products --> I[inventory-service<br/>Go]
    W -- /api/orders --> O[orders-service<br/>Spring Boot]
    O -- reserve / release stock --> I
    I --> M[(MongoDB<br/>products)]
    O --> M2[(MongoDB<br/>orders)]
```

Placing an order works like this:

1. The dashboard sends `POST /api/orders` with a customer and a list of product IDs and quantities.
2. For each line, the orders service calls `POST /api/products/{id}/reserve` on the inventory service. That is a single MongoDB update with the filter `{_id, stock: {$gte: qty}}` and `$inc: {stock: -qty}`, so the check and the decrement happen atomically on the database server.
3. If any line fails (out of stock, unknown product, inventory down), the lines already reserved are released again. This is a compensating action, the core idea of the **saga pattern**: two services with separate data can't share a database transaction, so each step has an undo.
4. The order is saved as one document with its lines embedded, copying name and price at the time of purchase.

## Run it

### Option 1: Docker Compose (quickest)

```bash
docker compose up --build
./scripts/seed.sh          # optional sample data (run from Git Bash or WSL)
```

Open http://localhost:8080. Stop with `docker compose down` (add `-v` to also delete the database volume).

### Option 2: Kubernetes on kind

Needs [kind](https://kind.sigs.k8s.io/), `kubectl` and [Helm](https://helm.sh/).

```bash
kind create cluster --name dev        # skip if you already have one
./scripts/kind-deploy.sh dev          # builds images, loads them into kind, installs the chart
kubectl port-forward svc/stockroom-web 8080:80
./scripts/seed.sh                     # optional sample data
```

Open http://localhost:8080. Useful commands while it runs:

```bash
kubectl get pods,svc,pvc -l app.kubernetes.io/instance=stockroom
kubectl logs deploy/stockroom-orders -f
kubectl exec -it stockroom-mongodb-0 -- mongosh stockroom --eval 'db.orders.find().limit(3)'
helm uninstall stockroom              # the MongoDB PersistentVolumeClaim is kept; delete it with kubectl delete pvc -l app.kubernetes.io/name=mongodb
```

### Option 3: run services directly

With MongoDB on `localhost:27017`:

```bash
cd inventory-service && go run ./cmd/inventory          # :8081
cd orders-service && ./gradlew bootRun                  # :8082
cd web && npm install && npm start                      # :4200, proxies /api to the two services
```

## How the infrastructure pieces fit

### Docker

Every service has a **multi-stage Dockerfile**: a first stage with the full toolchain builds the app, and a second, much smaller stage only receives the result.

| Image | Build stage | Runtime stage | Notes |
|---|---|---|---|
| inventory | `golang:1.25-alpine` | `distroless/static` | Static binary, no shell or package manager, about 15 MB. |
| orders | `eclipse-temurin:21-jdk` | `eclipse-temurin:21-jre` | Spring Boot jar split into layers (dependencies vs. app classes) so rebuilds reuse the big dependency layer. |
| web | `node:22-alpine` | `nginx-unprivileged` | nginx serves the bundle and proxies `/api/*`; upstream URLs come from env vars via nginx templates. |

All of them run as a non-root user. In `compose.yaml`, services find each other by name (`mongodb://mongo:27017`) through Compose's built-in DNS, and MongoDB's data lives in a named volume.

### Kubernetes (Helm chart in [`deploy/helm/stockroom`](deploy/helm/stockroom))

| Object | Why |
|---|---|
| **Deployment** × 3 | Stateless app pods that can be scaled and replaced freely. |
| **StatefulSet** + headless **Service** for MongoDB | A database needs a stable network name (`stockroom-mongodb-0.stockroom-mongodb`) and its own disk that outlives the pod. |
| **PersistentVolumeClaim** (from `volumeClaimTemplates`) | Keeps data across pod restarts and upgrades. |
| **ConfigMap** | Connection strings in one place, injected as env vars. A checksum annotation restarts pods when it changes. |
| **Service** × 3 | Stable in-cluster DNS names and load balancing across replicas. |
| **Probes** | `readinessProbe` keeps traffic away until MongoDB is reachable; `livenessProbe` restarts hung containers; a `startupProbe` gives the JVM time to boot. |
| **Resources** | Requests tell the scheduler what each pod needs; limits stop one pod from starving the node. The JVM sizes its heap from the limit (`MaxRAMPercentage`). |
| **Ingress** (optional) | Path-based routing straight to each service: `--set ingress.enabled=true`. |

The Go service handles `SIGTERM` and drains in-flight requests, and Spring Boot does the same with `server.shutdown=graceful`, so rolling updates don't drop requests.

### MongoDB

- **Unique index** on `products.sku`, so the database itself rejects duplicate SKUs even under concurrent requests.
- **Atomic conditional updates** (`findOneAndUpdate` with `$gte` + `$inc`) for stock reservations, with no application-level locks.
- **Embedded documents** for order lines, because they are always read with their order.
- **Aggregation pipelines** for the dashboard: `$match` → `$unwind` → `$group` → `$sort` → `$limit` computes revenue and top products on the server (see [`OrderReports.java`](orders-service/src/main/java/io/github/chumelramirez/stockroom/orders/order/OrderReports.java)).

## API

| Method | Path | Service |
|---|---|---|
| `GET` `POST` | `/api/products` | inventory |
| `GET` `PUT` `DELETE` | `/api/products/{id}` | inventory |
| `POST` | `/api/products/{id}/reserve` · `/release` `{"quantity": n}` | inventory |
| `GET` `POST` | `/api/orders` (`?status=PLACED\|CANCELLED`) | orders |
| `GET` | `/api/orders/{id}` | orders |
| `POST` | `/api/orders/{id}/cancel` | orders |
| `GET` | `/api/orders/stats?top=5` | orders |

Errors come back as JSON: `{"error": "..."}` from Go and [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457) problem details from Spring.

## Tests

| Service | Command | What's covered |
|---|---|---|
| inventory | `go test -race ./...` | Table-driven HTTP tests, validation, and 50 concurrent reservations against 10 units of stock. With `MONGO_TEST_URI` set, the same against real MongoDB. |
| orders | `./gradlew test` | Unit tests for the compensation logic, MockMvc tests for validation and error mapping, and Testcontainers integration tests running the aggregation pipelines against a real MongoDB. |
| web | `npx ng test` | Vitest component tests with a mocked HTTP backend. |

GitHub Actions runs all of them on every push and pull request, lints the Helm chart, and on `main` publishes the images to GitHub Container Registry.

## Next steps

- Authentication (OAuth2/OIDC) in front of the API
- MongoDB replica set and authentication via Kubernetes Secrets
- An outbox table and a message broker instead of synchronous compensation
- OpenTelemetry traces across the three services

## License

[MIT](LICENSE)
