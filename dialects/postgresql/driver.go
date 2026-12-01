package postgresql

import (
	"database/sql"
	"fmt"
	"sort"
	"strings"

	// Blank import to register the PostgreSQL driver
	_ "github.com/lib/pq"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/schema"
)

type postgresqlDriver struct {
	sqlBuilder ormshift.SQLBuilder
}

func Driver() ormshift.DatabaseDriver {
	return &postgresqlDriver{
		sqlBuilder: newPostgreSQLBuilder(),
	}
}

func (d *postgresqlDriver) Name() string {
	return "postgres"
}

func (d *postgresqlDriver) ConnectionString(params ormshift.ConnectionParams) string {
	host := params.Host
	if host == "" {
		host = "localhost"
	}
	port := params.Port
	if port == 0 {
		port = 5432
	}
	pairs := []string{
		keyValue("host", host),
		keyValue("port", fmt.Sprint(port)),
		keyValue("user", params.User),
		keyValue("password", params.Password),
		keyValue("dbname", params.Database),
	}
	if params.Options.Get("sslmode") == "" {
		pairs = append(pairs, "sslmode=disable")
	}
	keys := make([]string, 0, len(params.Options))
	for key := range params.Options {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		for _, value := range params.Options[key] {
			pairs = append(pairs, keyValue(key, value))
		}
	}
	return strings.Join(pairs, " ")
}

// keyValue writes key=value for lib/pq. A value that is empty or has white space, a single quote
// or a backslash is written between single quotes, with ' and \ escaped by a backslash.
func keyValue(key, value string) string {
	if value == "" || strings.ContainsAny(value, " \t\r\n'\\") {
		value = "'" + strings.NewReplacer(`\`, `\`, `'`, `\'`).Replace(value) + "'"
	}
	return key + "=" + value
}

func (d *postgresqlDriver) SQLBuilder() ormshift.SQLBuilder {
	return d.sqlBuilder
}

func (d *postgresqlDriver) DBSchema(db *sql.DB) (*schema.DBSchema, error) {
	return schema.NewDBSchema(db, tableNamesQuery, columnTypesQueryFunc(d.sqlBuilder))
}
