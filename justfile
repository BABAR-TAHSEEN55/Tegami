
dev:
    CONFIG_PATH=config/local.yaml air

build:
    @go build -o bin/api ./cmd/api

run:
    @./bin/api

db:
    @sqlite3 storage/storage.db
