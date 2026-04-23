# go-gin-template

A **Go** + **Gin** REST API template with the same layout ideas as a typical `fastapi-template` stack: `config.ini`, central route registration, per-request database middleware, Redis, a health check, and Swagger UI behind HTTP Basic auth.

## Project layout

| Path | Role (FastAPI-style analogue) |
|------|------------------------------|
| `cmd/server/main.go` | Application entry point |
| `internal/app/app.go` | Builds `gin.Engine` (like `configuration/app.py`) |
| `internal/config/` | `config.ini` and environment variables (like `config.py`) |
| `internal/routers/registry.go` | One place to mount groups (like `routers/__init__.py` / `Router.routers`) |
| `internal/routers/root/` | `router.go` (routes), `actions.go` (use cases), `dal.go` / `schemas.go` |
| `internal/routers/docui/` | `/api/docs` (Basic) and public `/api/openapi.json` (like `routers/docs/`) |
| `internal/middleware/` | `db_session` (transaction per request), `request_id` |
| `internal/database/` | `pgx` pool and per-request `pgx.Tx` in context |
| `internal/redisclient/` | Redis helper (analogue of `redis_client/redis.py`) |
| `migrations/*.sql` | Versioned SQL (like Alembic `versions/`); [golang-migrate](https://github.com/golang-migrate/migrate) |
| `cmd/migrate` | `alembic upgrade` / `downgrade` (applies `migrations/`, same DSN as the app) |
| `docs/` | OpenAPI output from [swag](https://github.com/swaggo/swag) |
| `docker/` | `Dockerfile`, `docker-compose.yml`, `entrypoint.sh` (migrations + server, like Alembic + app), `sync_compose_from_config.sh` |
| `config.ini` | Settings; override path with `CONFIG_INI`, and use `POSTGRES_IP` / `REDIS_HOST`, etc. |

## Quick start

1. Copy or edit `config.ini` and set `[POSTGRES]`, `[REDIS]`, and `[DOCS]`.
2. `make run` (or `go run ./cmd/server`); default port is `8000`.
3. After you change API annotations, run `make swagger` (required for `/api/openapi.json` and the Swagger UI).

- **Health:** `GET /api/root/health` — checks the database (via the request transaction) and Redis.
- **Docs:** `GET /api/docs` (credentials from `[DOCS]`), **OpenAPI JSON:** `GET /api/openapi.json`.

## Docker

**Single source of truth:** `config.ini` in the repo root. Run **`./docker/sync_compose_from_config.sh`** (or `make sync`) to generate **`docker/.env`**: it reads `[POSTGRES]`, `[REDIS]`, and `[HTTP] PORT` and writes the variables Compose needs (host ports and credentials, same pattern as the AsteriaVPN Backend `sync_compose_from_config` script).

From the **project root**:

```bash
make compose-up
```

This runs `sync` then `docker compose up --build`. The **app** image entrypoint runs **`dbmigrate -up` then the API** (like `alembic upgrade head` before Uvicorn). Re-running the container is safe: `migrate up` is idempotent.

- **PgBouncer** (`pgbouncer` service): the API connects to **`pgbouncer:5432`**; the pool opens connections to `postgres:5432`. **AUTH_TYPE=scram-sha-256** matches current Postgres (default SCRAM; MD5-only userlists cause `wrong password type`). Migrations in **`entrypoint.sh`** use **`POSTGRES_DIRECT_HOST=postgres`**. Local `go run` / `make migrate-up` use `[POSTGRES]` in `config.ini` unless env overrides.

**Local dev:** `config.ini` and `migrations/` are bind-mounted over the image copies so you can change config and SQL without rebuilding for every edit.
- **CI / production:** the workflow writes `config.ini` from a secret, runs `sync`, builds the image (baking `migrations/`, `config.ini`, and a copy of `docker/.env` at **`/deploy/compose.env`**). On the server, deploy replays that file into `.env` next to `docker-compose.yml` (see `docker/entrypoint.sh` and `.github/workflows/ci-cd.yml`).

`env.example` lists the same variable names for reference; prefer **`make sync`** over hand-editing `docker/.env`.

If `REDIS_PASSWORD` is missing or empty in `.env` after a bad manual edit, Compose still falls back to `changeme` for Redis; keep `[REDIS] PASSWORD` in `config.ini` and re-run **`make sync`**.

## Database migrations (Alembic-style)

- **Files:** `migrations/NNNNNN_name.up.sql` and matching `.down.sql` (add a new pair for each change; baseline is `000001_init`).

| Command | Like Alembic |
|---------|----------------|
| `make migrate-up` | `alembic upgrade head` |
| `make migrate-down` | one step of `alembic downgrade` |
| `make migrate-down-all` | `alembic downgrade base` (destructive) |
| `make migrate-new name=add_user_table` | `alembic revision -m "…"` (creates empty `.sql` stubs) |

Uses the same `config.ini` `[POSTGRES]` (and `POSTGRES_IP` in Docker) as the server. In Docker, migrations also run from the **entrypoint** before the process listens. Optional: `MIGRATIONS_PATH`; `DATABASE_DEBUG=1` logs the `file://` path.

## Make targets

| Target | What it does |
|--------|----------------|
| `run` | `go run ./cmd/server` |
| `build` | Binary to `bin/server` |
| `test` | `go test ./...` |
| `swagger` | Regenerate `docs/` from code annotations |
| `sync` / `compose-env` | Regenerate `docker/.env` from `config.ini` |
| `docker-build` | `docker build -f docker/Dockerfile` (run `make sync` first so `docker/.env` exists) |
| `compose-up` | `sync` + Postgres, Redis, app |
| `migrate-up` / `migrate-down` / `migrate-down-all` / `migrate-new` | See **Database migrations** |
