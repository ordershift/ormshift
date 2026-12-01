package sqlite

import (
	"database/sql"
	"fmt"

	// Blank import to register the SQLite driver
	_ "modernc.org/sqlite"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/schema"
)

type sqliteDriver struct {
	sqlBuilder ormshift.SQLBuilder
}

func Driver() ormshift.DatabaseDriver {
	return &sqliteDriver{
		sqlBuilder: newSQLiteBuilder(),
	}
}

func (d *sqliteDriver) Name() string {
	return "sqlite"
}

// ConnectionString returns ":memory:" (or "file::memory:?<options>") for an in-memory database
// and "file:<Database>.db[?<options>]" otherwise. SQLite has no users: User and Password are
// ignored. Settings go in Options as modernc.org/sqlite parameters, e.g. "_pragma".
func (d *sqliteDriver) ConnectionString(params ormshift.ConnectionParams) string {
	options := ""
	if len(params.Options) > 0 {
		options = "?" + params.Options.Encode()
	}
	if params.InMemory {
		if options == "" {
			return ":memory:"
		}
		return "file::memory:" + options
	}
	return fmt.Sprintf("file:%s.db%s", params.Database, options)
}

func (d *sqliteDriver) SQLBuilder() ormshift.SQLBuilder {
	return d.sqlBuilder
}

func (d *sqliteDriver) DBSchema(db *sql.DB) (*schema.DBSchema, error) {
	return schema.NewDBSchema(db, tableNamesQuery, columnTypesQueryFunc(d.sqlBuilder))
}
