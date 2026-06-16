# Distributed E-Commerce Platform

A microservice-based e-commerce system built in Go with PostgreSQL, RabbitMQ, and Stripe payment integration. This repository demonstrates a distributed backend architecture with containerized services, database migrations, event-driven messaging, and independent service deployment.

## Tech Stack

- Go 1.25
- PostgreSQL
- RabbitMQ
- Stripe
- Docker / Docker Compose
- JWT authentication
- SQL migrations
- Service health checks

## Architecture Overview

The platform includes four backend services:

- **Auth Service** (`8081`): user registration, login, and JWT token handling
- **Order Service** (`8082`): order creation, retrieval, and workflow management
- **Payment Service** (`8083`): Stripe payment creation and event handling
- **Notification Service** (`8084`): notification delivery and event orchestration

Each service has a dedicated PostgreSQL database and communicates asynchronously through RabbitMQ.

## Features

- Modular microservices architecture
- Event-driven communication using RabbitMQ
- Dedicated databases per service for separation of concerns
- Stripe payment processing integration
- JWT authentication for protected endpoints
- Docker Compose orchestration for local development
- Health checks and service logs for observability

## Prerequisites

Install the following before running the platform:

- Docker
- Docker Compose
- Make
- Go 1.25+ (for local development)
- curl
- jq (optional)

## Quick Start

```bash
git clone <repository-url>
cd distributed-ecommerce-platform
cp .env.example .env
make build
make up
make health
```

## Environment Configuration

This repository uses a `.env` file for environment variables. Copy `.env.example` to `.env` and update the values before starting the services.

Important values:

- `JWT_SECRET`
- `STRIPE_SECRET_KEY`
- `STRIPE_WEBHOOK_SECRET`
- `RABBITMQ_URL`
- database URLs for each service

> Do not commit your `.env` file or Stripe keys to GitHub.

## Service Commands

```bash
make build         # Build all services
make up            # Start all services
make down          # Stop all services
make restart       # Restart all services
make logs          # Tail service logs
make ps            # List running containers
make clean         # Remove containers and volumes
make health        # Check service and infrastructure health
make db-migrate    # Run database migrations
make db-reset      # Reset all databases
```

## Health Endpoints

```bash
curl http://localhost:8081/health
curl http://localhost:8082/health
curl http://localhost:8083/health
curl http://localhost:8084/health
```

## API Examples

### Auth Service

Register a user:

```bash
curl -X POST http://localhost:8081/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "name": "User Name"
  }'
```

Login to receive a JWT:

```bash
curl -X POST http://localhost:8081/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### Order Service

Create an order:

```bash
curl -X POST http://localhost:8082/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "user_id": 1,
    "items": [
      {
        "product_id": 1,
        "quantity": 2,
        "price": "99.99"
      }
    ]
  }'
```

Retrieve an order:

```bash
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  http://localhost:8082/orders/1
```

### Payment Service

The payment service processes Stripe payments and publishes payment events to RabbitMQ.

### Notification Service

The notification service receives order and payment status messages and handles notification delivery.

## Project Structure

- `auth-service/` - authentication service implementation
- `order-service/` - order service and event handling
- `payment-service/` - Stripe payment processing service
- `notification-service/` - notification service and event listeners
- `shared/` - shared Go modules and event definitions
- `proto/` - protobuf definitions for service contracts
- `docker-compose.yml` - local orchestration for all services
- `Makefile` - convenience commands for build and deployment
- `setup.sh` - initial local setup script

## Notes

- The `init-databases.sh` script creates a dedicated database for each service.
- The Docker Compose file uses environment variables from `.env`.
- Stripe credentials must remain private.

## License

This project is licensed under the MIT License.

```bash
# Create payment
curl -X POST http://localhost:8083/payments/create \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "order_id": 1,
    "user_id": 1,
    "amount": "99.99",
    "currency": "usd",
    "payment_method_id": "pm_card_visa"
  }'

# Get payment
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  http://localhost:8083/payments/1

# Get payment by order ID
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  http://localhost:8083/payments/order/1

# Webhook (no auth required)
curl -X POST http://localhost:8083/payments/webhook \
  -H "Content-Type: application/json" \
  -H "Stripe-Signature: your_signature_header" \
  -d @webhook_payload.json
```

## Event-Driven Communication

### Message Flow

The services communicate asynchronously using RabbitMQ:

```
Order Service         RabbitMQ Exchange      Payment Service
     │                (ecommerce.events)         │
     ├─ order.created ──────────────────────────►
     │
     │                                      Payment Service
     │                                           │
     │                                      ┌─ Creates Payment ─┐
     │                                      │   (Stripe Intent) │
     │                                      └───────┬───────────┘
     │                                            │
     │                                      Stripe API
     │                                            │
     │◄─────────── payment.completed ─────────────┘
     │
Order Confirmation         │
                      Notification Service
                           │
                      Send Confirmation Email
