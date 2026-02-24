# Product Catalog Service

Simplified product catalog with DDD, CQRS, Golden Mutation pattern, and transactional outbox. Go 1.21+, Spanner (emulator for local), gRPC.

## Running instructions

```bash
# Start Spanner emulator
docker-compose up -d

# Run migrations
make migrate

# Run tests
make test

# Start server
make run
```

## How to start Spanner emulator

```bash
docker-compose up -d
export SPANNER_EMULATOR_HOST=localhost:9010
```

## How to run migrations

With the emulator running:

```bash
export SPANNER_EMULATOR_HOST=localhost:9010   # if not already set
make migrate
```

If `gcloud` is installed, migrations run via the gcloud CLI. Otherwise a Go-based migrator is used (no gcloud required). The instance and database are created on the emulator if missing, then `migrations/*.sql` is applied. Override project/instance/database with `SPANNER_PROJECT`, `SPANNER_INSTANCE`, `SPANNER_DATABASE`, or emulator host with `SPANNER_EMULATOR_HOST`.

## How to run tests

```bash
go test ./...
```

E2E tests need the emulator and an existing DB; they skip when `SPANNER_EMULATOR_HOST` is unset.

## How to start the gRPC server

```bash
make run
```

Or: `go run ./cmd/server -db=projects/test/instances/default/databases/product -addr=:50051`

## Design decisions and trade-offs

- **Domain purity** – No context, Spanner, or proto in domain. Usecases/repo depend on interfaces; handlers map and call usecases.
- **Golden Mutation** – Repos return mutations; usecase builds plan (aggregate + outbox) and applies once. Handlers never apply.
- **Transactional outbox** – Events enriched in usecase and written to outbox in the same transaction. No processor in this repo.
- **Money** – `math/big.Rat`; stored as numerator/denominator; effective price in read model uses same formula as domain.
- **CQRS** – Writes through aggregate + plan; reads through read model and DTOs.
- **Single discount** – One active discount per product; applying a new one replaces (aggregate rule).
- **Proto** – Stubs checked in so the repo builds without `protoc`. Run `make generate` to regenerate.

## What is not implemented

- Authentication/authorization
- Background outbox processor (events are only stored)
- Pub/Sub publishing
- Metrics/monitoring beyond structure
- API gateway or REST (gRPC only)
