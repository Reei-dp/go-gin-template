.PHONY: run build test swagger docker-build compose-up sync compose-env migrate-up migrate-down migrate-down-all migrate-new

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test ./...

swagger:
	go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/server/main.go -o docs --parseInternal

docker-build: sync
	docker build -f docker/Dockerfile -t go-gin-template:local .

# Regenerate docker/.env from config.ini (same pattern as AsteriaVPN Backend)
sync:
	@chmod +x docker/sync_compose_from_config.sh
	./docker/sync_compose_from_config.sh

compose-env: sync

# Full stack (project root): sync → compose; [HTTP] PORT / Postgres / Redis in config.ini drive ports and secrets
compose-up: sync
	docker compose -f docker/docker-compose.yml --env-file docker/.env up -d --build --force-recreate

# Migrations: SQL files in migrations/ (golang-migrate; workflow like Alembic + revision .py).
migrate-up:
	go run ./cmd/migrate -up

migrate-down:
	go run ./cmd/migrate -down

migrate-down-all:
	go run ./cmd/migrate -down-all

# Usage: make migrate-new name=add_user_table
migrate-new:
	@test -n "$(name)" || (echo "Usage: make migrate-new name=your_revision" && false)
	go run github.com/golang-migrate/migrate/v4/cmd/migrate@latest create -ext sql -dir migrations -seq $(name)
