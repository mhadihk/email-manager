package database

import (
	"database/sql"
	"log/slog"
	"time"

	"github.com/jmoiron/sqlx"
)

// QueryLogger wraps sqlx.DB to add query logging
type QueryLogger struct {
	db     *sqlx.DB
	logger *slog.Logger
}

// NewQueryLogger creates a new query logger wrapper
func NewQueryLogger(db *sqlx.DB, logger *slog.Logger) *QueryLogger {
	return &QueryLogger{
		db:     db,
		logger: logger,
	}
}

// Get wraps sqlx.DB.Get with logging
func (ql *QueryLogger) Get(dest interface{}, query string, args ...interface{}) error {
	start := time.Now()
	redactedArgs := ql.redactSensitiveArgs(args)
	
	ql.logger.Debug("Executing query",
		"query", query,
		"args", redactedArgs,
		"operation", "Get",
	)
	
	err := ql.db.Get(dest, query, args...)
	duration := time.Since(start)
	
	if err != nil {
		ql.logger.Error("Query failed",
			"query", query,
			"args", redactedArgs,
			"operation", "Get",
			"duration_ms", duration.Milliseconds(),
			"error", err.Error(),
		)
	} else {
		ql.logger.Info("Query completed",
			"query", query,
			"args", redactedArgs,
			"operation", "Get",
			"duration_ms", duration.Milliseconds(),
		)
	}
	
	return err
}

// Select wraps sqlx.DB.Select with logging
func (ql *QueryLogger) Select(dest interface{}, query string, args ...interface{}) error {
	start := time.Now()
	redactedArgs := ql.redactSensitiveArgs(args)
	
	ql.logger.Debug("Executing query",
		"query", query,
		"args", redactedArgs,
		"operation", "Select",
	)
	
	err := ql.db.Select(dest, query, args...)
	duration := time.Since(start)
	
	if err != nil {
		ql.logger.Error("Query failed",
			"query", query,
			"args", redactedArgs,
			"operation", "Select",
			"duration_ms", duration.Milliseconds(),
			"error", err.Error(),
		)
	} else {
		ql.logger.Info("Query completed",
			"query", query,
			"args", redactedArgs,
			"operation", "Select",
			"duration_ms", duration.Milliseconds(),
		)
	}
	
	return err
}

// Exec wraps sqlx.DB.Exec with logging
func (ql *QueryLogger) Exec(query string, args ...interface{}) (sql.Result, error) {
	start := time.Now()
	redactedArgs := ql.redactSensitiveArgs(args)
	
	ql.logger.Debug("Executing query",
		"query", query,
		"args", redactedArgs,
		"operation", "Exec",
	)
	
	result, err := ql.db.Exec(query, args...)
	duration := time.Since(start)
	
	if err != nil {
		ql.logger.Error("Query failed",
			"query", query,
			"args", redactedArgs,
			"operation", "Exec",
			"duration_ms", duration.Milliseconds(),
			"error", err.Error(),
		)
	} else {
		rowsAffected, _ := result.RowsAffected()
		ql.logger.Info("Query completed",
			"query", query,
			"args", redactedArgs,
			"operation", "Exec",
			"duration_ms", duration.Milliseconds(),
			"rows_affected", rowsAffected,
		)
	}
	
	return result, err
}

// NamedExec wraps sqlx.DB.NamedExec with logging
func (ql *QueryLogger) NamedExec(query string, arg interface{}) (sql.Result, error) {
	start := time.Now()
	redactedArg := ql.redactSensitiveNamedArgs(arg)
	
	ql.logger.Debug("Executing query",
		"query", query,
		"args", redactedArg,
		"operation", "NamedExec",
	)
	
	result, err := ql.db.NamedExec(query, arg)
	duration := time.Since(start)
	
	if err != nil {
		ql.logger.Error("Query failed",
			"query", query,
			"args", redactedArg,
			"operation", "NamedExec",
			"duration_ms", duration.Milliseconds(),
			"error", err.Error(),
		)
	} else {
		rowsAffected, _ := result.RowsAffected()
		ql.logger.Info("Query completed",
			"query", query,
			"args", redactedArg,
			"operation", "NamedExec",
			"duration_ms", duration.Milliseconds(),
			"rows_affected", rowsAffected,
		)
	}
	
	return result, err
}

// QueryRow wraps sqlx.DB.QueryRow with logging
func (ql *QueryLogger) QueryRow(query string, args ...interface{}) *sql.Row {
	start := time.Now()
	redactedArgs := ql.redactSensitiveArgs(args)
	
	ql.logger.Debug("Executing query",
		"query", query,
		"args", redactedArgs,
		"operation", "QueryRow",
	)
	
	row := ql.db.QueryRow(query, args...)
	duration := time.Since(start)
	
	ql.logger.Info("Query row started",
		"query", query,
		"args", redactedArgs,
		"operation", "QueryRow",
		"duration_ms", duration.Milliseconds(),
	)
	
	return row
}

// redactSensitiveArgs redacts sensitive fields from query arguments
// Note: This is a simple implementation. For better security, check query field names
func (ql *QueryLogger) redactSensitiveArgs(args []interface{}) []interface{} {
	redacted := make([]interface{}, len(args))
	for i, arg := range args {
		// For now, we don't redact positional args as we can't determine field names
		// In production, you might want to parse the query to identify sensitive fields
		redacted[i] = arg
	}
	return redacted
}

// redactSensitiveNamedArgs redacts sensitive fields from named query arguments
func (ql *QueryLogger) redactSensitiveNamedArgs(arg interface{}) interface{} {
	// For named args (structs), we redact the entire struct to be safe
	// In production, use reflection to check field names and only redact
	// fields named "password", "token", "secret", etc.
	// For now, we'll return a placeholder to indicate the struct was redacted
	return "[REDACTED_STRUCT]"
}

// GetDB returns the underlying sqlx.DB (for cases where direct access is needed)
func (ql *QueryLogger) GetDB() *sqlx.DB {
	return ql.db
}

