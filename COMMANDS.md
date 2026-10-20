# Exact Commands to Run the Service

## Quick Start (5 minutes)

### Option 1: Using Make (Recommended)

```bash
# Make the setup script executable
chmod +x setup.sh

# Run the setup script
./setup.sh

# Start services
make up

# Check health
make health
```

---

### Option 2: Using Docker Compose Directly

```bash
# Copy environment file
cp .env.example .env

# Build all services
docker-compose build

# Start all services
docker-compose up -d

# Check status
docker-compose ps
```

---

## Individual Service Commands

### 1. Build Individual Services

```bash
# Auth Service
docker-compose build auth-service

# Order Service
docker-compose build order-service

# Payment Service
docker-compose build payment-service

# Notification Service
docker-compose build notification-service
```

### 2. Start Individual Services

```bash
# Start one service
docker-compose up -d auth-service

# Start multiple services
docker-compose up -d auth-service order-service payment-service

# Start all services
docker-compose up -d

# Start and view logs
docker-compose up auth-service
```

---

## Service Management Commands

### Start Services

```bash
# Start all services in the background
make up

# Or with docker-compose
docker-compose up -d

# Start and show logs
docker-compose up
```

### Stop Services

```bash
# Stop all services
make down

# Or with docker-compose
docker-compose down

# Stop a specific service
docker-compose stop payment-service

# Stop all services and remove volumes
docker-compose down -v
```

### Restart Services

```bash
# Restart all services
make restart

# Or with docker-compose
docker-compose restart

# Restart a specific service
docker-compose restart payment-service
```

### View Logs

```bash
# View all service logs
make logs

# Or with docker-compose
docker-compose logs -f

# View specific service logs
make logs-payment
docker-compose logs -f payment-service

# View logs from multiple services
docker-compose logs -f order-service payment-service

# View logs with line numbers
docker-compose logs -f --no-log-prefix payment-service

# View last 100 lines
docker-compose logs --tail=100 payment-service
```

### Check Service Status

```bash
# List running containers
make ps
docker-compose ps

# Get detailed container information
docker-compose ps -a
docker container ls -a

# Check resource usage
docker stats

# Inspect a specific container
docker inspect ecommerce_payment_service
```

---

## Health Checks

### Check All Services

```bash
# Check health status of all services
make health

# Or manually
curl http://localhost:8081/health  # Auth Service
curl http://localhost:8082/health  # Order Service
curl http://localhost:8083/health  # Payment Service
curl http://localhost:8084/health  # Notification Service
```

### Check Infrastructure

```bash
# Check PostgreSQL
docker-compose exec postgres pg_isready -U postgres

# Check RabbitMQ
docker-compose exec rabbitmq rabbitmq-diagnostics ping

# Check RabbitMQ Management UI
# URL: http://localhost:15672
# Username: use your local RABBITMQ_USER
# Password: use your local RABBITMQ_PASSWORD
```

---

## Database Commands

### Run Migrations

```bash
# Run migrations for all services
make db-migrate

# Or manually
migrate -path payment-service/migrations \
  -database "postgresql://replace_me:replace_me@localhost:5432/payment_service?sslmode=disable" up
```

### Database Access

```bash
# Connect to PostgreSQL
docker-compose exec postgres psql -U postgres

# Connect to a specific database
docker-compose exec postgres psql -U postgres -d payment_service

# Run SQL command
docker-compose exec postgres psql -U postgres -c "SELECT * FROM payments;"

# Backup database
docker-compose exec postgres pg_dump -U postgres payment_service > backup.sql

# Restore database
docker-compose exec -T postgres psql -U postgres payment_service < backup.sql
```

### Reset Databases

```bash
# Reset all databases (WARNING: deletes data)
make db-reset

# Or manually
docker-compose down -v
docker-compose up -d postgres rabbitmq
```

---

## Service Configuration

### Update Environment Variables

```bash
# Edit .env file
nano .env

# Then restart services to apply changes
make restart

# Or stop and start
docker-compose down
docker-compose up -d
```

### Common Configuration Updates

```bash
# Update Stripe API keys
# Edit .env and change:
STRIPE_SECRET_KEY=sk_test_YOUR_KEY
STRIPE_WEBHOOK_SECRET=whsec_YOUR_SECRET

# Update JWT Secret
# Edit .env and change:
JWT_SECRET=your_new_secret_key

# Update port mappings
# Edit docker-compose.yml and change ports section
```

---

## Troubleshooting Commands

### View Error Logs

```bash
# View payment service errors
docker-compose logs -f payment-service | grep -i error

# View all errors across services
docker-compose logs | grep -i error

# Follow logs with timestamps
docker-compose logs -f --timestamps payment-service
```

### Network Diagnostics

