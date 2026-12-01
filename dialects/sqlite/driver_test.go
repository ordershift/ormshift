package sqlite_test

import (
	"database/sql"
	"net/url"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/sqlite"
	"github.com/ordershift/ormshift/v2/internal/testutils"
)

func TestName(t *testing.T) {
	driver := sqlite.Driver()
	testutils.AssertEqualWithLabel(t, "sqlite", driver.Name(), "driver.Name")
}

func TestConnectionString(t *testing.T) {
	driver := sqlite.Driver()
	tests := []struct {
		name     string
		params   ormshift.ConnectionParams
		expected string
	}{
		{"file, user and password are ignored", ormshift.ConnectionParams{User: "user", Password: "123456", Database: "my-db"}, "file:my-db.db"},
		{"file with options", ormshift.ConnectionParams{Database: "my-db", Options: url.Values{"_pragma": {"foreign_keys(1)", "busy_timeout(5000)"}}}, "file:my-db.db?_pragma=foreign_keys%281%29&_pragma=busy_timeout%285000%29"},
		{"in memory with options", ormshift.ConnectionParams{InMemory: true, Options: url.Values{"_pragma": {"foreign_keys(1)"}}}, "file::memory:?_pragma=foreign_keys%281%29"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutils.AssertEqualWithLabel(t, tt.expected, driver.ConnectionString(tt.params), "driver.ConnectionString")
		})
	}
}

func TestConnectionStringOptionsReachTheDriver(t *testing.T) {
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true, Options: url.Values{"_pragma": {"foreign_keys(1)"}}})
	if !testutils.AssertNilError(t, err, "ormshift.OpenDatabase") {
		return
	}
	defer func() { _ = db.Close() }()
	var enabled int
	if err := db.DB().QueryRow("PRAGMA foreign_keys").Scan(&enabled); testutils.AssertNilError(t, err, "PRAGMA foreign_keys") {
		testutils.AssertEqualWithLabel(t, 1, enabled, "foreign_keys")
	}
}

func TestConnectionStringInMemory(t *testing.T) {
	driver := sqlite.Driver()
	returnedConnectionString := driver.ConnectionString(ormshift.ConnectionParams{InMemory: true})
	expectedConnectionString := ":memory:"
	testutils.AssertEqualWithLabel(t, expectedConnectionString, returnedConnectionString, "driver.ConnectionString")
}

func TestDBSchema(t *testing.T) {
	driver := sqlite.Driver()
	db, err := sql.Open(driver.Name(), driver.ConnectionString(ormshift.ConnectionParams{InMemory: true}))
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
	driver := sqlite.Driver()
	schema, err := driver.DBSchema(nil)
	if !testutils.AssertNilResultAndNotNilError(t, schema, err, "driver.DBSchema") {
		return
	}
	testutils.AssertErrorMessage(t, "failed to get db schema: db cannot be nil", err, "driver.DBSchema")
}
