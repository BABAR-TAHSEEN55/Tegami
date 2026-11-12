
dev:
    # @go run cmd/api/main.go
    air

build:
    @go build -o bin/api ./cmd/api

run:
    @./bin/api

db:
    @sqlite3 storage/storage.db
