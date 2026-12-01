package ormshift

import (
	"context"
	"database/sql"
)

// SQLExecutor defines the interface for executing SQL commands, relying on database/sql package.
// *sql.DB and *sql.Tx implement it.
type SQLExecutor interface {
	Exec(query string, args ...any) (sql.Result, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}
