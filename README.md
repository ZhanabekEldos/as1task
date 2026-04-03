# AP2 Assignment 1 — Clean Architecture based Microservices (Order & Payment)

This project implements a **two-service platform in Go** using **Clean Architecture**, **Gin**, **REST-only communication**, and **PostgreSQL**.

## Services

1. **Order Service**  
   Owns orders, order state transitions, and orchestration of payment authorization.

2. **Payment Service**  
   Owns payments, transaction validation, and payment authorization rules.

## Assignment Compliance

### Clean Architecture
Each service is organized as:

```text
service/
├── cmd/service-name/main.go
├── internal/
│   ├── app/
│   ├── domain/
│   ├── repository/
│   ├── transport/http/
│   └── usecase/
├── migrations/
└── README.md
```

### Microservice Rules
- **Database per service**: separate PostgreSQL databases (`order_db`, `payment_db`)
- **No shared code/models**: each service defines its own internal entities
- **REST only**: Order Service calls Payment Service over HTTP using a custom `http.Client`
- **Manual DI**: dependencies are wired in each service `main.go`

### Business Rules
- Money uses **int64**
- Order amount must be **> 0**
- `Paid` orders cannot be cancelled
- Payment is **Declined** if amount > `100000`
- Order Service uses `http.Client{Timeout: 2 * time.Second}`
- If Payment Service is unavailable, Order Service returns **503 Service Unavailable**
- In this implementation, when payment request fails due to unavailability/timeout, the order is marked as **Failed**.
  - Why this choice: the system attempted synchronous payment authorization as part of order creation, so the final observable result of that attempt is failure.

## Architecture Diagram

```mermaid
flowchart LR
    Client --> OS[Order Service]
    Client --> PS[Payment Service]

    OS --> ODB[(order_db)]
    PS --> PDB[(payment_db)]

    OS -- REST POST /payments --> PS

    subgraph Order_Service_Clean_Architecture
      OH[HTTP Handlers] --> OUC[Use Cases]
      OUC --> ORP[Repository Port]
      OUC --> OPP[Payment Client Port]
      ORP --> ORI[Postgres Repository]
    end

    subgraph Payment_Service_Clean_Architecture
      PH[HTTP Handlers] --> PUC[Use Cases]
      PUC --> PRP[Repository Port]
      PRP --> PRI[Postgres Repository]
    end
```

## Order Service API

### Create order
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id":"cust-1","item_name":"Laptop Bag","amount":15000}'
```

### Get order
```bash
curl http://localhost:8080/orders/<order_id>
```

### Cancel order
```bash
curl -X PATCH http://localhost:8080/orders/<order_id>/cancel
```

## Payment Service API

### Create payment
```bash
curl -X POST http://localhost:8081/payments \
  -H "Content-Type: application/json" \
  -d '{"order_id":"<order_id>","amount":15000}'
```

### Get payment by order id
```bash
curl http://localhost:8081/payments/<order_id>
```

## Idempotency Bonus
Implemented for `POST /orders` using the `Idempotency-Key` header:
- if the same key is sent again, the original order is returned instead of creating a duplicate.

## How to Run

### Option 1 — Docker Compose
```bash
docker compose up --build
```

Services:
- Order Service: `http://localhost:8080`
- Payment Service: `http://localhost:8081`

Databases:
- order-db: `localhost:5433`
- payment-db: `localhost:5434`

## Environment Variables

### Order Service
- `ORDER_DB_DSN`
- `PAYMENT_SERVICE_URL`
- `PORT`

### Payment Service
- `PAYMENT_DB_DSN`
- `PORT`

## Failure Handling
If Payment Service is down:
1. Order Service request does **not hang**
2. HTTP client timeout is **2 seconds**
3. Order Service responds with **503**
4. Order status becomes **Failed**

## Defense Talking Points
- Why separate DBs matter: avoids tight coupling and preserves bounded contexts
- Why use ports/interfaces: business logic depends on abstractions, not frameworks
- Why handlers are thin: they only map HTTP ↔ use case
- Why `int64` for money: safe financial calculations
- Why manual DI: explicit composition root, easy to replace implementations for tests

## Submission
Zip this folder as:

```text
AP2_Assignment1_name_surname_group.zip
```
