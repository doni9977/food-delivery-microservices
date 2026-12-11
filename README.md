# Food Delivery Platform — Go Microservices

A food-ordering backend built as a set of independent Go services that talk to each other over **gRPC**, exposed to clients through a single **REST API gateway**, with a **React + TypeScript** storefront on top.

Built as a university course project (Astana IT University).

## Architecture

```
            React (Vite) ──► API Gateway (Gin, :8080, metrics :2112)
                                   │ gRPC
        ┌───────────────┬──────────┼───────────────┬────────────────┐
   user-service   restaurant-service   payment-service    order-service
     (:50051)         (:50052)           (:50053)           (:50054)
        └───────────────┴──────────┬───────────────┴────────────────┘
                     PostgreSQL · Redis · NATS (event bus)
```

| Component | Responsibility |
|---|---|
| `api-gateway` | Single REST entry point (Gin). Translates REST calls to gRPC, exposes Prometheus metrics. |
| `user-service` | Registration, login, profile, password reset, e-mail verification, delivery addresses. |
| `restaurant-service` | Restaurant and menu data. |
| `payment-service` | Payment processing; publishes events to NATS. |
| `order-service` | Order lifecycle: create, add/remove items, totals, cancel, courier assignment. Clean-architecture layout (`domain` → `usecase` → `repository/postgres` → `delivery/grpc`). |
| `frontend` | React 19, TypeScript, Vite, Tailwind CSS, Zustand, React Router. |
| `migrations` | SQL schema and seed data, applied automatically by PostgreSQL on first start. |

Contracts between services are defined in Protocol Buffers (`*/proto/*.proto`, `order-service/pb/order.proto`).

## Selected REST endpoints

```
POST   /api/users/register          POST   /api/orders
POST   /api/users/login             GET    /api/orders/:id
GET    /api/users/:id               POST   /api/orders/:id/items
POST   /api/users/:id/addresses     POST   /api/orders/:id/cancel
GET    /api/restaurants             POST   /api/orders/:id/courier
```

## Run locally

Requirements: Docker, Docker Compose, Node.js 20+.

```bash
# backend: PostgreSQL, Redis, NATS, gateway and all services
docker compose up --build

# frontend
cd frontend
npm install
npm run dev
```

The gateway listens on `http://localhost:8080`; Prometheus metrics are on port `2112` and scraped according to `prometheus.yml`.

> The credentials in `docker-compose.yml` are local development defaults only.

## Tech stack

Go · gRPC / Protocol Buffers · Gin · PostgreSQL · Redis · NATS · Docker Compose · Prometheus · React · TypeScript · Tailwind CSS

## What I practised

- Splitting a system into services with clear gRPC contracts
- Layered (clean) architecture inside a service
- Event-driven communication between services with NATS
- Observability basics with Prometheus metrics
