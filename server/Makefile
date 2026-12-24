PROTO_ROOT := ../proto

# goose CLI is run via `go run` with a pinned version, so its many DB drivers don't land in go.mod
GOOSE := go run github.com/pressly/goose/v3/cmd/goose@v3.30.2

# auth DB, reachable from the host (compose maps postgres to localhost:5433)
AUTH_DB_URL ?= postgres://auth_service:auth_service@localhost:5433/auth?sslmode=disable
AUTH_MIGRATIONS := internal/migrations/auth

.PHONY: proto migrate-auth-up migrate-auth-down migrate-auth-status
proto:
	protoc --proto_path=$(PROTO_ROOT) --go_out=. --go_opt=module=server $(PROTO_ROOT)/messenger/v1/*.proto

migrate-auth-up:
	$(GOOSE) -dir $(AUTH_MIGRATIONS) postgres "$(AUTH_DB_URL)" up

migrate-auth-down:
	$(GOOSE) -dir $(AUTH_MIGRATIONS) postgres "$(AUTH_DB_URL)" down

migrate-auth-status:
	$(GOOSE) -dir $(AUTH_MIGRATIONS) postgres "$(AUTH_DB_URL)" status
