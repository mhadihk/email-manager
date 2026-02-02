# Migration helper script for email-manager
# Usage: ./scripts/migrate.sh [command] [name]
# Commands: create, up, down, version

set -e

MIGRATIONS_DIR="migrations"
DATABASE_URL="${DATABASE_URL:-postgres://email_user:email_password@localhost:5432/email_manager?sslmode=disable}"

case "$1" in
  create)
    if [ -z "$2" ]; then
      echo "Usage: $0 create <migration_name>"
      exit 1
    fi
    migrate create -ext sql -dir "$MIGRATIONS_DIR" -seq "$2"
    echo "Created migration files in $MIGRATIONS_DIR"
    ;;
  up)
    migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" up
    ;;
  down)
    migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" down
    ;;
  version)
    migrate -path "$MIGRATIONS_DIR" -database "$DATABASE_URL" version
    ;;
  *)
    echo "Usage: $0 {create|up|down|version} [name]"
    echo ""
    echo "Commands:"
    echo "  create <name>  - Create a new migration"
    echo "  up             - Run all pending migrations"
    echo "  down           - Rollback the last migration"
    echo "  version        - Show current migration version"
    exit 1
    ;;
esac









