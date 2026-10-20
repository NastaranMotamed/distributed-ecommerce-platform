# Distributed E-Commerce Platform

A Go learning and portfolio backend with five services, separate PostgreSQL databases, JWT authentication, gRPC user validation, RabbitMQ events, and a Stripe PaymentIntent adapter. It is not a production commerce system: payment/event recovery has limitations described below.

## Architecture and flow

```mermaid
flowchart LR
    Client --> Auth[Auth HTTP :8081]
    Client --> Order[Order HTTP :8082]
    Client --> Payment[Payment HTTP :8083]
    Client --> Notification[Notification HTTP :8084]
    Client --> Catalog[Catalog HTTP :8085]
    Order -->|JWT + batch gRPC :50052| Catalog
    Order -->|gRPC ValidateUser :50051| Auth
    Payment -->|HTTP order lookup with caller JWT| Order
    Order -->|order.created| MQ[RabbitMQ]
    MQ --> Notification
    MQ -->|observe only| Payment
    Payment -->|PaymentIntent| Stripe
    Stripe -->|signed webhook| Payment
    Payment -->|payment.completed / payment.failed| MQ
    MQ --> Order
```

1. Register and log in to obtain a JWT. Public registration always creates a normal user, even if `role: admin` is supplied.
2. Order Service validates the user through Auth gRPC, retrieves active products through Catalog gRPC, calculates integer minor-unit totals, stores immutable product snapshots, and publishes `order.created`.
3. An authenticated caller explicitly requests a payment. Payment Service retrieves the owned order over HTTP and uses its stored total. An order event does **not** create a payment.
4. Only `pending_payment` orders are payable. A durable reservation and Stripe idempotency key support retries; an existing payment is reused. Client amounts and currencies are rejected; both come from the stored order.
5. The Stripe adapter creates an unconfirmed card PaymentIntent. Client confirmation is a separate integration; this repository has no checkout frontend.
6. Signed webhooks update payment state and publish payment events. Order consumers update status; Notification Service stores notification records. Email/SMS delivery is not implemented.

## Stack and services

Go, Gin, PostgreSQL 15, SQLC-generated queries, golang-migrate, gRPC/protobuf, RabbitMQ, JWT, bcrypt, Stripe Go SDK, Docker Compose.

| Service | HTTP | Responsibility |
| --- | --- | --- |
| Auth | 8081 | Registration, login, identity; internal gRPC on 50051 |
| Order | 8082 | Owned orders, status transitions, order events |
| Payment | 8083 | Owned payments, order-total validation, Stripe webhooks |
| Notification | 8084 | Stored user notifications and event consumers |
| Catalog | 8085 | Admin product management; authenticated batch gRPC on 50052 |

Root Compose binds HTTP and infrastructure ports to `127.0.0.1`. PostgreSQL uses 5432; RabbitMQ uses 5672 and management UI 15672. Auth and Catalog gRPC are available inside the Compose network. Each service owns a database in the shared development PostgreSQL instance.

## Prerequisites and environment

- Docker Engine/Desktop with Compose v2 supporting `--wait`, plus Make and a POSIX shell.
- For native development: a Go toolchain satisfying each `go.mod` and its dependencies. Modules declare Go 1.25; automatic toolchain selection may select a newer version for dependencies.
- SQLC and protoc with Go plugins are needed only when regenerating queries/contracts, not for a normal build.

From the repository root, create `.env` only if it does not already exist:

```sh
(umask 077; test -e .env || cp .env.example .env)
```

Replace every `replace_me` value locally. Configure PostgreSQL and RabbitMQ usernames/passwords, five database URLs, the broker URL, one shared JWT secret of at least 32 bytes, and Stripe settings. URL-encode credentials inside URLs. Never commit `.env` or paste secrets into commands or logs. See [CONFIGURATION.md](CONFIGURATION.md) for the complete variable reference and service-specific examples.

For authorization-only development, use explicitly dummy Stripe values and do not submit a valid payable payment request. For an intentional Stripe integration session, use only a Stripe **test-mode** key and the corresponding webhook signing secret. This project's verification uses fakes/dummy values; it does not establish successful payment processing against Stripe. Never use live credentials for these checks.

## Database migrations and Compose startup

