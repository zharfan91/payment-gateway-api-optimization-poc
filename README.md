# Payment Gateway API Optimization POC

Proof of Concept backend for a FinTech electronic payment system using Go, Gin, PostgreSQL, Redis, Redis Stream, JWT, HMAC SHA512 Base64 signatures, Docker Compose, Postman, and GitHub Actions.

## Architecture

```mermaid
flowchart LR
    Client[Merchant or Issuer] --> API[Gin API Service]
    API --> JWT[JWT Middleware]
    API --> HMAC[HMAC SHA512 Signature Validation]
    API --> Redis[(Redis)]
    API --> PG[(PostgreSQL)]
    API --> Stream[Redis Stream]
    Stream --> Worker[Audit Worker]
    Worker --> PG
    Redis --> MC[Merchant Cache]
    Redis --> SC[Status Cache]
    Redis --> RL[Rate Limit and Lockout Keys]
```

The API service handles authentication, transaction notification, and check-status requests. PostgreSQL is the source of truth. Redis reduces repeated database work, stores rate-limit counters, protects auth from brute-force attempts, stores short-lived idempotency keys, and carries audit events through Redis Stream.

## Problem Analysis

- Auth brute force is reduced with Redis rate limiting, failed-attempt counters, temporary client lockout, and cached merchant lookups.
- Transaction notification latency is reduced by storing the transaction synchronously but pushing audit logging to Redis Stream for worker-side persistence.
- Check-status load is reduced with Redis response caching, request rate limits by IP and merchant/bill number, same-day filtering, and PostgreSQL indexes.
- Production readiness is improved with layered packages, context timeouts, structured logs, tests, Docker Compose, and CI.

## Tech Stack

- Go 1.26 and Gin for a small, fast HTTP API.
- PostgreSQL for transactional persistence and indexed lookups.
- Redis for cache, rate limiting, brute-force protection, idempotency, and Redis Stream.
- JWT for bearer access tokens.
- HMAC SHA512 with Base64 encoding for request integrity.
- Docker Compose for local API, worker, database, and cache orchestration.
- GitHub Actions for gofmt, vet, tests, and Docker image builds.
- Postman for API testing.

## Security

- Demo credentials: `client_id=merchant-client-id`, `client_secret=merchant-client-secret`.
- `client_secret` is stored only as a bcrypt hash in migrations and seed/export SQL.
- JWT tokens expire after 1 hour by default and include merchant/client identity.
- Protected endpoints require `Authorization: Bearer <token>`.
- `X-Signature` is validated with constant-time HMAC comparison.
- `customer_pan` is masked in application logs and audit payloads.
- API clients receive stable safe error messages, not internal errors.

## Redis Strategies

- Merchant cache: `merchant:client:<client_id>` caches credential lookup for 10 minutes.
- Negative merchant cache: unknown clients are cached briefly to reduce repeated database misses.
- Brute-force protection: 5 failed auth attempts lock a client for 15 minutes.
- Rate limits: auth defaults to 10 requests/minute per IP and per client; check-status defaults to 60 requests/minute per IP and 30 requests/minute per merchant/bill.
- Status cache: `status:<merchant_id>:<bill_number>` caches successful same-day check-status responses for 30 seconds.
- Idempotency: transaction notification keys use `request_id:rrn:bill_number` with a 24-hour TTL.
- Async audit logging: API publishes to Redis Stream `audit_logs`; worker consumer group `audit-log-workers` stores records in PostgreSQL.

## Run Locally

```bash
docker compose up --build
```

API base URL:

```text
http://localhost:8080
```

Health check:

```bash
curl http://localhost:8080/healthz
```

Migrations and seed data run automatically on API and worker startup. SQL files are under `migrations/`, with an export at `database/payment_gateway_export.sql` and seed file at `database/seed.sql`.

## Run Tests

```bash
go test ./...
```

Integration tests use Docker-backed PostgreSQL and Redis when Docker is available. If Docker is unavailable, those integration tests skip cleanly while unit tests still run.

## API

### POST /auth/token

Request:

```json
{
  "client_id": "merchant-client-id",
  "client_secret": "merchant-client-secret"
}
```

Response:

```json
{
  "access_token": "jwt-token",
  "token_type": "Bearer",
  "expires_in": 3600
}
```

### POST /transaction-notification

Headers:

```text
Authorization: Bearer {access_token}
X-Signature: base64(hmac_sha512("{request_id}:{rrn}:{merchant_id}", "speskilltest"))
```

Request body matches the case study payload. Duplicate `request_id`, `rrn`, or `bill_number` submissions return success without creating another transaction.

Response:

```json
{
  "code": "00",
  "message": "success"
}
```

### POST /check-status

Headers:

```text
Authorization: Bearer {access_token}
X-Signature: base64(hmac_sha512("{bill_number}", "speskilltest"))
```

Request:

```json
{
  "request_id": "XwVjF5zfuHhrDZuW",
  "bill_number": "12345678901234567890"
}
```

Only same-day transactions in the `Asia/Jakarta` business timezone are returned.

## Postman

Import:

```text
postman/payment-gateway-api-optimization-poc.postman_collection.json
```

Run `Auth Token` first. The collection saves `access_token`, then transaction and status requests generate HMAC signatures automatically.

## CI/CD

`.github/workflows/ci.yml` runs:

```bash
gofmt
go vet ./...
go test ./...
docker build --build-arg APP=api
docker build --build-arg APP=worker
```

## Future Improvements

- Move HMAC secrets and JWT secrets to a managed secret store with rotation.
- Add an outbox table for guaranteed audit-event publication after transaction commits.
- Add OpenTelemetry tracing and metrics dashboards for Redis hit ratio, DB latency, and stream lag.
- Add database partitioning or archival for high-volume transaction history.
- Add mTLS or private networking between trusted partners and the API gateway.
