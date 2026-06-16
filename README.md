# Distributed E-Commerce Platform

A production-style distributed e-commerce backend built with Go, PostgreSQL, RabbitMQ, Docker, and Stripe. This project demonstrates microservices architecture, event-driven communication, JWT authentication, database-per-service design, and containerized deployment.

---

## Key Highlights

* 4 Independent Microservices
* Event-Driven Architecture using RabbitMQ
* JWT Authentication & Authorization
* PostgreSQL Database per Service
* SQLC for Type-Safe Database Access
* Stripe Payment Integration
* Docker & Docker Compose Deployment
* Health Checks & Service Monitoring
* Scalable Service-Oriented Design

---

## Tech Stack

### Backend

* Go
* Gin Framework
* PostgreSQL
* SQLC
* JWT Authentication
* RabbitMQ
* Stripe API

### DevOps

* Docker
* Docker Compose
* Database Migrations
* Environment-Based Configuration

---

## System Architecture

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
              RabbitMQ Event
```

---

## Services

### Auth Service (Port 8081)

Responsible for:

* User Registration
* User Login
* Password Hashing (bcrypt)
* JWT Token Generation
* User Authentication

### Order Service (Port 8082)

Responsible for:

* Order Creation
* Order Retrieval
* Order Management
* Publishing Order Events
* Event-Driven Workflows

### Payment Service (Port 8083)

Responsible for:

* Stripe Payment Processing
* Payment Intent Creation
* Payment Event Publishing
* Payment Status Management
* Webhook Handling

### Notification Service (Port 8084)

Responsible for:

* Event Consumption
* Order Notifications
* Payment Notifications
* Future Email/SMS Integration

---

## Event-Driven Communication

The platform uses RabbitMQ for asynchronous communication between services.

### Events

| Event             | Description                    |
| ----------------- | ------------------------------ |
| order.created     | New order was created          |
| payment.completed | Payment completed successfully |
| payment.failed    | Payment failed                 |

### Workflow

1. User creates an order
2. Order Service stores order in PostgreSQL
3. Order Service publishes `order.created`
4. Payment Service processes payment
5. Stripe confirms payment
6. Payment Service publishes `payment.completed`
7. Notification Service consumes the event
8. User receives confirmation

---

## Database Design

Each service owns its own database.

### Auth Database

```text
users
```

### Order Database

```text
orders
order_items
```

### Payment Database

```text
payments
```

### Notification Database

```text
notifications
```

Benefits:

* Service Isolation
* Independent Scaling
* Reduced Coupling
* Fault Isolation

---

## Project Structure

```text
distributed-ecommerce-platform/

├── auth-service/
├── order-service/
├── payment-service/
├── notification-service/
├── shared/
├── docker-compose.yml
├── Makefile
├── .env.example
├── setup.sh
├── ARCHITECTURE.md
└── README.md
```

---

## Features

### Authentication

* User Registration
* User Login
* JWT Authentication
* Password Hashing
* Protected Endpoints

### Orders

* Create Order
* Retrieve Order
* Order Status Tracking
* Event Publishing

### Payments

* Stripe Integration
* Payment Intents
* Payment Status Tracking
* Webhook Processing

### Notifications

* Event Consumption
* Order Notifications
* Payment Notifications

---

## Prerequisites

Install:

* Docker
* Docker Compose
* Go
* PostgreSQL (optional)
* RabbitMQ (optional)
* Make

---

## Quick Start

### Clone Repository

```bash
git clone https://github.com/NastaranMotamed/distributed-ecommerce-platform.git
cd distributed-ecommerce-platform
```

### Environment Variables

```bash
cp .env.example .env
```

Update values inside `.env`.

---

### Build Services

```bash
make build
```

---

### Start Platform

```bash
make up
```

---

### Check Health

```bash
curl http://localhost:8081/health
curl http://localhost:8082/health
curl http://localhost:8083/health
curl http://localhost:8084/health
```

Expected responses:

```json
{"service":"auth-service","status":"ok"}
{"status":"ok"}
{"success":true,"message":"service is healthy"}
{"success":true,"message":"service is healthy"}
```

---

## API Examples

### Register

```bash
curl -X POST http://localhost:8081/register \
-H "Content-Type: application/json" \
-d '{
  "email":"user@example.com",
  "password":"password123",
  "role":"customer"
}'
```

### Login

```bash
curl -X POST http://localhost:8081/login \
-H "Content-Type: application/json" \
-d '{
  "email":"user@example.com",
  "password":"password123"
}'
```

### Create Order

```bash
curl -X POST http://localhost:8082/orders \
-H "Authorization: Bearer JWT_TOKEN" \
-H "Content-Type: application/json" \
-d '{}'
```

---

## Docker Commands

```bash
make build
make up
make down
make restart
make logs
make health
make clean
```

---

## Security

* JWT Authentication
* bcrypt Password Hashing
* Environment-Based Secrets
* Dedicated Databases per Service
* Designed for HTTPS Deployment

---

## Future Improvements

* gRPC Communication
* Kubernetes Deployment
* Redis Caching
* CI/CD Pipeline
* Prometheus Monitoring
* Grafana Dashboards
* Distributed Tracing
* Email Notifications
* SMS Notifications

---

## Why This Project?

This project was built to demonstrate production-style backend engineering concepts including:

* Microservices Architecture
* Event-Driven Systems
* Service Isolation
* Asynchronous Messaging
* Payment Processing
* Authentication & Authorization
* Containerized Deployment
* Scalable Backend Design

---

## Author

**Nastaran Motamed**

Backend Engineer (Go)

GitHub:
https://github.com/NastaranMotamed

LinkedIn:
https://www.linkedin.com/in/nastaranmotamed/

---

## License

MIT License

