# crudia

Generic CRUD API in Go using [standard project layout](https://github.com/golang-standards/project-layout) and hexagonal architecture.

## Layout

- `cmd/api` — application entrypoint and dependency wiring
- `internal/item` — entity, service, and repository port
- `internal/adapter/http/v1` — versioned HTTP handlers (Gin)
- `internal/adapter/postgres` — PostgreSQL repository adapter
- `internal/config` — environment configuration
- `internal/database` — PostgreSQL connection pool
- `internal/migrations` — SQL migrations
- `docs/api/v1` — OpenAPI specification

## Requirements

- Go 1.25+
- PostgreSQL
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI for migrations

## Configuration

Environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `HTTP_PORT` | `8080` | HTTP listen port |
| `DATABASE_URL` | `postgres://crudia:crudia@localhost:5432/crudia?sslmode=disable` | PostgreSQL connection string |

See `configs/config.example.yaml` for a sample configuration.

## Run locally

```bash
# apply migrations
make migrate-up

# start API
make run
```

## Run with Docker

Requirements: Docker and Docker Compose.

```bash
# build and start postgres, migrations, and API
docker compose up -d

# health check
curl http://localhost:8080/health

# rebuild after code changes
docker compose build && docker compose up -d

# view API logs
docker compose logs -f api

# stop and remove containers
docker compose down
```

Migrations run automatically via the `migrate` service on each `docker compose up`.

## API

Base path: `/api/v1`

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/items` | Create item |
| `GET` | `/items` | List items |
| `GET` | `/items/{id}` | Get item by ID |
| `PUT` | `/items/{id}` | Update item |
| `DELETE` | `/items/{id}` | Delete item |

Health check: `GET /health`

OpenAPI spec: `docs/api/v1/openapi.yaml`

## Adding API v2

1. Add handlers under `internal/adapter/http/v2/`
2. Register routes in `internal/adapter/http/router.go`
3. Add `docs/api/v2/openapi.yaml`

Both versions can share the same `internal/item` service.

## Test

```bash
make mocks   # regenerate mocks after changing the repository port
make test
```

Mocks are generated with [mockery](https://github.com/vektra/mockery) into the same package as the port (e.g. `internal/item/mock_repository.go`).
Service tests use the external `item_test` package to access the generated `item.MockRepository`.