```sh
make db-migrate  # starts PostgreSQL, creates five databases, applies versioned migrations
make up          # repeats safe initialization/migrations, builds, starts, waits for health
make health
make ps
make logs
make down        # stops the project without deleting its volumes
```

`./setup.sh` creates a missing local `.env` template and stops for editing; an existing file is preserved. Direct `docker compose up` does not apply table migrations. Migrations are run by pinned Compose tool containers through `scripts/migrate.sh`; failures suppress connection details. Payment migration 000002 adds uniqueness and payment attempt reservations; legacy duplicate records cause it to fail and require manual reconciliation.

Avoid `make clean`, `make db-reset`, and `make docker-clean` when retaining local data: they remove volumes or prune Docker resources. Standalone service Compose files are legacy development helpers; the root Compose file is the supported five-service startup path.

## Native development

Keep sibling directories together because Go modules use local `replace` directives. First start infrastructure and apply migrations with the root Makefile. Create each service's `.env` from its own `.env.example` without overwriting existing files. Set database/broker hosts to `127.0.0.1`, use the same JWT secret, set Order's `AUTH_GRPC_ADDRESS=127.0.0.1:50051` and `CATALOG_GRPC_ADDRESS=127.0.0.1:50052`, and Payment's `ORDER_SERVICE_URL=http://127.0.0.1:8082`.

Run these in separate terminals from the indicated service directories:

```sh
# auth-service, order-service, payment-service, catalog-service:
go run ./cmd/api
# notification-service:
go run ./cmd
```

For native Order to reach Auth gRPC, run Auth natively as well; the default Compose configuration does not publish gRPC to the host. Stop Compose application services before binding the same HTTP ports locally.

## Tests and health

From the repository root:

```sh
for module in auth-service order-service payment-service notification-service catalog-service shared proto; do
  (cd "$module" &&
    test -z "$(gofmt -l .)" &&
    go vet ./... &&
    go test -mod=readonly ./... &&
    go test -race -mod=readonly ./... &&
    go build -mod=readonly ./...) || exit 1
done
```

Tests use fake repositories, Order/Auth clients, and Stripe calls or local test servers. They cover registration roles, invalid/expired JWTs, ownership, authoritative payment totals, payable status, retries, provider errors, timeouts, malformed input, and webhook signatures. They do not require real Stripe credentials or real external services. The `proto` module has generated contracts but no unit tests.

Each HTTP service provides `GET /health`; database and applicable broker dependencies affect readiness. `make health` additionally checks PostgreSQL and RabbitMQ. Health does not prove payment settlement or email delivery.

## API summary

Protected requests use `Authorization: Bearer <access_token>`.

| Service | Endpoints | Access |
| --- | --- | --- |
| Auth | `POST /register`, `POST /login` | Public |
| Auth | `GET /auth/me` | JWT |
| Order | `POST /api/v1/orders`, `GET /api/v1/orders`, `GET /api/v1/orders/:id` | JWT; owned orders (admin may read) |
| Order | `PATCH /api/v1/orders/:id/status` | Admin |
| Payment | `POST /payments/create`, `GET /payments/:id`, `GET /payments/order/:orderId` | JWT; owner only |
| Payment | `POST /payments/webhook` | Valid Stripe signature |
| Notification | `POST /notifications`, `GET /notifications/:id`, `GET /notifications/user/:userId` | JWT; owner only |
| Catalog | `POST /api/v1/products`, `PUT /api/v1/products/{id}` | Admin JWT |
| Catalog | `GET /api/v1/products/{id}` | JWT |
| All | `GET /health` | Public |

Order creation accepts only `{"items":[{"product_id":1,"quantity":3}]}`. Unknown fields, including client prices, names, totals, currency, and identity, are rejected. The owner comes from JWT. Products must be active, unique within an order, and share a supported currency (`usd`, `cad`, `eur`, `gbp`). Maximum 100 items, quantity 100,000 each, total 100–99,999,999 minor units. Integer arithmetic checks limits before multiplication/addition.

Admin product creation and full update accept `{"name":"Book","price_minor":1250,"currency":"cad","active":true}`. `active` is required. Prices use cents for the supported two-decimal currencies; floating point is never used. Public registration cannot create an admin. An operator must provision the admin role in Auth's database, then log in again; no public role-escalation endpoint exists.

