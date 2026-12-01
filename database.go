package ormshift

import (
	"database/sql"
	"net/url"

	"github.com/ordershift/ormshift/v2/errs"
	"github.com/ordershift/ormshift/v2/schema"
)

type ConnectionParams struct {
	Host     string
	Instance string
	Port     uint16
	User     string
	Password string
	Database string
	InMemory bool
	// Options are extra parameters for the driver, added to the connection string with the right
	// escaping, e.g. url.Values{"sslmode": {"require"}} (PostgreSQL), {"encrypt": {"true"}}
	// (SQL Server) or {"_pragma": {"foreign_keys(1)", "busy_timeout(5000)"}} (SQLite).
	Options url.Values
}

type DatabaseDriver interface {
	Name() string
	ConnectionString(params ConnectionParams) string
	SQLBuilder() SQLBuilder
	DBSchema(db *sql.DB) (*schema.DBSchema, error)
}

type Database struct {
	driver           DatabaseDriver
	db               *sql.DB
	connectionString string
	sqlBuilder       SQLBuilder
	dbSchema         *schema.DBSchema
	executor         SQLExecutor // nil: db
}

func OpenDatabase(driver DatabaseDriver, params ConnectionParams) (*Database, error) {
	if driver == nil {
		err := errs.Nil("database driver")
		return nil, failedToOpenDatabase(err)
	}
	connectionString := driver.ConnectionString(params)
	db, err := sql.Open(driver.Name(), connectionString)
	if err != nil {
		return nil, failedToOpenDatabase(err)
	}
	dbSchema, err := driver.DBSchema(db)
	if err != nil {
		return nil, failedToOpenDatabase(err)
	}

	return &Database{
		driver:           driver,
		db:               db,
		connectionString: connectionString,
		sqlBuilder:       driver.SQLBuilder(),
		dbSchema:         dbSchema,
	}, nil
}

func failedToOpenDatabase(err error) error {
	return errs.FailedTo("open database", err)
}

func (d *Database) Close() error {
	return d.db.Close()
}

func (d *Database) DB() *sql.DB {
	return d.db
}

func (d *Database) SQLExecutor() SQLExecutor {
	if d.executor != nil {
		return d.executor
	}
	return d.db
}

// WithExecutor returns a copy of the database whose SQLExecutor and DBSchema are the given ones,
// e.g. a *sql.Tx and a schema that queries through it. DB still returns the *sql.DB.
func (d *Database) WithExecutor(executor SQLExecutor, dbSchema *schema.DBSchema) *Database {
	copied := *d
	copied.executor = executor
	copied.dbSchema = dbSchema
	return &copied
}

func (d *Database) DriverName() string {
	return d.driver.Name()
}

func (d *Database) ConnectionString() string {
	// ConnectionParams is mutable for simplicity, so we store the connection string used to open the database
	return d.connectionString
}

func (d *Database) SQLBuilder() SQLBuilder {
	return d.sqlBuilder
}

func (d *Database) DBSchema() *schema.DBSchema {
	return d.dbSchema
}
