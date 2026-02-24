.PHONY: run test test-e2e migrate generate

DB ?= projects/test/instances/default/databases/product
SPANNER_PROJECT ?= test
SPANNER_INSTANCE ?= default
SPANNER_DATABASE ?= product
SPANNER_EMULATOR_HOST ?= localhost:9010
MIGRATIONS_DIR ?= migrations

run:
	SPANNER_EMULATOR_HOST="$(SPANNER_EMULATOR_HOST)" go run ./cmd/server -db=$(DB) -addr=:50051

test:
	go test ./...
	@echo "E2E: set SPANNER_EMULATOR_HOST=localhost:9010 and create DB, then run: go test ./tests/e2e/..."

migrate:
	@if command -v gcloud >/dev/null 2>&1; then \
		export SPANNER_EMULATOR_HOST="$(SPANNER_EMULATOR_HOST)"; \
		gcloud spanner instances create $(SPANNER_INSTANCE) --project=$(SPANNER_PROJECT) --config=regional-us-central1 --description="Emulator" 2>/dev/null || true; \
		gcloud spanner databases create $(SPANNER_DATABASE) --instance=$(SPANNER_INSTANCE) --project=$(SPANNER_PROJECT) 2>/dev/null || true; \
		gcloud spanner databases ddl update $(SPANNER_DATABASE) --instance=$(SPANNER_INSTANCE) --project=$(SPANNER_PROJECT) --ddl-file=$(MIGRATIONS_DIR)/001_initial_schema.sql; \
	else \
		go mod tidy && SPANNER_EMULATOR_HOST="$(SPANNER_EMULATOR_HOST)" go run ./cmd/migrate -db=$(DB) -migrations=$(MIGRATIONS_DIR); \
	fi

generate:
	@command -v protoc >/dev/null 2>&1 || { echo "protoc required"; exit 1; }
	protoc --go_out=. --go_opt=module=product-catalog-service \
		--go-grpc_out=. --go-grpc_opt=module=product-catalog-service \
		proto/product/v1/product_service.proto
