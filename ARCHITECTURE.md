# Service Architecture & Communication Guide

## Service Overview

This document outlines how services in the distributed e-commerce platform communicate with each other.

## Catalog and authoritative pricing

Five services own five PostgreSQL databases: Auth, Order, Payment, Notification, and Catalog. Catalog HTTP runs on 8085; internal batch gRPC runs on 50052. The older overview diagrams below describe the messaging components; this flow defines the current pricing contract.

```mermaid
sequenceDiagram
    Client->>Order: JWT + product_id / quantity only
    Order->>Auth: ValidateUser (gRPC)
    Order->>Catalog: BatchGetProducts + caller JWT (gRPC)
    Catalog->>CatalogDB: One SELECT for consistent product snapshot
    Catalog-->>Order: ID, name, integer price_minor, currency, active
    Order->>OrderDB: Atomic order + immutable item snapshots
    Order-->>Client: Stored order total_minor / currency
    Client->>Payment: JWT + order_id
    Payment->>Order: Owned stored order lookup
    Payment->>PaymentDB: Reserve immutable amount/currency/idempotency key
    Payment->>Stripe: Stored authoritative minor total / currency
```

Catalog's repository interface supports fakes and PostgreSQL. HTTP validates bounded input and admin JWT roles before writes. Batch gRPC verifies JWT signature/expiry and positive unique IDs; missing products fail the batch. Order additionally rejects inactive/malformed products, mixed currencies, duplicates, excessive quantities and overflow. All service arithmetic uses int64 minor units; decimal Payment database strings are formatted exactly from integers for compatibility. No cross-database foreign key couples Catalog to Order: item snapshots survive Catalog changes.

Order migration 000002 retains legacy values but uses an explicit `legacy` currency to fail payment closed. PostgreSQL triggers prohibit snapshot updates/deletes and owner/total/currency mutation. Status transitions still work. Down migration refuses destructive conversion. Order events include additive `total_minor` and `currency` fields while retaining the old decimal string amount for existing notification consumers.

Admin role provisioning is an operator responsibility, never a public registration option. Catalog gRPC is private to the development network and requires caller JWTs; production requires TLS/mTLS, limited DB roles and secret management. There is no transactional outbox or atomic lock between Order status reads and Stripe; retries and reconciliation limitations remain.

## Network Architecture

All services communicate through a shared Docker network: `ecommerce_network`

```
┌─────────────────────────────────────────────────────┐
│              Docker Bridge Network                  │
│           (ecommerce_network)                       │
│                                                     │
│  ┌──────────────┐  ┌──────────────┐               │
│  │ Auth Service │  │ Order Service │               │
│  │   :8081      │  │   :8082      │               │
│  └──────────────┘  └──────────────┘               │
│                                                     │
│  ┌──────────────┐  ┌──────────────┐               │
│  │Payment Service│ │Notification   │               │
│  │   :8083      │  │ Service :8084 │               │
│  └──────────────┘  └──────────────┘               │
│         │                                          │
│         └─────────┬────────────┐                  │
│                   │            │                   │
│          ┌────────▼───┐  ┌─────▼──────┐          │
│          │ PostgreSQL  │  │ RabbitMQ   │          │
│          │  (Database) │  │  (Queue)   │          │
│          └────────────┘  └────────────┘          │
│                                                     │
└─────────────────────────────────────────────────────┘
```

## Service Communication Patterns

### 1. Synchronous Communication (HTTP/REST)

Direct service-to-service communication via HTTP.

**When to use:**

- Request/response interactions
- Real-time data retrieval
- User-triggered operations

**Examples:**

- Payment Service → Order Service (owned order lookup)
- Payment Service → Order Service (order confirmation)

### gRPC (Internal, Synchronous)

- For low-latency, internal RPC calls between services we add gRPC alongside REST. Currently:
  - `Order Service` calls `Auth Service` via gRPC `ValidateUser` RPC to synchronously validate users before creating orders.
  - `Order Service` calls `Catalog Service` via authenticated batch gRPC before persisting prices.
  - REST endpoints remain available for external clients; gRPC is only for internal communication.

### 2. Asynchronous Communication (Message Queue)

Event-driven communication via RabbitMQ.

