package postgresql_test

import (
	"database/sql"
	"net/url"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/postgresql"
	"github.com/ordershift/ormshift/v2/internal/testutils"
)

func TestName(t *testing.T) {
	driver := postgresql.Driver()
	testutils.AssertEqualWithLabel(t, "postgres", driver.Name(), "driver.Name")
}

func TestConnectionString(t *testing.T) {
	driver := postgresql.Driver()
	tests := []struct {
		name     string
		params   ormshift.ConnectionParams
		expected string
	}{
		{"defaults", ormshift.ConnectionParams{User: "pg", Password: "123456", Database: "my-db"},
			"host=localhost port=5432 user=pg password=123456 dbname=my-db sslmode=disable"},
		{"values with spaces, quotes and backslashes are quoted", ormshift.ConnectionParams{Host: "db", Port: 6543, User: "pg", Password: `a b'c\d`, Database: "my db"},
			`host=db port=6543 user=pg password='a b\'c\d' dbname='my db' sslmode=disable`},
		{"empty values are quoted", ormshift.ConnectionParams{Database: "db"},
			"host=localhost port=5432 user='' password='' dbname=db sslmode=disable"},
		{"options, with sslmode replacing the default", ormshift.ConnectionParams{User: "pg", Password: "x", Database: "db", Options: url.Values{"sslmode": {"require"}, "application_name": {"my app"}}},
			"host=localhost port=5432 user=pg password=x dbname=db application_name='my app' sslmode=require"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutils.AssertEqualWithLabel(t, tt.expected, driver.ConnectionString(tt.params), "driver.ConnectionString")
		})
	}
}

func TestDBSchema(t *testing.T) {
	driver := postgresql.Driver()
	db, err := sql.Open(driver.Name(), "host=localhost port=5432 user=pg password=123456 dbname=my-db sslmode=disable")
	if !testutils.AssertNotNilResultAndNilError(t, db, err, "sql.Open") {
		return
	}
	defer func() { _ = db.Close() }()

	schema, err := driver.DBSchema(db)
	if !testutils.AssertNotNilResultAndNilError(t, schema, err, "driver.DBSchema") {
		return
	}
}

func TestDBSchemaFailsWhenDBIsNil(t *testing.T) {
	driver := postgresql.Driver()
	schema, err := driver.DBSchema(nil)
	if !testutils.AssertNilResultAndNotNilError(t, schema, err, "driver.DBSchema") {
		return
	}
	testutils.AssertErrorMessage(t, "failed to get db schema: db cannot be nil", err, "driver.DBSchema")
}
