package testutils

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/postgresql"
	"github.com/ordershift/ormshift/v2/dialects/sqlite"
	"github.com/ordershift/ormshift/v2/dialects/sqlserver"
)

// IntegrationDatabase is a real database the integration tests run against.
type IntegrationDatabase struct {
	Name string // "sqlite", "postgresql" or "sqlserver"
	DB   *ormshift.Database
}

// ForEachDatabase runs test against SQLite in memory and, when their environment variables are
// set, against PostgreSQL (ORMSHIFT_TEST_POSTGRES_HOST, _PORT, _USER, _PASSWORD, _DATABASE) and
// SQL Server (ORMSHIFT_TEST_SQLSERVER_HOST, _PORT, _USER, _PASSWORD, _DATABASE). The SQL Server
// database is created when it does not exist. Use databases that only serve tests: the tests
// create and drop tables.
func ForEachDatabase(t *testing.T, test func(t *testing.T, db IntegrationDatabase)) {
	t.Helper()
	t.Run("sqlite", func(t *testing.T) {
		db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
		if !AssertNilError(t, err, "open sqlite") {
			t.FailNow()
		}
		// one connection: each new connection to :memory: would be another, empty, database
		db.DB().SetMaxOpenConns(1)
		t.Cleanup(func() { _ = db.Close() }) // after the cleanups the test registers
		test(t, IntegrationDatabase{Name: "sqlite", DB: db})
	})
	t.Run("postgresql", func(t *testing.T) {
		params, ok := paramsFromEnv("POSTGRES")
		if !ok {
			t.Skip("ORMSHIFT_TEST_POSTGRES_HOST is not set")
		}
		db := openOrFail(t, postgresql.Driver(), params)
		test(t, IntegrationDatabase{Name: "postgresql", DB: db})
	})
	t.Run("sqlserver", func(t *testing.T) {
		params, ok := paramsFromEnv("SQLSERVER")
		if !ok {
			t.Skip("ORMSHIFT_TEST_SQLSERVER_HOST is not set")
		}
		params.Options = url.Values{"encrypt": {"disable"}}
		master := params
		master.Database = "master"
		admin := openOrFail(t, sqlserver.Driver(), master)
		create := fmt.Sprintf("IF DB_ID(N'%s') IS NULL CREATE DATABASE [%s];", params.Database, params.Database)
		if _, err := admin.SQLExecutor().Exec(create); !AssertNilError(t, err, "create sqlserver test database") {
			t.FailNow()
		}
		db := openOrFail(t, sqlserver.Driver(), params)
		test(t, IntegrationDatabase{Name: "sqlserver", DB: db})
	})
}

func paramsFromEnv(prefix string) (ormshift.ConnectionParams, bool) {
	env := func(name string) string { return os.Getenv("ORMSHIFT_TEST_" + prefix + "_" + name) }
	host := env("HOST")
	if host == "" {
		return ormshift.ConnectionParams{}, false
	}
	port, _ := strconv.ParseUint(env("PORT"), 10, 16)
	return ormshift.ConnectionParams{
		Host:     host,
		Port:     uint16(port),
		User:     env("USER"),
		Password: env("PASSWORD"),
		Database: env("DATABASE"),
	}, true
}

func openOrFail(t *testing.T, driver ormshift.DatabaseDriver, params ormshift.ConnectionParams) *ormshift.Database {
	t.Helper()
	db, err := ormshift.OpenDatabase(driver, params)
	if !AssertNilError(t, err, "open "+driver.Name()) {
		t.FailNow()
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.DB().Ping(); !AssertNilError(t, err, "ping "+driver.Name()) {
		t.FailNow()
	}
	return db
}

// DropTables drops the tables that exist, in order (dependent tables first).
func DropTables(t *testing.T, db *ormshift.Database, tables ...string) {
	t.Helper()
	for _, table := range tables {
		has, err := db.DBSchema().HasTable(table)
		if !AssertNilError(t, err, "HasTable "+table) {
			t.FailNow()
		}
		if has {
			if _, err := db.SQLExecutor().Exec(db.SQLBuilder().DropTable(table)); !AssertNilError(t, err, "DropTable "+table) {
				t.FailNow()
			}
		}
	}
}
