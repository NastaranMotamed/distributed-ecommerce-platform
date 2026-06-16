# Distributed E-Commerce Platform

A production-style distributed e-commerce backend built with Go, PostgreSQL, RabbitMQ, Docker, and Stripe.

This project demonstrates modern backend engineering concepts including microservices architecture, event-driven communication, payment processing, JWT authentication, database-per-service design, and containerized deployment.

---

## Key Highlights

- 4 Independent Microservices
- Event-Driven Architecture with RabbitMQ
- Event-Driven Architecture with RabbitMQ
- Internal gRPC for synchronous internal calls (Order -> Auth ValidateUser)
- Real Stripe Payment Integration
- Stripe Webhook Processing
- JWT Authentication & Authorization
- PostgreSQL Database per Service
- SQLC for Type-Safe Queries
- Docker & Docker Compose Deployment
- Health Checks & Service Monitoring
- Production-Oriented Service Design

---

## Tech Stack

### Backend

- Go
- Gin Framework
- PostgreSQL
- SQLC
- RabbitMQ
- Stripe API
- JWT Authentication

### DevOps

- Docker
- Docker Compose
- Database Migrations
- Environment-Based Configuration

---

## Architecture

```text
                        ┌─────────────────┐
                        │     Client      │
                        └────────┬────────┘
                                 │
                                 ▼
                    ┌────────────────────────┐
                    │      Auth Service      │
                    │         :8081          │
                    └────────┬───────────────┘
                             │ JWT
                             ▼
                    ┌────────────────────────┐
                    │     Order Service      │
                    │         :8082          │
                    └────────┬───────────────┘
                             │
                             │ order.created
                             ▼
                  ┌────────────────────────────┐
                  │       RabbitMQ Broker      │
                  │    ecommerce.events        │
                  └───────┬─────────┬──────────┘
                          │         │
                          ▼         ▼
            ┌─────────────────┐ ┌──────────────────┐
            │ Payment Service │ │Notification Svc  │
            │      :8083      │ │      :8084       │
            └────────┬────────┘ └──────────────────┘
                     │
                     ▼
                 Stripe API
                     │
                     ▼
            payment.completed
                     │
                     ▼
                  RabbitMQ
```

---

## Services

### Auth Service

Responsible for:

- User Registration
- User Login
- Password Hashing using bcrypt
- JWT Token Generation
- Authentication Middleware

### Order Service

Responsible for:

- Order Creation
- Order Retrieval
- Order Management
- Publishing `order.created` events
- Event-Driven Workflow Management

### Payment Service

Responsible for:

- Stripe PaymentIntent Creation
- Stripe Webhook Processing
- Payment Status Tracking
- Publishing `payment.completed` events
- Publishing `payment.failed` events

### Notification Service

Responsible for:

- Event Consumption
- Payment Notifications
- Order Notifications
- Future Email/SMS Integrations

---

## Event-Driven Workflow

1. User creates an order.
2. Order Service stores the order in PostgreSQL.
3. Order Service publishes an `order.created` event.
4. Payment Service consumes the event and creates a Stripe PaymentIntent.
5. Stripe processes the payment.
6. Stripe sends a webhook event.
7. Payment Service updates payment status.
8. Payment Service publishes a `payment.completed` or `payment.failed` event.
9. Notification Service consumes the event and triggers notifications.

---

## Why This Project?

This project was built to demonstrate real-world backend engineering concepts commonly used in scalable systems:

- Microservices Architecture
- Event-Driven Systems
- Service Isolation
- Asynchronous Messaging
- Payment Processing with Stripe
- JWT Authentication
- PostgreSQL + SQLC
- Dockerized Deployment
- Production-Oriented Backend Design

---

## Author

**Nastaran Motamed**

Backend Engineer (Go)

GitHub:
https://github.com/NastaranMotamed

LinkedIn:
https://www.linkedin.com/in/nastaranmotamed/
