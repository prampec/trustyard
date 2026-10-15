package sqlite

import (
	"database/sql"
	"embed"
	"time"

	dbmigrate "github.com/prampec/trustyard/internal/store/migrate"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

var sqliteDialect = dbmigrate.Dialect{
	CreateSchemaTable: `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`,
	Placeholder: func(int) string { return "?" },
	Now:         func() any { return time.Now().UTC().Format(time.RFC3339) },
}

// runMigrations applies every embedded migration that hasn't been
// recorded in schema_migrations yet -- see internal/store/migrate.Run's
// doc comment. Only sqliteDialect ("?" placeholders, a TEXT applied_at
// column) differs from internal/store/postgres's runMigrations.
func runMigrations(db *sql.DB) error {
	return dbmigrate.Run(db, migrationsFS, "migrations", sqliteDialect)
}
