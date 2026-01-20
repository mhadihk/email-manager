.PHONY: help build run test clean proto migrate-up migrate-down migrate-create docker-up docker-down docker-logs deps install

# Variables
BINARY_NAME=email-manager
BINARY_PATH=./bin/$(BINARY_NAME)
PROTO_DIR=proto/email
MIGRATIONS_DIR=migrations
DATABASE_URL?=postgres://email_user:email_password@localhost:5432/email_manager?sslmode=disable

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Install dependencies and tools
	@echo "Installing dependencies..."
	go mod download
	@echo "Installing protoc plugins..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@echo "Installing golang-migrate..."
	@which migrate > /dev/null || (echo "Installing golang-migrate..." && go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest)
	@echo "Done!"

deps: install ## Alias for install

proto: ## Generate Go code from Protocol Buffers
	@echo "Generating proto code..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/*.proto
	@echo "Proto code generated!"

build: ## Build the application
	@echo "Building $(BINARY_NAME)..."
	go build -o $(BINARY_PATH) cmd/server/main.go
	@echo "Build complete: $(BINARY_PATH)"

run: ## Run the application
	@echo "Starting $(BINARY_NAME)..."
	go run cmd/server/main.go

test: ## Run tests
	@echo "Running tests..."
	go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	@echo "Clean complete!"

docker-up: ## Start PostgreSQL with Docker Compose
	@echo "Starting PostgreSQL..."
	docker-compose up -d
	@echo "PostgreSQL started!"

docker-down: ## Stop PostgreSQL
	@echo "Stopping PostgreSQL..."
	docker-compose down
	@echo "PostgreSQL stopped!"

docker-logs: ## Show PostgreSQL logs
	docker-compose logs -f postgres

docker-reset: ## Reset PostgreSQL (stop, remove volumes, start)
	@echo "Resetting PostgreSQL..."
	docker-compose down -v
	docker-compose up -d
	@echo "PostgreSQL reset complete!"

migrate-up: ## Run all pending migrations
	@echo "Running migrations..."
	migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" up
	@echo "Migrations complete!"

migrate-down: ## Rollback the last migration
	@echo "Rolling back migration..."
	migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" down
	@echo "Rollback complete!"

migrate-version: ## Show current migration version
	@migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" version

migrate-create: ## Create a new migration (usage: make migrate-create NAME=migration_name)
	@if [ -z "$(NAME)" ]; then \
		echo "Error: NAME is required. Usage: make migrate-create NAME=migration_name"; \
		exit 1; \
	fi
	@echo "Creating migration: $(NAME)"
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(NAME)
	@echo "Migration files created!"

migrate-force: ## Force migration version (usage: make migrate-force VERSION=1)
	@if [ -z "$(VERSION)" ]; then \
		echo "Error: VERSION is required. Usage: make migrate-force VERSION=1"; \
		exit 1; \
	fi
	@echo "Forcing migration version to $(VERSION)..."
	migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" force $(VERSION)

dev-setup: docker-up migrate-up ## Complete development setup (database + migrations)
	@echo "Development environment ready!"

dev: docker-up migrate-up run ## Start development environment and run server

lint: ## Run linter
	@echo "Running linter..."
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

fmt: ## Format code
	@echo "Formatting code..."
	go fmt ./...
	@echo "Format complete!"

vet: ## Run go vet
	@echo "Running go vet..."
	go vet ./...

check: fmt vet test ## Run all checks (format, vet, test)

.DEFAULT_GOAL := help