**When to use:**

- Non-blocking operations
- Event notifications
- Data consistency across services
- Fire-and-forget operations

**Examples:**

- Order Created Event → Payment Service
- Payment Completed Event → Order Service
- Payment Events → Notification Service

## Message Flow Diagrams

### Order Creation Flow

```
User
  │
  ├─ POST /orders ──────────────────────────────┐
  │                                              │
  │              Order Service                   │
  │              ┌──────────────┐               │
  │              │ Create Order │               │
  │              └──────┬───────┘               │
  │                     │                        │
  │              ┌──────▼──────────┐            │
  │              │ Validate w/Auth │            │
  │              └──────┬──────────┘            │
  │                     │                        │
  │              ┌──────▼──────────────┐        │
  │              │ Save to DB         │        │
  │              └──────┬──────────────┘        │
  │                     │                        │
  │              ┌──────▼──────────────────┐   │
  │              │ Publish order.created  │   │
  │              └──────┬──────────────────┘   │
  │                     │                        │
  │              ┌──────▼──────────────────┐   │
  ◄──────────────│ Return Order Response  │◄──┤
                 └───────────────────────────┘
                         │
                         │ order.created event
                         │
        ┌────────────────┼────────────────┐
        │                │                │
        ▼                ▼                ▼
  Payment Service  Notification Service  Analytics
   (auto-charge)   (send email)         (track event)
```

### Payment Flow

```
Payment Service
  │
  ├─ POST /payments/create
  │
  ├─ Create Stripe Payment Intent
  │   │
  │   └─► Stripe API
  │       │
  │       └─ Returns: client_secret, status=pending
  │
  ├─ Save to Database
  │
  └─ Return: Payment Response with client_secret
      │
      │ Client uses client_secret to confirm payment
      │
      ▼
      Stripe
      │
      ├─ Webhook: payment_intent.succeeded
      │
      └─► Payment Service
          │
          ├─ Update payment status → completed
          │
          └─ Publish: payment.completed event
              │
              ├─► Order Service (complete order)
              │
              └─► Notification Service (send confirmation)
```

### Payment Webhook Flow

```
Stripe
  │
  ├─ Event: payment_intent.succeeded
  │
  └─ POST /payments/webhook (with signature)
      │
      Payment Service
      │
      ├─ Verify Webhook Signature
      │   └─ Check against STRIPE_WEBHOOK_SECRET
      │
      ├─ Parse Event Data
      │
      ├─ Update Payment Status in Database
      │   └─ Set status = completed
      │
      ├─ Publish: payment.completed
      │   └─ RabbitMQ: ecommerce.events / payment.completed
      │
      └─ Return: 200 OK
          │
          ├─► Order Service (receives payment.completed event)
          │   │
          │   └─ Update order status → payment_confirmed
          │
          └─► Notification Service (receives payment.completed event)
              │
              └─ Send confirmation email to user
```

## Service Dependencies

### Auth Service

- **Depends on:** PostgreSQL
- **Provides:** JWT token validation
- **Consumed by:** All other services (for authentication)

### Order Service

- **Depends on:** PostgreSQL, RabbitMQ, Auth Service
- **Provides:** Order management, order events
- **Consumes:** Authentication, payment events

### Payment Service

- **Depends on:** PostgreSQL, RabbitMQ, Stripe API
- **Provides:** Payment processing, payment events
- **Consumes:** Order created events

### Notification Service

- **Depends on:** RabbitMQ, Email Service (optional)
- **Provides:** Event-driven notifications
- **Consumes:** Order, payment, and user events

## Event Types & Routing Keys

### RabbitMQ Exchange: `ecommerce.events`

Type: Topic Exchange

| Event             | Routing Key         | Publisher       | Consumers                             |
| ----------------- | ------------------- | --------------- | ------------------------------------- |
| Order Created     | `order.created`     | Order Service   | Payment Service, Notification Service |
| Payment Completed | `payment.completed` | Payment Service | Order Service, Notification Service   |
| Payment Failed    | `payment.failed`    | Payment Service | Order Service, Notification Service   |
| User Registered   | `user.registered`   | Auth Service    | Notification Service                  |
| Order Shipped     | `order.shipped`     | Order Service   | Notification Service                  |

