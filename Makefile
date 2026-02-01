.PHONY: run test lint build docker-build docker-up docker-down migrate ci help

GO := go
GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)
BINARY_NAME := urlshortener

help:
	@echo "Available targets:"
	@echo "  make run         - Run the application locally"
	@echo "  make test        - Run all tests"
	@echo "  make lint        - Run golangci-lint"
	@echo "  make build       - Build the Go binary"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-up   - Start app + DB using Docker Compose"
	@echo "  make docker-down - Stop Docker Compose"
	@echo "  make migrate     - Run database migrations"
	@echo "  make ci          - Run all CI checks (test + lint)"
	@echo "  make help        - Show this help message"

run:
	@echo "Running application..."
	$(GO) run ./cmd/server

test:
	@echo "Running tests..."
	$(GO) test -v -race -cover ./...

lint:
	@echo "Running linter..."
	golangci-lint run

build:
	@echo "Building binary..."
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) $(GO) build -o $(BINARY_NAME) ./cmd/server

docker-build:
	@echo "Building Docker image..."
	docker build -t urlshortener:latest .

docker-up:
	@echo "Starting Docker Compose..."
	docker-compose up -d

docker-down:
	@echo "Stopping Docker Compose..."
	docker-compose down

migrate:
	@echo "Running database migrations..."
	psql "${DATABASE_URL}" -f migrations/001_init.up.sql

ci: test lint
	@echo "All CI checks passed!"

clean:
	@echo "Cleaning up..."
	rm -f $(BINARY_NAME)
