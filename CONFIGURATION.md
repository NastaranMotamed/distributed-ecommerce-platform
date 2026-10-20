# Configuration

The root `.env.example` describes Docker Compose. Each service's `.env.example`
describes a Go process running on your host. All credential values in the examples
are placeholders, not working credentials. Examples intentionally fail service
validation until you replace the placeholders locally.

## Preserve existing configuration

If an `.env` already exists, merge missing settings into it manually. Do not copy
an example over an existing file. For a new installation, copy the corresponding
example to `.env` and replace its placeholders before starting services.

Use the same randomly generated JWT secret of at least 32 bytes in all services.
Generate and store it locally with a password manager; do not paste it into logs,
issues, or documentation. Use Stripe test-mode credentials for development.

## Docker Compose

Run Compose from the repository root. It reads the root `.env` for interpolation
and passes the selected variables into each service. Service `.env` files are
neither mounted nor included in image build contexts.

```sh
# Validate template structure without printing the resolved configuration.
docker compose --env-file .env.example config --quiet

# Validate your existing local settings without printing their values.
docker compose --env-file .env config --quiet
```

| Root variable | Purpose |
| --- | --- |
| `POSTGRES_USER`, `POSTGRES_PASSWORD` | Database initialization credentials |
| `RABBITMQ_USER`, `RABBITMQ_PASSWORD` | Broker initialization credentials |
| `AUTH_DB_URL`, `ORDER_DB_URL`, `PAYMENT_DB_URL`, `NOTIFICATION_DB_URL` | Mapped to the corresponding service's `DB_URL` |
| `JWT_SECRET` | Shared signing/verification secret; no fallback |
| `RABBITMQ_URL` | Broker connection URL for services |
| `APP_PORT_AUTH`, `APP_PORT_ORDER`, `APP_PORT_PAYMENT`, `APP_PORT_NOTIFICATION`, `APP_PORT_CATALOG` | HTTP listening and host ports; defaults 8081–8085 |
| `APP_NAME_PAYMENT`, `APP_NAME_NOTIFICATION` | Mapped to each service's `APP_NAME` |
| `APP_DEBUG` | Boolean; defaults to false for payment and notification |
| `STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET`, `STRIPE_CURRENCY` | Payment configuration; currency defaults to `usd` |
| Queue, exchange, and routing-key variables | Messaging configuration shown in the root example |

Docker URLs use `postgres:5432` and `rabbitmq:5672`. Order's internal auth address
is `auth-service:50051`. Published HTTP, PostgreSQL, and RabbitMQ ports bind to
`127.0.0.1` for development.

Keep usernames/passwords in connection URLs consistent with the corresponding
initialization variables. Percent-encode reserved characters in URL credentials.
Write complete URLs: service dotenv parsing does not expand `${OTHER_VARIABLE}`
references. Do not shell-source the examples.

Changing initialization variables does not rotate credentials in existing
PostgreSQL or RabbitMQ volumes. Use credentials matching your existing services;
do not delete volumes to apply this configuration change.

## Host-local Go processes

Use the `.env.example` inside the service you are running. These examples use
`localhost` for PostgreSQL, RabbitMQ, and auth gRPC. Run Go from the corresponding
service directory so its optional `.env` file can be found.

| Service | Command from its directory | Additional settings |
| --- | --- | --- |
| Auth | `go run ./cmd/api` | `GRPC_PORT=50051` |
| Order | `go run ./cmd/api` | `AUTH_GRPC_ADDRESS=localhost:50051` |
| Payment | `go run ./cmd/api` | Stripe secrets, currency, messaging settings |
| Notification | `go run ./cmd` | Notification queues and messaging settings |

Every service uses `APP_PORT`, `DB_URL`, and `JWT_SECRET`. Order, payment, and
notification also require `RABBITMQ_URL`. Payment and notification use `APP_NAME`
directly, rather than the suffixed root Compose names.

Local database and broker processes must already exist and use the credentials
in your service settings. If you use the root Compose infrastructure, its host
ports are 5432 and 5672. A Go process inside a container must use Docker service
names instead of `localhost`. Running host-local order against containerized auth
requires separately exposing auth's gRPC port; the root Compose file does not do
that. The examples describe either all services in Docker or all Go services on
the host, not a mixed topology.

## Loading and validation

Precedence is process environment, then the optional service `.env`, then
non-secret defaults. An explicitly empty environment variable overrides file
values and is rejected when required. Missing `.env` files are allowed; unreadable
or malformed files are errors. Each load uses an isolated configuration instance.
Errors identify settings or format requirements without including input values.

Ports must be between 1 and 65535. `DB_URL` must use `postgres` or `postgresql`
and include a host and database; `RABBITMQ_URL` must use `amqp` or `amqps`.
Auth's gRPC address must use `host:port`. JWT secrets must be at least 32 bytes.
Payment requires both Stripe secrets and a three-letter currency code. Values
containing `replace_me` are rejected for required settings.