Order responses retain the existing Go-style field casing, now with `TotalMinor`, `Currency` and item `ProductID`, `ProductName`, `PriceMinor`, `Currency`, `Quantity`, `LineTotalMinor`. Catalog responses use snake_case. Catalog price/name/activity changes never rewrite old orders. Payment creation accepts `{"order_id":1}` and obtains amount/currency solely from the stored order. Confirm PaymentIntents separately using the returned client secret; never log it.

Catalog migration 000001 creates `catalog_service.products`. Order migration 000002 converts existing decimal amounts exactly to bigint minor units and retains legacy names/quantities. Historical orders receive currency `legacy` and product ID 0 because they lack trustworthy currency/product provenance; they remain readable but Payment refuses them. No historical currency is guessed. Immutable snapshot/total triggers protect new and existing orders. This migration intentionally refuses rollback; use a reviewed forward migration or verified backup. Take a database backup before upgrading an existing installation.

Run `make verify` for seven modules, `make proto-verify` for protobuf drift, and `python3 scripts/catalog-integration.py` for all five image builds, isolated migrations/startup/health, Catalog lookup through Order, authorization and snapshot checks. The integration script uses a fresh project, generated disposable credentials, no published ports and an internal network. It never reads local `.env`, uses a local fake Stripe endpoint for successful payments, and only removes its own temporary project/volumes. Payment success/idempotency tests use fakes and the isolated fake HTTP provider. Compose v2 with `!override` support and Python 3 are required.


## Security decisions and limitations

- Public registration cannot choose elevated roles. JWT signature/expiry and positive user IDs are checked; ownership checks protect reads and payment creation.
- Payment checks the owned order before Stripe. Amount conversion uses integer minor units and supported-currency/range validation. Old unresolved reservations fail closed after 23 hours and need reconciliation.
- Catalog is the pricing authority. A batch reads one database snapshot; price changes after lookup affect subsequent orders only. This is not inventory reservation, a price quote expiration system, or a distributed payment/status lock.
- Database writes and RabbitMQ publication are not atomic. There is no transactional outbox, comprehensive event deduplication, or robust reconciliation for duplicate/out-of-order webhooks. Notification records may be duplicated on redelivery.
- gRPC and development database connections do not provide production transport security. Services share a JWT signing secret; there is no refresh/revocation system, rate limiting, production ingress, or centralized secret management.
- Some non-payment endpoints still return raw service errors. Production error redaction and operational hardening need further work.
- Auth user validation and Catalog batch lookup are wired as gRPC servers. Order, Payment, and User protobuf definitions are not evidence of deployed RPC endpoints.
- Dockerfiles currently target Linux amd64. Runtime image/dependency vulnerability scanning and production deployment qualification are separate work.
- Live Stripe settlement, frontend checkout, email/SMS, refunds, inventory, and fulfillment are not verified features of this repository.

## Repository structure

```text
auth-service/          Auth HTTP/gRPC, migrations, SQLC, tests
order-service/         Order HTTP, Auth client, events, migrations, tests
payment-service/       Payment HTTP, Order client, Stripe adapter, migrations, tests
notification-service/  Notification HTTP, event consumers, migrations, tests
catalog-service/       Product HTTP/gRPC, dedicated database, migrations, tests
shared/                Event contracts, messaging and health helpers
proto/                 Protobuf sources and generated Auth/Catalog Go bindings
scripts/migrate.sh     Safe migration container entrypoint
docker-compose.yml     Root development stack and migration tools
.env.example           Placeholder configuration only
CONFIGURATION.md       Configuration reference
```

Required generated Auth protobuf files are checked in at `proto/auth*.go`. Regenerate Auth from `proto/` using source-relative output:

```sh
protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative auth.proto
```

Nested `proto/github.com/` output is a legacy duplicate generation directory and is excluded from new commits/build contexts. Historical design/tutorial documents may describe earlier behavior; this README and current code describe the supported flow.

## Author

Nastaran Motamed — Go backend engineering portfolio.

Local JWT rotation invalidates previously issued tokens; restart all services and log in again. Rotate/revoke any exposed database, broker, Stripe and webhook credentials with their respective providers before deployment. Git deletion does not revoke credentials. Never reuse historical secrets.
