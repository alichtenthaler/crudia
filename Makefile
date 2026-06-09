.PHONY: run test mocks migrate-up migrate-down build docker-build docker-up docker-down docker-logs

DATABASE_URL ?= postgres://crudia:crudia@localhost:5432/crudia?sslmode=disable
MIGRATIONS_PATH = file://internal/migrations

run:
	go run ./cmd/api

test:
	go test ./...

mocks:
	mockery
	@if [ -f mocks/github.com/alichtenthaler/crudia/internal/item/mock_repository.go ]; then \
		mv mocks/github.com/alichtenthaler/crudia/internal/item/mock_repository.go internal/item/; \
		rm -rf mocks; \
	fi

build:
	go build -o bin/api ./cmd/api

migrate-up:
	migrate -path internal/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path internal/migrations -database "$(DATABASE_URL)" down 1