```bash
# Check network connectivity
docker-compose exec payment-service ping postgres
docker-compose exec payment-service ping rabbitmq

# Test service endpoints
docker-compose exec payment-service curl http://auth-service:8081/health

# Check DNS resolution
docker-compose exec payment-service nslookup postgres
```

### Resource Cleanup

```bash
# Remove unused Docker images
docker image prune -f

# Remove unused volumes
docker volume prune -f

# Remove unused networks
docker network prune -f

# Complete cleanup (WARNING: removes all unused data)
docker system prune -af --volumes
```

---

## Development Workflow

### Local Development (without Docker)

```bash
# Terminal 1: Start PostgreSQL
docker run -d -p 5432:5432 \
  -e POSTGRES_PASSWORD=replace_me \
  postgres:15-alpine

# Terminal 2: Start RabbitMQ
docker run -d -p 5672:5672 -p 15672:15672 \
  rabbitmq:3.11-management-alpine

# Terminal 3: Run Auth Service
cd auth-service && go run ./cmd/api/main.go

# Terminal 4: Run Order Service
cd order-service && go run ./cmd/api/main.go

# Terminal 5: Run Payment Service
cd payment-service && go run ./cmd/api/main.go

# Terminal 6: Run Notification Service
cd notification-service && go run ./cmd/main.go
```

### Running Tests

```bash
# Test payment service
cd payment-service && go test ./...

# Test with coverage
go test -v -cover ./...

# Run specific test
go test -run TestCreatePaymentIntent -v
```

---

## Production Deployment

### Build Production Images

```bash
# Build without cache
docker-compose build --no-cache

# Or build specific service
docker build -f payment-service/Dockerfile -t myregistry/payment-service:v1.0 ./payment-service

# Push to registry
docker push myregistry/payment-service:v1.0
```

### Deploy to Production

```bash
# Using docker-compose (simple deployment)
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d

# Using Kubernetes (recommended for production)
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/secrets.yaml
kubectl apply -f k8s/postgres.yaml
kubectl apply -f k8s/rabbitmq.yaml
kubectl apply -f k8s/services.yaml
```

---

## Monitoring Commands

### Real-time Monitoring

```bash
# Watch container stats
docker stats --no-stream

# Follow CPU and memory usage
watch docker stats

# Monitor a specific container
docker stats ecommerce_payment_service
```

### Log Analysis

```bash
# Count errors in payment service
docker-compose logs payment-service | grep -c "error"

# Search for specific event
docker-compose logs | grep "order.created"

# Get logs from the last 10 minutes
docker-compose logs --since 10m payment-service

# Export logs to file
docker-compose logs > logs.txt
```

### Performance Analysis

```bash
# Check container disk usage
docker ps -s

# Check image sizes
docker images --no-trunc

# Analyze network I/O
docker stats --no-stream | grep -E "CONTAINER|payment-service"
```

---

## Complete Example: From Zero to Running

```bash
# 1. Clone repository
git clone <repo-url>
cd distributed-ecommerce-platform

# 2. Make setup script executable
chmod +x setup.sh

# 3. Run setup
./setup.sh

# 4. Verify all services are running
make ps

# 5. Check health
make health

# 6. View logs
make logs

# 7. Test an endpoint
curl http://localhost:8083/health | jq

# 8. Stop when done
make down
```

---

## Quick Reference

| Command                               | Description                       |
| ------------------------------------- | --------------------------------- |
| `make build`                          | Build all services                |
| `make up`                             | Start all services                |
| `make down`                           | Stop all services                 |
| `make logs`                           | View all logs                     |
| `make health`                         | Check service health              |
| `make clean`                          | Remove all containers and volumes |
| `docker-compose ps`                   | List running containers           |
| `docker-compose logs -f <service>`    | Stream logs                       |
| `docker-compose exec <service> <cmd>` | Execute command in service        |

---

## Need Help?

```bash
# View all available make commands
make help

# View docker-compose help
docker-compose --help

# View service-specific logs for debugging
make logs-payment

# Check if ports are in use
lsof -i :8083

# Test service connectivity
curl -v http://localhost:8083/health
```

For more information, see:

- [README.md](README.md) - Main documentation
- [ARCHITECTURE.md](ARCHITECTURE.md) - Service architecture
- [.env.example](.env.example) - Configuration template

## Catalog verification

`make verify` checks all seven Go modules. `make proto-verify` verifies generated Auth/Catalog bindings and all proto schemas. `python3 scripts/catalog-integration.py` builds all five images and runs isolated database/messaging/service verification with no real Stripe calls. `make db-migrate-catalog` migrates the Catalog database. `make health` includes Catalog on port 8085. See README for the product_id/quantity-only Order API and admin Catalog endpoints.