## Service Discovery

Services discover each other using Docker DNS:

- Hostname: `<service_name>` (e.g., `payment-service`)
- Port: Service-specific port (e.g., `8083` for Payment Service)

### Example URLs:

```
http://auth-service:8081
http://order-service:8082
http://payment-service:8083
http://notification-service:8084
http://postgres:5432
http://rabbitmq:5672
```

## Health Checks

All services expose a `/health` endpoint:

```bash
# Auth Service
curl http://auth-service:8081/health

# Order Service
curl http://order-service:8082/health

# Payment Service
curl http://payment-service:8083/health

# Notification Service
curl http://notification-service:8084/health
```

Expected response:

```json
{
  "success": true,
  "message": "service is healthy"
}
```

## Circuit Breaker Pattern (Recommended)

For production, implement circuit breakers for service-to-service communication:

```
Normal State
  ↓ (Success threshold)
Closed ──── (Failure threshold) ──→ Open
  ↑                                   │
  └────────────── (Timeout) ─── Half-Open
```

## Retry Strategy

- **Max Retries:** 3
- **Backoff:** Exponential (1s, 2s, 4s)
- **Timeout:** 30 seconds
- **Idempotent operations:** Yes (safe to retry)

## Load Balancing

For scaling services in production:

```
┌─────────────────┐
│  Load Balancer  │
│  (nginx/haproxy)│
└────────┬────────┘
         │
    ┌────┴───────┬────────┐
    │            │        │
    ▼            ▼        ▼
  Service      Service  Service
  Instance 1   Instance 2 Instance 3
```

## Monitoring & Logging

Each service logs to stdout in JSON format:

```json
{
  "time": "2026-05-24T12:34:56Z",
  "level": "info",
  "component": "payment_service",
  "message": "created pending payment record",
  "order_id": 123,
  "stripe_payment_intent": "pi_test_123"
}
```

## Security Considerations

### Service-to-Service Communication

- Use internal Docker network (no external exposure)
- Services can be placed behind a service mesh (Istio, Linkerd)
- Implement mutual TLS for inter-service communication

### API Authentication

- JWT tokens required for all endpoints (except /health and /webhook)
- Tokens signed with shared JWT_SECRET
- Token validation on every protected endpoint

### Message Queue Security

- RabbitMQ credentials: guest/guest (development only)
- Use strong credentials in production
- Implement message encryption for sensitive data

### Stripe Integration

- Use environment variables for API keys
- Never commit keys to version control
- Rotate keys regularly
- Use webhook signatures for verification

## Troubleshooting Common Issues

### Services Can't Connect

1. Check network: `docker network inspect ecommerce_network`
2. Check service names in docker-compose.yml
3. Verify port mappings

### Messages Not Being Processed

1. Check RabbitMQ connection: `docker logs ecommerce_rabbitmq`
2. Verify queue bindings: RabbitMQ Management UI (http://localhost:15672)
3. Check consumer status in service logs

### Database Connection Issues

1. Verify PostgreSQL is running: `docker logs ecommerce_postgres`
2. Check connection string in config
3. Verify database exists: `psql -U postgres -l`

### Webhook Not Working

1. Verify Stripe webhook secret in .env
2. Check payment service logs for signature errors
3. Test webhook with curl and check response
4. Verify Stripe dashboard has webhook configured

## Performance Optimization

### Database

- Add indexes on frequently queried columns
- Use connection pooling (enabled by default)
- Monitor query performance

### Message Queue

- Configure appropriate prefetch count
- Monitor queue depth
- Implement dead-letter queues for failed messages

### API Responses

- Implement caching for read-heavy endpoints
- Use pagination for list endpoints
- Compress responses with gzip

## Deployment Checklist

- [ ] All environment variables configured
- [ ] Stripe API keys (secret and webhook) configured
- [ ] Database backups configured
- [ ] RabbitMQ backups configured
- [ ] Logging aggregation configured
- [ ] Monitoring/alerting configured
- [ ] SSL/TLS certificates configured
- [ ] Firewalls configured
- [ ] Service replicas configured
- [ ] Load balancer configured

---

For more information, see the main README.md
