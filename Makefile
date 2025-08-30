include .env
export

.PHONY: build run stop migrate-up migrate-down

build:
    @echo "Building Go server..."
    go build -o bin/server ./cmd/server

run: stop
    @echo "Starting services and server..."
    docker-compose up -d
    ./bin/server

stop:
    @echo "Stopping services..."
    docker-compose down

migrate-up:
    @echo "Running migrations..."
    sqlx migrate run --database-url $(POSTGRES_URL)

migrate-down:
    @echo "Rolling back migrations..."
    sqlx migrate revert --database-url $(POSTGRES_URL)