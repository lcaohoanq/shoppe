.PHONY: run generate db-up migrate seed dev test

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
