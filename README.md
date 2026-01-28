# Email Manager Service

A Go microservice that provides email sending capabilities via gRPC API, supporting both preconfigured SMTP services (like SendGrid) and on-premise SMTP servers.

## Features

- **Company-specific SMTP configurations** - Each company can configure their own SMTP server
- **Hybrid template system** - Base templates in files (version controlled) + global company customizations in database
- **Global template customization** - One customization configuration per company applies to all email templates
- **Flexible SMTP support** - Works with SendGrid, on-premise, or any SMTP server
- **SMTP encryption options** - Support for none, STARTTLS, and SSL/TLS encryption methods
- **Template engine** - Full Go template support with variables, conditionals, and loops
- **HTML and plain text emails** - Support for both content types
- **Multiple recipients** - To, CC, BCC support
- **Email attachments** - Support for file attachments
- **Bulk email sending** - Batch email sending with per-email error tracking
- **Docker Compose setup** - Easy PostgreSQL 14 database setup
- **Dependency injection** - Clean architecture with dependency injection

## Prerequisites

- Go 1.21 or later
- Docker and Docker Compose
- Protocol Buffers compiler (protoc)
- golang-migrate CLI tool

## Installation

### Install Protocol Buffers Compiler

**macOS:**
```bash
brew install protobuf
```

**Linux:**
```bash
sudo apt-get install protobuf-compiler
# or
sudo yum install protobuf-compiler
```

**Windows:**
Download from https://github.com/protocolbuffers/protobuf/releases

### Install golang-migrate

**macOS:**
```bash
brew install golang-migrate
```

**Linux:**
```bash
curl -L https://github.com/golang-migrate/migrate/releases/download/v4.19.1/migrate.linux-amd64.tar.gz | tar xvz
sudo mv migrate /usr/local/bin/migrate
```

**Or using Go:**
```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

### Install Go Dependencies

```bash
go mod download
```

## Getting Started

### Quick Start (Using Makefile)

The easiest way to get started is using the Makefile:

```bash
# Install all dependencies and tools
make install

# Complete development setup (database + migrations)
make dev-setup

# Generate proto code
make proto

# Start development environment and run server
make dev
```

Or use individual commands:

```bash
# Start PostgreSQL
make docker-up

# Run migrations
make migrate-up

# Run the server
make run
```

### Manual Setup

#### 1. Start PostgreSQL Database

Start the PostgreSQL database using Docker Compose:

```bash
make docker-up
# or
docker-compose up -d
```

This will start PostgreSQL 14 on port 5432 with:
- Database: `email_manager`
- User: `email_user`
- Password: `email_password`

#### 2. Configure Environment Variables

Copy the example environment file and update as needed:

```bash
cp .env.example .env
```

Edit `.env` with your configuration:

```env
DATABASE_URL=postgres://email_user:email_password@localhost:5432/email_manager?sslmode=disable
GRPC_PORT=50051
DEFAULT_SMTP_HOST=smtp.sendgrid.net
DEFAULT_SMTP_PORT=587
DEFAULT_SMTP_USERNAME=apikey
DEFAULT_SMTP_PASSWORD=your-api-key
DEFAULT_SMTP_FROM_EMAIL=noreply@example.com
DEFAULT_SMTP_FROM_NAME=Email Service
```

#### 3. Generate Protocol Buffers Code

Generate Go code from proto files:

```bash
make proto
# or manually:
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/email/email.proto
```

#### 4. Run Migrations

Migrations will run automatically when you start the server, but you can also run them manually:

```bash
# Using Makefile
make migrate-up

# Using the migration script
./scripts/migrate.sh up

# Or using migrate directly
migrate -path migrations -database "postgres://email_user:email_password@localhost:5432/email_manager?sslmode=disable" up
```

#### 5. Start the Server

```bash
make run
# or
go run cmd/server/main.go
```

The gRPC server will start on port 50051 (or the port specified in your `.env` file).

## Database Migrations

### Creating New Migrations

To create a new migration:

```bash
# Using Makefile (recommended)
make migrate-create NAME=migration_name

# Using the migration script
./scripts/migrate.sh create migration_name
```

This will create two files:
- `migrations/XXX_migration_name.up.sql` - Migration to apply
- `migrations/XXX_migration_name.down.sql` - Migration to rollback

### Running Migrations

**Up (apply all pending migrations):**
```bash
make migrate-up
# or
./scripts/migrate.sh up
```

**Down (rollback last migration):**
```bash
make migrate-down
# or
./scripts/migrate.sh down
```

**Check current version:**
```bash
make migrate-version
# or
./scripts/migrate.sh version
```

**Force migration version (if needed):**
```bash
make migrate-force VERSION=1
```

### Migration Files

Migrations are stored in the `migrations/` directory:
- `001_create_smtp_configs.up.sql` - Creates smtp_configs table
- `001_create_smtp_configs.down.sql` - Drops smtp_configs table
- `002_create_template_customizations.up.sql` - Creates template_customizations table
- `002_create_template_customizations.down.sql` - Drops template_customizations table

## Project Structure

```
email-manager/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go           # Configuration management
│   ├── database/
│   │   ├── repository.go       # Database repository interface
│   │   ├── postgres.go         # PostgreSQL implementation
│   │   └── models/
│   │       └── models.go       # Database models
│   ├── email/
│   │   ├── service.go          # Email service implementation
│   │   ├── smtp_client.go      # SMTP client wrapper
│   │   └── template.go        # Template engine
│   └── server/
│       └── server.go            # gRPC server setup
├── templates/
│   ├── welcome_email.tmpl      # Base template files
│   └── password_reset.tmpl
├── migrations/
│   ├── 001_create_smtp_configs.up.sql
│   ├── 001_create_smtp_configs.down.sql
│   ├── 002_create_template_customizations.up.sql
│   └── 002_create_template_customizations.down.sql
├── scripts/
│   └── migrate.sh              # Migration helper script
├── proto/
│   └── email/
│       ├── email.proto         # gRPC service definitions
│       ├── email.pb.go          # Generated code
│       └── email_grpc.pb.go     # Generated gRPC code
├── docker-compose.yml          # Docker Compose for PostgreSQL 14
├── go.mod
├── go.sum
└── README.md
```

## API Usage

### gRPC Service Methods

**Email Sending:**
- `SendEmail` - Send a single email
- `SendBulkEmail` - Send emails to multiple recipients
- `SendTemplatedEmail` - Send email using a template

**SMTP Configuration:**
- `GetSMTPConfig` - Get SMTP configuration for a company
- `UpdateSMTPConfig` - Create or update SMTP configuration
- `DeleteSMTPConfig` - Delete SMTP configuration

**Template Customizations:**
- `GetTemplateCustomizations` - Get template customizations for a company
- `UpdateTemplateCustomizations` - Create or update template customizations
- `DeleteTemplateCustomizations` - Delete template customizations

### Example gRPC Client

```go
import (
    "context"
    "google.golang.org/grpc"
    pb "email-manager/proto/email"
)

