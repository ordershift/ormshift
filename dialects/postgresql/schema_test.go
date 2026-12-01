package postgresql_test

import (
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/postgresql"
	"github.com/ordershift/ormshift/v2/internal/testutils"
)

func TestHasTable(t *testing.T) {
	db, err := ormshift.OpenDatabase(postgresql.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNotNilResultAndNilError(t, db, err, "ormshift.OpenDatabase") {
		return
	}
	defer func() { _ = db.Close() }()

	if has, _ := db.DBSchema().HasTable("user"); has { // no server in the tests: false, with or without an error
		t.Errorf("Expected HasTable('user') to be false")
	}
}

func TestHasColumn(t *testing.T) {
	db, err := ormshift.OpenDatabase(postgresql.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNotNilResultAndNilError(t, db, err, "ormshift.OpenDatabase") {
		return
	}
	defer func() { _ = db.Close() }()

	if has, _ := db.DBSchema().HasColumn("user", "id"); has {
		t.Errorf("Expected HasColumn('user', 'id') to be false")
	}
}
