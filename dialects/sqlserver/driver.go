package sqlserver

import (
	"database/sql"
	"fmt"
	"net/url"

	// Blank import to register the SQL Server driver
	_ "github.com/microsoft/go-mssqldb"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/schema"
)

type sqlserverDriver struct {
	sqlBuilder ormshift.SQLBuilder
}

func Driver() ormshift.DatabaseDriver {
	return &sqlserverDriver{
		sqlBuilder: newSQLServerBuilder(),
	}
}

func (d *sqlserverDriver) Name() string {
	return "sqlserver"
}

// ConnectionString uses the URL format of go-mssqldb, sqlserver://user:password@host:port/instance?database=db,
// so that user, password and options are escaped (a ";" in a password does not break it).
// Host defaults to localhost; the port is left out when 0.
func (d *sqlserverDriver) ConnectionString(params ormshift.ConnectionParams) string {
	host := params.Host
	if host == "" {
		host = "localhost"
	}
	if params.Port > 0 {
		host = fmt.Sprintf("%s:%d", host, params.Port)
	}
	query := url.Values{}
	for key, values := range params.Options {
		query[key] = values
	}
	if params.Database != "" {
		query.Set("database", params.Database)
	}
	u := url.URL{
		Scheme:   "sqlserver",
		User:     url.UserPassword(params.User, params.Password),
		Host:     host,
		Path:     params.Instance,
		RawQuery: query.Encode(),
	}
	return u.String()
}

func (d *sqlserverDriver) SQLBuilder() ormshift.SQLBuilder {
	return d.sqlBuilder
}

func (d *sqlserverDriver) DBSchema(db *sql.DB) (*schema.DBSchema, error) {
	return schema.NewDBSchema(db, tableNamesQuery, columnTypesQueryFunc(d.sqlBuilder))
}
