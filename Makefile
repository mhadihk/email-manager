.PHONY: help build build-debug run run-debug test test-debug test-coverage clean proto migrate-up migrate-down migrate-create docker-up docker-down docker-logs deps install debug-attach debug-launch test-integration test-integration-single

# Variables
BINARY_NAME=email-manager
BINARY_PATH=./bin/$(BINARY_NAME)
PROTO_DIR=proto/email
MIGRATIONS_DIR=./migrations
DATABASE_URL?=postgres://email_user:email_password@localhost:5432/email_manager?sslmode=disable
DEBUG_PORT?=2345
DEBUG_HOST?=localhost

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
	@echo "Installing Delve debugger..."
	@which dlv > /dev/null || go install github.com/go-delve/delve/cmd/dlv@latest
	@echo "Done!"

deps: install ## Alias for install

proto: ## Generate Go code from Protocol Buffers
	@echo "Generating proto code..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/*.proto
	@echo "Proto code generated!"

build: ## Build the application (production)
	@echo "Building $(BINARY_NAME)..."
	CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BINARY_PATH) cmd/server/main.go
	@echo "Build complete: $(BINARY_PATH)"

build-debug: ## Build the application with debug symbols
	@echo "Building $(BINARY_NAME) with debug symbols..."
	go build -gcflags="all=-N -l" -o $(BINARY_PATH) cmd/server/main.go
	@echo "Debug build complete: $(BINARY_PATH)"

run: ## Run the application
	@echo "Starting $(BINARY_NAME)..."
	go run cmd/server/main.go

run-debug: build-debug ## Run the application with debug build
	@echo "Starting $(BINARY_NAME) (debug build)..."
	$(BINARY_PATH)

debug-launch: ## Launch application with debugger headless mode
	@echo "Launching debugger on port $(DEBUG_PORT)..."
	@if [ ! -f $(BINARY_PATH) ]; then \
		echo "Binary not found. Building with debug symbols first..."; \
		$(MAKE) build-debug; \
	fi
	dlv exec $(BINARY_PATH) --headless --listen=:$(DEBUG_PORT) --api-version=2 --accept-multiclient

debug-console: ## Launch application with debugger console
	@if [ ! -f $(BINARY_PATH) ]; then \
		echo "Binary not found. Building with debug symbols first..."; \
		$(MAKE) build-debug; \
	fi
	dlv exec $(BINARY_PATH)

debug-attach: ## Attach debugger to running process (usage: make debug-attach PID=1234)
	@if [ -z "$(PID)" ]; then \
		echo "Error: PID is required. Usage: make debug-attach PID=1234"; \
		echo "Available Go processes:"; \
		ps aux | grep -E "(go|$(BINARY_NAME))" | grep -v grep || true; \
		exit 1; \
	fi
	dlv attach $(PID) --headless --listen=:$(DEBUG_PORT) --api-version=2

debug-test: ## Debug a specific test (usage: make debug-test TEST=TestName)
	@if [ -z "$(TEST)" ]; then \
		echo "Error: TEST is required. Usage: make debug-test TEST=TestName"; \
		echo "Available tests:"; \
		go test -list . ./... 2>/dev/null | head -20; \
		exit 1; \
	fi
	@echo "Debugging test: $(TEST)"
	dlv test -- -test.run "^$(TEST)$$"

test: ## Run tests
	@echo "Running tests..."
	go test -v ./...

test-debug: ## Run tests with debug output
	@echo "Running tests with debug..."
	go test -v -race ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-integration: ## Run integration tests (requires MailHog and PostgreSQL running)
	@echo "Running integration tests..."
	@echo "Note: Ensure MailHog and PostgreSQL are running: docker-compose up -d postgres mailhog"
	go test -v -tags=integration ./...

test-integration-single: ## Run a single integration test (usage: make test-integration-single TEST=TestName)
	@if [ -z "$(TEST)" ] || [ "$(TEST)" = "" ]; then \
		echo "Error: TEST is required. Usage: make test-integration-single TEST=TestName"; \
		echo ""; \
		echo "Available integration tests:"; \
		grep -h "^func Test" internal/email/*_integration_test.go 2>/dev/null | sed 's/func //; s/(.*//' | sort | sed 's/^/  /' || echo "  (No integration tests found)"; \
		exit 1; \
	fi
	@echo "Running integration test: $(TEST)"
	@echo "Note: Ensure MailHog and PostgreSQL are running: docker-compose up -d postgres mailhog"
	go test -v -tags=integration -run "^$(TEST)$$" ./internal/email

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

dev-debug: docker-up migrate-up debug-launch ## Start dev environment with debugger
	@echo "Dev environment with debugger ready on port $(DEBUG_PORT)"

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