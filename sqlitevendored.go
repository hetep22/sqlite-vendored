// Package sqlitevendored pins modernc.org/sqlite, a pure-Go (cgo-free) SQLite
// driver for database/sql, and vendors it along with all of its dependencies
// into ./vendor so it can be built offline.
package sqlitevendored

import (
	"database/sql"

	_ "modernc.org/sqlite" // registers the "sqlite" database/sql driver
)

// Open opens a SQLite database. dsn is a file path (e.g. "app.db"),
// "file::memory:" for an in-memory database, or a "file:" URI with pragmas
// such as "file:app.db?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)".
func Open(dsn string) (*sql.DB, error) { return sql.Open("sqlite", dsn) }
