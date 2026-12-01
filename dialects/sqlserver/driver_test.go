package sqlserver_test

import (
	"database/sql"
	"net/url"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/sqlserver"
	"github.com/ordershift/ormshift/v2/internal/testutils"
)

func TestName(t *testing.T) {
	driver := sqlserver.Driver()
	testutils.AssertEqualWithLabel(t, "sqlserver", driver.Name(), "driver.Name")
}

func TestConnectionString(t *testing.T) {
	driver := sqlserver.Driver()
	tests := []struct {
		name     string
		params   ormshift.ConnectionParams
		expected string
	}{
		{"host, port and instance", ormshift.ConnectionParams{Host: "my-server", Port: 1433, Instance: "sqlexpress", User: "sa", Password: "123456", Database: "my-db"},
			"sqlserver://sa:123456@my-server:1433/sqlexpress?database=my-db"},
		{"default host", ormshift.ConnectionParams{User: "sa", Password: "x", Database: "db"},
			"sqlserver://sa:x@localhost?database=db"},
		{"special characters are escaped", ormshift.ConnectionParams{User: "sa", Password: "p;a@ss/w rd", Database: "my db"},
			"sqlserver://sa:p;a%40ss%2Fw%20rd@localhost?database=my+db"},
		{"options", ormshift.ConnectionParams{User: "sa", Password: "x", Database: "db", Options: url.Values{"encrypt": {"disable"}}},
			"sqlserver://sa:x@localhost?database=db&encrypt=disable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutils.AssertEqualWithLabel(t, tt.expected, driver.ConnectionString(tt.params), "driver.ConnectionString")
		})
	}
}

func TestDBSchema(t *testing.T) {
	driver := sqlserver.Driver()
	db, err := sql.Open(driver.Name(), "server=my-server\\sqlexpress;port=1433;user id=sa;password=123456;database=my-db")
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
	driver := sqlserver.Driver()
	schema, err := driver.DBSchema(nil)
	if !testutils.AssertNilResultAndNotNilError(t, schema, err, "driver.DBSchema") {
		return
	}
	testutils.AssertErrorMessage(t, "failed to get db schema: db cannot be nil", err, "driver.DBSchema")
}

func TestConnectionStringRoundTrip(t *testing.T) {
	password := "p;a@ss/w rd:%"
	connectionString := sqlserver.Driver().ConnectionString(ormshift.ConnectionParams{User: "sa", Password: password, Database: "my db"})
	parsed, err := url.Parse(connectionString)
	if !testutils.AssertNilError(t, err, "url.Parse") {
		return
	}
	got, _ := parsed.User.Password()
	testutils.AssertEqualWithLabel(t, password, got, "password")
	testutils.AssertEqualWithLabel(t, "my db", parsed.Query().Get("database"), "database")
}