For compatibility, payment and notification still accept `DB_HOST`, `DB_PORT`,
`DB_USER`, `DB_PASSWORD`, `DB_NAME`, and `DB_SSLMODE` if `DB_URL` is absent.
`DB_PASSWORD` has no default. When present, `DB_URL` takes precedence over these
fields. Legacy URL credentials are escaped when constructing the connection URL.

## Reproducible database setup

Use Docker Compose v2 and Make from the repository root. No host installation of
`migrate` is required: migration jobs use `migrate/migrate:v4.18.3`, with read-only
SQL mounts and environment-based connection URLs. The version is pinned rather
than installed from `@latest`.

```sh
# Merge the root example into .env without overwriting existing local settings.
# Replace placeholders locally before running startup commands.
make up
```

`make up` performs these steps in order:

1. Start PostgreSQL and wait for readiness.
2. Run `init-databases.sh` to ensure all five databases exist.
3. Apply all five services' versioned SQL migrations.
4. Build/start the application services and wait for HTTP health and RabbitMQ readiness.
5. Check PostgreSQL, RabbitMQ, and the five HTTP health endpoints.

`./setup.sh` performs the same workflow. If `.env` is absent it creates a
permission-restricted example copy and stops so placeholders can be replaced.
It never overwrites an existing `.env`.

**Migrations are explicit Makefile operations, not automatic Compose startup
jobs.** Direct `docker compose up` initializes database names on a new PostgreSQL
volume but does not apply table migrations. Use the following commands when
managing startup yourself:

```sh
make db-init          # Ensures all five database names exist; safe to repeat.
make db-migrate       # Initializes and migrates all five; safe to repeat.
make db-migrate-auth
make db-migrate-order
make db-migrate-payment
make db-migrate-notification
```

Initialization uses identifier quoting and a PostgreSQL advisory lock. Existing
databases are retained; missing databases can be created on an existing volume.
Migration versions are recorded in each database's `schema_migrations` table.
Repeating migration commands reports that migrations are current. Never edit an
already-applied migration: add a new numbered migration instead. A dirty version
is an error to investigate, not something setup automatically clears or forces.

| Database | Expected application tables |
| --- | --- |
| `auth_service` | `users` |
| `order_service` | `orders`, `order_items` |
| `payment_service` | `payments` |
| `notification_service` | `notifications` |

The root `AUTH_DB_URL`, `ORDER_DB_URL`, `PAYMENT_DB_URL`, and
`NOTIFICATION_DB_URL` configure the respective migration jobs. For containerized
jobs these URLs must use Docker-reachable hosts. No credentials are constructed
or echoed by Make. Migration errors return nonzero status; raw tool errors are
suppressed because they can contain the connection URL.

From `payment-service/`, `make migrateup` delegates to the root payment migration
target, fixing the previous invalid URL interpolation. `make migratedown`
explicitly rolls back one payment version and is destructive; normal setup never
runs it. These payment Make commands target the root stack, not the legacy
standalone payment database.

Select an isolated Compose project/configuration through the `COMPOSE` variable:

```sh
make COMPOSE='docker compose -p example -f /absolute/path/to/compose.json' db-migrate
make COMPOSE='docker compose -p example -f /absolute/path/to/compose.json' health
```

For a disposable smoke test, use a separate project without fixed container
names or published ports, an internal network, tmpfs database/broker storage,
and invalid dummy Stripe credentials. Run migrations and read-only health/table
checks, then remove only that project's containers and volumes. Do not publish
orders, invoke payment routes, or use real Stripe credentials in this test.

The standalone payment manifest now uses the repository build context and waits
for PostgreSQL and RabbitMQ readiness. The root stack remains the documented
five-database setup; standalone manifests do not automatically run migrations.

RabbitMQ readiness checks its application, the listener on port 5672, and TCP
connectivity. HTTP healthchecks let Compose `--wait` wait for application startup.
The HTTP endpoints remain liveness checks, not proofs of a working checkout.

## Scope

Phases 1 and 2 cover configuration, repository hygiene, proto dependency
resolution, and reproducible database setup. Payment validation, authorization,
event-delivery guarantees and checkout business
logic remain outside these changes.


## Phase 3 security and payment contract

Public registration always assigns the existing `user` customer role. A submitted
`role` cannot grant privileges. JWTs must use HS256, contain an expiry, and identify
a positive user ID. Existing accounts and previously issued tokens are not rewritten;
review previously created administrators separately.

Authenticated order reads permit the owner and explicitly permit administrators.
Payment creation and payment/notification reads are owner-only, including for
administrators. Client-supplied user IDs never replace the authenticated identity.

Payment creation remains `POST /payments/create`. Send the bearer token and
`{"order_id":123}`. Nonempty legacy `amount` and `currency` inputs are rejected.
Both charge fields come solely from the stored order snapshot. A nonempty
`payment_method_id` is rejected: confirm on the client using the returned client
secret. Creating an intent does not itself confirm a payment.

