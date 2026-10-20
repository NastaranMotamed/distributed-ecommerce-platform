APP=payment-service
SQLC=sqlc
COMPOSE ?= docker compose

.PHONY: run migrateup migratedown sqlc dockerup dockerdown

run:
	APP_ENV=local go run ./cmd/api

# Uses PAYMENT_DB_URL from the root Compose environment; no Make URL interpolation.
migrateup:
	@$(MAKE) -C .. db-migrate-payment

migratedown:
	@cd .. && $(COMPOSE) run --rm migrate-payment down

sqlc:
	$(SQLC) generate

dockerup:
	$(MAKE) -C .. up

dockerdown:
	$(MAKE) -C .. down
