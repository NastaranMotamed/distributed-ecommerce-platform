COMPOSE ?= docker compose
SERVICES := auth order payment notification catalog

.PHONY: help build build-prod up down logs clean restart health ps

help:
	@echo "Distributed E-Commerce Platform - Available Commands"
	@echo ""
	@echo "Development Commands:"
	@echo "  make build          - Build all services (development mode)"
	@echo "  make up             - Initialize databases, migrate, and start services"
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
	@echo "  make db-migrate     - Initialize and migrate all five databases"
	@echo "  make db-reset       - Reset all databases"
	@echo ""
	@echo "Utilities:"
	@echo "  make clean          - Remove all containers and volumes"
	@echo "  make health         - Check health of all services"
	@echo "  make help           - Show this help message"

build:
	@echo "Building all services..."
	$(COMPOSE) build

build-prod:
	@echo "Building all services (production mode)..."
	$(COMPOSE) build --no-cache

up:
	@$(MAKE) db-migrate
	@$(COMPOSE) up -d --build --wait
	@$(MAKE) health

down:
	@echo "Stopping all services..."
	$(COMPOSE) down

restart:
	@echo "Restarting all services..."
	$(COMPOSE) restart

logs:
	@echo "Showing logs from all services (Ctrl+C to exit)..."
	$(COMPOSE) logs -f

logs-auth:
	$(COMPOSE) logs -f auth-service

logs-order:
	$(COMPOSE) logs -f order-service

logs-payment:
	$(COMPOSE) logs -f payment-service

logs-notify:
	$(COMPOSE) logs -f notification-service

ps:
	$(COMPOSE) ps

clean:
	@echo "Cleaning up all containers and volumes..."
	$(COMPOSE) down -v
	@echo "Cleanup complete"

health:
	@$(COMPOSE) exec -T postgres sh -c 'pg_isready -U "$$POSTGRES_USER"'
	@$(COMPOSE) exec -T rabbitmq su-exec rabbitmq rabbitmq-diagnostics -q check_running
	@$(COMPOSE) exec -T rabbitmq su-exec rabbitmq rabbitmq-diagnostics -q check_port_listener 5672
	@$(COMPOSE) exec -T rabbitmq su-exec rabbitmq rabbitmq-diagnostics -q check_port_connectivity
	@set -e; for service in $(SERVICES); do \
		$(COMPOSE) exec -T $$service-service sh -c 'wget -q -T 5 -O - "http://127.0.0.1:$$APP_PORT/health"'; \
		echo; \
	done

# Explicit, versioned migrations. Direct docker compose up does NOT migrate tables.
.PHONY: db-init db-migrate db-migrate-auth db-migrate-order db-migrate-payment db-migrate-notification db-migrate-catalog

db-init:
	@$(COMPOSE) up -d --wait postgres
	@$(COMPOSE) exec -T postgres bash /docker-entrypoint-initdb.d/init-databases.sh

db-migrate: db-init
	@set -e; for service in $(SERVICES); do \
		echo "Migrating $$service database..."; \
		$(COMPOSE) run --rm migrate-$$service up; \
	done

db-migrate-auth db-migrate-order db-migrate-payment db-migrate-notification db-migrate-catalog: db-init
	@$(COMPOSE) run --rm migrate-$(patsubst db-migrate-%,%,$@) up

db-reset:
	@echo "Resetting all databases..."
	$(COMPOSE) down -v
	$(COMPOSE) up -d postgres rabbitmq
	@sleep 5
	@echo "Databases reset. Run 'make up' to start all services"

# Docker cleanup
docker-clean:
	@echo "Cleaning Docker resources..."
	docker system prune -f

.PHONY: all
all: build up health

MODULES := auth-service order-service payment-service notification-service catalog-service shared proto
.PHONY: verify proto proto-verify
verify:
	@set -e; for module in $(MODULES); do (cd $$module && go vet -mod=readonly ./... && go test -mod=readonly ./... && go test -mod=readonly -race ./... && go build -mod=readonly ./...); done
proto:
	protoc -I proto --go_out=paths=source_relative:proto --go-grpc_out=paths=source_relative:proto proto/auth.proto proto/catalog.proto
proto-verify:
	@sh scripts/verify-proto.sh