Payment forwards the bearer token to `GET /api/v1/orders/:id` using
`ORDER_SERVICE_URL`. Order Service independently verifies authentication and
ownership. The HTTP client has a three-second deadline, honors shorter parent
deadlines, refuses redirects, and limits response size. Payment checks ownership
again and allows only `pending_payment`. Other statuses require a separate business
workflow; there is no administrator bypass for paying another user's order.

Docker uses `ORDER_SERVICE_URL=http://order-service:8082`; local execution uses
`http://localhost:8082`. This must be an HTTP(S) origin without user info, query,
fragment or path. Use HTTPS when traffic crosses a trusted local development network.
The legacy standalone payment Compose stack does not include Order Service; configure
an origin reachable from that container before using payment creation.

Catalog supports `usd`, `cad`, `eur`, and `gbp`, all with two decimal places. Orders and payments support totals from 100 through 99,999,999 integer minor units. Payment formats integer amounts as exact decimal strings only for its existing SQL storage. `STRIPE_CURRENCY` is retained for configuration compatibility, not pricing authority.

Payment errors are controlled: malformed/mismatched input 400, invalid identity/token
401, ownership failure 403, absent order 404, non-payable/conflicting attempt 409,
Stripe failure 502, unavailable storage/Order Service 503, and Order Service timeout
504. Internal dependency details are not returned by this payment creation flow.

Migration `000002_payment_idempotency` adds unique order and Stripe intent indexes
and durable `payment_attempts`. Run `make db-migrate` before starting the updated
payment service (`make up` does so). Legacy duplicate payments cause migration failure
rather than being deleted automatically. Review and reconcile such data separately;
never force a dirty migration without investigating.

An attempt key is generated and persisted before Stripe is contacted. Concurrent
requests and retries use that same key and immutable amount/currency/owner. Saved
payments are reused and pending intent client secrets are retrieved for retries.
Unresolved attempts older than 23 hours fail closed and require reconciliation.
This leaves a margin before [Stripe may prune idempotency keys after 24 hours](https://docs.stripe.com/api/idempotent_requests).
Never delete reservations to retry an ambiguous payment. No reconciliation automation,
transactional outbox, or broader event-reliability implementation is included here.

The `order.created` consumer now observes the event without creating Stripe intents:
events carry no authenticated owner token. Payment creation is exclusively through
the authenticated HTTP flow. Final verification corrected Order Service to honor
`RABBITMQ_EXCHANGE` (default `ecommerce.events`), matching root Compose and the other
event services. Acknowledgment and event-reliability limitations remain.

All servers disable trusted proxies. `APP_DEBUG=false` selects Gin release mode.
`/health` checks PostgreSQL with a two-second deadline, plus RabbitMQ connection and
channel closure in services that require the broker. Failure returns 503 with no
internal details. These checks do not assert active consumer subscriptions, broker
resource availability, Auth gRPC availability, or Stripe availability. Full readiness
including consumer lifecycle tracking and reconnection remains separate infrastructure
work. Health probes never create payments.

**Catalog pricing:** Order looks up active products over authenticated gRPC and persists integer minor-unit snapshots. Payment uses the stored order total and currency. Legacy orders with currency `legacy` are not payable. Cross-service order state can still change after lookup; coordinating those transitions is not atomic.

### Catalog configuration

Root Compose requires `CATALOG_DB_URL` pointing to `catalog_service`, and accepts `APP_PORT_CATALOG` (default 8085). Native Catalog reads `DB_URL`, `JWT_SECRET`, `APP_PORT` and `GRPC_PORT` (default 50052), with process environment overriding its local `.env`. Order accepts `CATALOG_GRPC_ADDRESS` (native default `localhost:50052`, Compose `catalog-service:50052`). Use the same freshly generated JWT secret for all five services. Catalog has no RabbitMQ dependency. Its HTTP health check pings its own database. gRPC batch requests carry the caller's JWT and have bounded deadlines.

`STRIPE_CURRENCY` remains a legacy configuration validation setting; it never overrides a stored order's currency. Payment input `amount`/`currency` is rejected. Supported Catalog currencies are usd/cad/eur/gbp. Normal users can read products, but only an admin JWT can create or update them. Grant admin roles through an authenticated operator/database workflow; restart/login after rotating JWTs. There is no public admin bootstrap endpoint.

The isolated integration script ignores local .env, creates fresh database/broker credentials, uses dummy Stripe configuration and an internal-only network, and tears down only its own randomly named project. Do not use production credentials for tests.

### Isolated fake Stripe endpoint

`STRIPE_API_BASE_URL` defaults to empty (normal Stripe SDK). Tests can select `http://stripe-fake:12111` or an HTTP loopback endpoint, but only with the exact dummy `STRIPE_SECRET_KEY=test-only-no-provider-access`. The constructor rejects real keys with an alternate endpoint and rejects other hosts, credentials, query parameters and paths. The root Compose production/development path does not configure an override. The integration override supplies it on a private network, verifies the exact stored amount/currency at the fake endpoint, and checks retries create one intent. Never configure real keys for this mode.
