.PHONY: help build build-prod up down logs clean restart health ps

help:
	@echo "Distributed E-Commerce Platform - Available Commands"
	@echo ""
	@echo "Development Commands:"
	@echo "  make build          - Build all services (development mode)"
	@echo "  make up             - Start all services"
	@echo "  make down           - Stop all services"
	@echo "  make restart        - Restart all services"
	@echo "  make logs           - View all service logs"
	@echo "  make ps             - List running containers"
	@echo ""
	@echo "Service-specific Commands:"
	@echo "  make logs-auth      - View auth-service logs"
	@echo "  make logs-order     - View order-service logs"
	@echo "  make logs-payment   - View payment-service logs"
	@echo "  make logs-notify    - View notification-service logs"
	@echo ""
	@echo "Database Commands:"
	@echo "  make db-migrate     - Run database migrations"
	@echo "  make db-reset       - Reset all databases"
	@echo ""
	@echo "Utilities:"
	@echo "  make clean          - Remove all containers and volumes"
	@echo "  make health         - Check health of all services"
	@echo "  make help           - Show this help message"

build:
	@echo "Building all services..."
	docker-compose build

build-prod:
	@echo "Building all services (production mode)..."
	docker-compose build --no-cache

up:
	@echo "Starting all services..."
	docker-compose up -d
	@sleep 3
	@make health

down:
	@echo "Stopping all services..."
	docker-compose down

restart:
	@echo "Restarting all services..."
	docker-compose restart

logs:
	@echo "Showing logs from all services (Ctrl+C to exit)..."
	docker-compose logs -f

logs-auth:
	docker-compose logs -f auth-service

logs-order:
	docker-compose logs -f order-service

logs-payment:
	docker-compose logs -f payment-service

logs-notify:
	docker-compose logs -f notification-service

ps:
	docker-compose ps

clean:
	@echo "Cleaning up all containers and volumes..."
	docker-compose down -v
	@echo "Cleanup complete"

health:
	@echo "Checking service health..."
	@echo ""
	@echo "PostgreSQL:"
	@docker-compose exec -T postgres pg_isready -U postgres || echo "❌ Not healthy"
	@echo ""
	@echo "RabbitMQ:"
	@docker-compose exec -T rabbitmq rabbitmq-diagnostics ping || echo "❌ Not healthy"
	@echo ""
	@echo "Auth Service:"
	@curl -s http://localhost:8081/health | jq . || echo "❌ Not healthy"
	@echo ""
	@echo "Order Service:"
	@curl -s http://localhost:8082/health | jq . || echo "❌ Not healthy"
	@echo ""
	@echo "Payment Service:"
	@curl -s http://localhost:8083/health | jq . || echo "❌ Not healthy"
	@echo ""
	@echo "Notification Service:"
	@curl -s http://localhost:8084/health | jq . || echo "❌ Not healthy"

# Development Database Commands
db-migrate:
	@echo "Running database migrations..."
	@echo "Note: Ensure services are running with 'make up' first"
	@echo "Auth Service Migrations:"
	migrate -path auth-service/migrations -database "postgresql://postgres:replace_me@localhost:5432/auth_service?sslmode=disable" up
	@echo "Order Service Migrations:"
	migrate -path order-service/migrations -database "postgresql://postgres:replace_me@localhost:5432/order_service?sslmode=disable" up
	@echo "Payment Service Migrations:"
	migrate -path payment-service/migrations -database "postgresql://postgres:replace_me@localhost:5432/payment_service?sslmode=disable" up

db-reset:
	@echo "Resetting all databases..."
	docker-compose down -v
	docker-compose up -d postgres rabbitmq
	@sleep 5
	@echo "Databases reset. Run 'make up' to start all services"

# Docker cleanup
docker-clean:
	@echo "Cleaning Docker resources..."
	docker system prune -f

.PHONY: all
all: build up health
