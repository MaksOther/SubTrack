# SubTrack

REST API for subscription management and billing. Written in Go on top of the standard `net/http` library (routing via `chi`), with PostgreSQL accessed through `database/sql`.

## Architecture

```
cmd/server           entry point, dependency wiring
internal/config      configuration from .env / environment variables
internal/model       domain types + explicit error values
internal/repository  PostgreSQL access
internal/service     business logic (retry, coupons, statistics)
internal/handler     HTTP layer
internal/database    database connection
migrations           SQL migrations
```

Dependency flow: `handler → service → repository`. Services depend on repository interfaces declared in the `service` package, so the business logic can be tested with in-memory fakes. Time (`Clock`) and payment simulation (`Charger`) are also hidden behind interfaces.

## Run with Docker (easiest)

```bash
make up          # docker compose up --build
```

Brings up PostgreSQL + API. The schema is applied automatically: `migrations/0001_init.up.sql` is mounted into `/docker-entrypoint-initdb.d/` and runs on the first initialization of the volume. The API starts only after the database passes its healthcheck. Stop and drop the volume:

```bash
make down        # docker compose down -v
```

## Run locally

```bash
cp .env.example .env
createdb subtrack
make migrate-up DATABASE_URL="postgres://localhost:5432/subtrack?sslmode=disable"
go mod tidy
make run
```

## Configuration

| Variable                | Description                                              | Default   |
|-------------------------|----------------------------------------------------------|-----------|
| `HTTP_ADDR`             | HTTP server address                                      | `:8080`   |
| `DATABASE_URL`          | PostgreSQL connection string                             | —         |
| `RETRY_INTERVAL`        | interval between payment retries                         | `24h`     |
| `PAYMENT_FORCE_SUCCESS` | `true`/`false` — forces the payment outcome; empty = random | empty  |

`PAYMENT_FORCE_SUCCESS` lets you simulate scenarios quickly: `false` — to walk through all 3 failed attempts and see the subscription get canceled, `true` — to verify a successful charge.

## Endpoints

| Method | Path                                    | Description                          |
|--------|-----------------------------------------|--------------------------------------|
| POST   | `/plans`                                | create a pricing plan                |
| GET    | `/plans`                                | list plans                           |
| POST   | `/subscribers`                          | create a subscriber                  |
| POST   | `/subscriptions`                        | create a subscription                |
| GET    | `/subscriptions/{id}`                   | fetch a subscription                 |
| POST   | `/payments/{subscription_id}/charge`    | charge a payment (+ optional coupon) |
| POST   | `/coupons`                              | create a coupon                      |
| POST   | `/coupons/apply`                        | calculate a discount                 |
| GET    | `/stats?from=&to=`                      | revenue, active subscriptions, fails |

Money is stored in cents (`*_cents`) as integers to avoid floating-point rounding errors.

## Payment & retry logic

- A charge is simulated by the `Charger` (random or forced outcome).
- Success → subscription `active`, payment `succeeded`.
- Failure (attempts 1–2) → subscription `past_due`, `next_retry_at = now + RETRY_INTERVAL` is scheduled.
- Failure on the 3rd attempt → subscription `canceled`.
- Each new `charge` for a subscription whose last payment failed increments the attempt number. Once the subscription is canceled, further charges are rejected as `subscription is canceled`.
- A successful charge starts a new billing cycle (the attempt counter resets).

## Examples

```bash
curl -X POST localhost:8080/plans \
  -d '{"name":"Pro","price_cents":1999,"period":"monthly"}'

curl -X POST localhost:8080/subscribers \
  -d '{"email":"user@example.com","full_name":"Jane Doe"}'

curl -X POST localhost:8080/subscriptions \
  -d '{"subscriber_id":"<id>","plan_id":"<id>"}'

curl -X POST localhost:8080/payments/<subscription_id>/charge \
  -d '{"coupon_code":"SAVE20"}'

curl "localhost:8080/stats?from=2026-08-01T00:00:00Z&to=2026-09-01T00:00:00Z"
```

## Tests

Service-layer unit tests (retry policy and coupons) require no database:

```bash
make test
```

Integration tests spin up a real HTTP server backed by PostgreSQL. They are skipped when `TEST_DATABASE_URL` is not set:

```bash
TEST_DATABASE_URL="postgres://localhost:5432/subtrack_test?sslmode=disable" \
  go test ./internal/handler -v
```
