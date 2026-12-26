.PHONY: run generate db-up migrate seed dev test test-unit test-integration

db-up:
	docker compose -f ../docker-compose-dev.yml up -d --wait postgres

migrate seed:
	go run ./cmd/api $@

run dev:
	go run ./cmd/api

test:
	TEST_DATABASE_URL="$${TEST_DATABASE_URL:-$${DATABASE_URL:-postgres://shoppe:shoppe@localhost:5432/shoppe?sslmode=disable}}" go test -count=1 ./...
	go vet ./...

generate:
	sqlc generate

test-unit:
	go vet ./...
	TEST_DATABASE_URL= go test -count=1 ./...

test-integration:
	@test -n "$$TEST_DATABASE_URL" || { echo "Set TEST_DATABASE_URL to run PostgreSQL tests" >&2; exit 1; }
	go test -race -count=1 -v ./...