conn, _ := grpc.Dial("localhost:50051", grpc.WithInsecure())
client := pb.NewEmailServiceClient(conn)

// Send email
req := &pb.SendEmailRequest{
    CompanyId: &pb.UUID{Value: "company-uuid"},
    From: &pb.EmailAddress{Email: "sender@example.com"},
    To: []*pb.EmailAddress{{Email: "recipient@example.com"}},
    Subject: "Test Email",
    BodyHtml: "<h1>Hello</h1>",
}

resp, _ := client.SendEmail(context.Background(), req)
```

## Email Templates

Base templates are stored in the `templates/` directory and support Go template syntax:

- Variables: `{{.UserName}}`, `{{.CompanyName}}`
- Conditionals: `{{if .Condition}}...{{else}}...{{end}}`
- Loops: `{{range .Items}}{{.Name}}{{end}}`
- Functions: `{{len .Items}}`, `{{index .Items 0}}`

Templates automatically receive company customizations:
- `ContentDescription` - Custom text description
- `LinkedInPageURL` - LinkedIn URL (if enabled)
- `OtherLinks` - Map of additional links

## SMTP Configuration

Each company can configure their own SMTP server with:
- Server address (hostname or IP)
- Port (25, 587, 465)
- Encryption method (none, starttls, ssl_tls)
- From address
- Username and password for authentication

If a company doesn't have a custom SMTP config, the service falls back to the default configuration.

## Testing

### Running Tests

The project includes both unit tests and integration tests:

**Unit Tests:**
```bash
make test
# or
go test ./...
```

**Integration Tests:**
Integration tests require MailHog and PostgreSQL to be running:

```bash
# Start required services
docker-compose up -d postgres mailhog

# Run integration tests
make test-integration
# or
go test -tags=integration ./...
```

### MailHog Setup

MailHog is used for testing email delivery. It provides:
- SMTP server on port `1025` (for sending emails)
- Web UI on port `8025` (http://localhost:8025) to view emails
- API on `http://localhost:8025/api/v2/messages` to verify emails programmatically

**Start MailHog:**
```bash
docker-compose up -d mailhog
```

**View emails in browser:**
Open http://localhost:8025 in your browser to see all captured emails.

### Test Structure

- **Unit Tests** (`internal/email/template_test.go`):
  - Test template rendering
  - Test subject extraction
  - Test variable substitution
  - Test conditional rendering

- **Integration Tests** (`internal/email/service_integration_test.go`):
  - Test email sending with MailHog
  - Test template rendering with real SMTP
  - Verify email content via MailHog API
  - Test with and without customizations

### Test Data

Test data fixtures are located in `test/testdata/`:
- `welcome_email_data.json` - Basic welcome email test data
- `welcome_email_with_customizations.json` - Welcome email with customizations
- `password_reset_data.json` - Basic password reset test data
- `password_reset_with_customizations.json` - Password reset with customizations

### Writing New Tests

When adding new templates, create corresponding tests:

1. Add unit test in `template_test.go` for rendering
2. Add integration test in `service_integration_test.go` for email delivery
3. Add test data fixture in `test/testdata/`

## Development

### Makefile Commands

The project includes a comprehensive Makefile for common development tasks:

```bash
# Show all available commands
make help

# Install dependencies and tools
make install

# Generate proto code
make proto

# Build the application
make build

# Run the application
make run

# Run tests
make test

# Run integration tests (requires MailHog and PostgreSQL)
make test-integration

# Run tests with coverage
make test-coverage

# Format code
make fmt

# Run go vet
make vet

# Run all checks (format, vet, test)
make check

# Docker commands
make docker-up      # Start PostgreSQL
make docker-down    # Stop PostgreSQL
make docker-logs    # Show logs
make docker-reset   # Reset database (removes volumes)

# Migration commands
make migrate-up      # Run migrations
make migrate-down    # Rollback migration
make migrate-version # Show version
make migrate-create NAME=name  # Create migration
make migrate-force VERSION=1   # Force version

# Development shortcuts
make dev-setup  # Complete setup (docker + migrations)
make dev        # Start dev environment and run server
```

### Manual Commands

**Running Tests:**
```bash
make test
# or
go test ./...
```

**Building:**
```bash
make build
# or
go build -o bin/email-manager cmd/server/main.go
```

**Running:**
```bash
make run
# or
./bin/email-manager
```

## License

MIT
