.PHONY: run build test sqlc migrate-up migrate-down docker-up docker-down

APP_NAME=user-api
DATABASE_URL?=postgres://postgres:postgres@localhost:5432/userdb?sslmode=disable

run:
	go run ./cmd/server

build:
	go build -o bin/$(APP_NAME) ./cmd/server

test:
	go test ./... -v

# Regenerate the db/sqlc package from db/query/*.sql using sqlc.
# Requires: https://docs.sqlc.dev/en/latest/overview/install.html
sqlc:
	sqlc generate

# Run database migrations up/down.
# Requires: https://github.com/golang-migrate/migrate
migrate-up:
	migrate -path db/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path db/migrations -database "$(DATABASE_URL)" down

docker-up:
	docker compose up --build

docker-down:
	docker compose down -v
