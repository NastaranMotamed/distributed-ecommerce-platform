APP=payment-service
SQLC=sqlc
MIGRATE=go run github.com/golang-migrate/migrate/v4/cmd/migrate@latest

.PHONY: run migrateup migratedown sqlc dockerup dockerdown

run:
	APP_ENV=local go run ./cmd/api

migrateup:
	$(MIGRATE) -path ./migrations -database "postgres://$(DB_USER:postgres):$(DB_PASSWORD:postgres)@$(DB_HOST:localhost):$(DB_PORT:5432)/$(DB_NAME:payment_service)?sslmode=$(DB_SSLMODE:disable)" up

migratedown:
	$(MIGRATE) -path ./migrations -database "postgres://$(DB_USER:postgres):$(DB_PASSWORD:postgres)@$(DB_HOST:localhost):$(DB_PORT:5432)/$(DB_NAME:payment_service)?sslmode=$(DB_SSLMODE:disable)" down 1

sqlc:
	$(SQLC) generate

dockerup:
	docker-compose up -d --build

dockerdown:
	docker-compose down
