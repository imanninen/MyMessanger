PROTO_ROOT := ../proto

# goose CLI is run via `go run` with a pinned version, so its many DB drivers don't land in go.mod
GOOSE := go run github.com/pressly/goose/v3/cmd/goose@v3.30.2

COMPOSE_ENV := ../deploy/compose/.env
-include $(COMPOSE_ENV)

# auth DB, reachable from the host (compose maps postgres to localhost:5433)
AUTH_DB_URL ?= postgres://auth_service:$(AUTH_DB_PASSWORD)@localhost:5433/auth?sslmode=disable
AUTH_MIGRATIONS := internal/migrations/auth

.PHONY: proto check-auth-db migrate-auth-up migrate-auth-down migrate-auth-status
proto:
	protoc --proto_path=$(PROTO_ROOT) --go_out=. --go_opt=module=server $(PROTO_ROOT)/messenger/v1/*.proto

check-auth-db:
	@test -n "$(AUTH_DB_PASSWORD)" || { echo "AUTH_DB_PASSWORD is not set: create $(COMPOSE_ENV) from .env.example"; exit 1; }

# "@" hides the command itself, so the DB URL with the password isn't printed to the terminal
migrate-auth-up: check-auth-db
	@echo "goose up: $(AUTH_MIGRATIONS)"
	@$(GOOSE) -dir $(AUTH_MIGRATIONS) postgres "$(AUTH_DB_URL)" up

migrate-auth-down: check-auth-db
	@echo "goose down: $(AUTH_MIGRATIONS)"
	@$(GOOSE) -dir $(AUTH_MIGRATIONS) postgres "$(AUTH_DB_URL)" down

migrate-auth-status: check-auth-db
	@$(GOOSE) -dir $(AUTH_MIGRATIONS) postgres "$(AUTH_DB_URL)" status
