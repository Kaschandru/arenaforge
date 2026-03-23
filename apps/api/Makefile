.PHONY: dev build test lint migrate-up migrate-down clean

APP_NAME=arenaforge-api
BUILD_DIR=./bin

dev:
	go run ./cmd/server/main.go

build:
	CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME) ./cmd/server/main.go

test:
	go test -v -race -cover ./...

lint:
	golangci-lint run ./...

migrate-up:
	go run ./cmd/server/main.go --migrate-up

migrate-down:
	go run ./cmd/server/main.go --migrate-down

clean:
	rm -rf $(BUILD_DIR)