```

### Event Types

- **order.created**: Triggered when a new order is placed
- **payment.completed**: Triggered when payment succeeds
- **payment.failed**: Triggered when payment fails

## Database Schema

### Auth Service Database

```sql
CREATE TABLE users (
  id SERIAL PRIMARY KEY,
  email VARCHAR(255) UNIQUE NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  name VARCHAR(255),
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);
```

### Order Service Database

```sql
CREATE TABLE orders (
  id SERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL,
  status VARCHAR(50),
  total_amount DECIMAL(10, 2),
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE order_items (
  id SERIAL PRIMARY KEY,
  order_id BIGINT NOT NULL,
  product_id BIGINT,
  quantity INT,
  price DECIMAL(10, 2),
  FOREIGN KEY (order_id) REFERENCES orders(id)
);
```

### Payment Service Database

```sql
CREATE TABLE payments (
  id SERIAL PRIMARY KEY,
  order_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  amount DECIMAL(10, 2) NOT NULL,
  currency VARCHAR(3),
  stripe_payment_intent_id VARCHAR(255),
  status VARCHAR(50),
  failure_reason VARCHAR(500),
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);
```

## Stripe Integration

### Setup Stripe Account

1. Sign up for a Stripe account at https://stripe.com
2. Get your API keys from the Dashboard
3. Update `.env` file with real Stripe keys:

```bash
STRIPE_SECRET_KEY=sk_test_YOUR_ACTUAL_KEY
STRIPE_WEBHOOK_SECRET=whsec_YOUR_ACTUAL_SECRET
```

### Webhook Configuration

1. Navigate to Stripe Dashboard → Developers → Webhooks
2. Add a new webhook endpoint: `http://your-domain/payments/webhook`
3. Select events:
   - `payment_intent.succeeded`
   - `payment_intent.payment_failed`
4. Copy the Webhook Secret and update your `.env`

## Development Workflow

### Running Services Locally

For development without Docker:

```bash
# Terminal 1: Start PostgreSQL and RabbitMQ
docker run -d -p 5432:5432 -e POSTGRES_PASSWORD=replace_me postgres:15-alpine
docker run -d -p 5672:5672 -p 15672:15672 rabbitmq:3.11-management-alpine

# Terminal 2: Auth Service
cd auth-service && go run ./cmd/api/main.go

# Terminal 3: Order Service
cd order-service && go run ./cmd/api/main.go

# Terminal 4: Payment Service
cd payment-service && go run ./cmd/api/main.go

# Terminal 5: Notification Service
cd notification-service && go run ./cmd/main.go
```

### Running Tests

```bash
# Run tests for a specific service
cd payment-service
go test ./...

# With coverage
go test -v -cover ./...
```

## Troubleshooting

### Services Won't Start

1. Check if ports are already in use:

```bash
lsof -i :8081
lsof -i :8082
lsof -i :8083
lsof -i :8084
```

2. View logs for specific service:

```bash
make logs-payment
```

### Database Connection Issues

```bash
# Check PostgreSQL is running
docker-compose ps postgres

# Check database exists
docker-compose exec postgres psql -U postgres -l

# Reset databases
make db-reset
```

### RabbitMQ Issues

```bash
# Check RabbitMQ is running
docker-compose ps rabbitmq

# Access RabbitMQ Management UI
# URL: http://localhost:15672
# Username: guest
# Password: guest
```

### Payment Service Not Receiving Webhook Events

1. Verify Stripe webhook secret is correct in `.env`
2. Test webhook locally:

```bash
curl -X POST http://localhost:8083/payments/webhook \
  -H "Content-Type: application/json" \
  -H "Stripe-Signature: invalid_signature" \
  -d '{"id": "evt_test"}'
```

## Performance Considerations

- **Database**: Connection pooling enabled by default
- **Message Queue**: Async processing prevents blocking operations
- **Caching**: Implement Redis caching layer for frequently accessed data
- **Load Balancing**: Deploy multiple instances behind a load balancer

## Security

- All services require JWT authentication (except health endpoints)
- Passwords are hashed using bcrypt
- Stripe API keys are stored in environment variables
- All communication happens over HTTPS in production
- RabbitMQ should be behind a firewall in production

## Monitoring

### View Service Metrics

```bash
# Check memory and CPU usage
docker stats

# View detailed container information
docker-compose ps -a

# Check container health
docker inspect ecommerce_payment_service
```

### Log Aggregation

For production, integrate with log aggregation services:

- ELK Stack (Elasticsearch, Logstash, Kibana)
- Splunk
- DataDog
- CloudWatch (AWS)

## Contributing

1. Create a feature branch
2. Make your changes
3. Write tests
4. Submit a pull request

## Deployment

### Docker Deployment

```bash
# Build images for production
docker-compose build --no-cache

# Push to registry
docker tag ecommerce_payment-service:latest myregistry/payment-service:v1.0
docker push myregistry/payment-service:v1.0
```

### Kubernetes Deployment

See `k8s/` directory for Kubernetes manifests (if available).

## License

This project is licensed under the MIT License.

## Support

For issues and questions, please open an issue in the repository.

---

**Last Updated**: May 2026
