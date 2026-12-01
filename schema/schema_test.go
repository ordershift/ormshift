package schema_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/sqlite"
	"github.com/ordershift/ormshift/v2/errs"
	"github.com/ordershift/ormshift/v2/internal/testutils"
	"github.com/ordershift/ormshift/v2/schema"
)

func testColumnTypesQueryFunc(table string) string {
	return fmt.Sprintf("SELECT * FROM %s WHERE 1=0", table)
}

func TestNewDBSchema(t *testing.T) {
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNotNilResultAndNilError(t, db, err, "ormshift.OpenDatabase") {
		return
	}
	defer func() { _ = db.Close() }()

	dbSchema, err := schema.NewDBSchema(db.DB(), "query", testColumnTypesQueryFunc)
	if !testutils.AssertNotNilResultAndNilError(t, dbSchema, err, "schema.NewDBSchema") {
		return
	}
}

func TestNewDBSchemaFailsWhenDBIsNil(t *testing.T) {
	dbSchema, err := schema.NewDBSchema(nil, "query", testColumnTypesQueryFunc)
	if !testutils.AssertNilResultAndNotNilError(t, dbSchema, err, "schema.NewDBSchema") {
		return
	}
	testutils.AssertErrorMessage(t, "failed to get db schema: db cannot be nil", err, "schema.NewDBSchema")
}

func TestHasColumn(t *testing.T) {
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNotNilResultAndNilError(t, db, err, "ormshift.OpenDatabase") {
		return
	}
	defer func() { _ = db.Close() }()

	productAttributeTable := testutils.FakeProductAttributeTable(t)

	_, err = db.SQLExecutor().Exec(sqlite.Driver().SQLBuilder().CreateTable(productAttributeTable))
	if !testutils.AssertNilError(t, err, "DB.Exec") {
		return
	}

	dbSchema := db.DBSchema()
	testutils.AssertEqualWithLabel(t, true, testutils.NoError[bool](t)(dbSchema.HasTable(productAttributeTable.Name())), "DBSchema.HasTable")
	for _, column := range productAttributeTable.Columns() {
		testutils.AssertEqualWithLabel(t, true, testutils.NoError[bool](t)(dbSchema.HasColumn(productAttributeTable.Name(), column.Name())), "DBSchema.HasColumn")
	}
	anyTableName := "any_table"
	anyColumnName := "any_col"
	testutils.AssertEqualWithLabel(t, false, testutils.NoError[bool](t)(dbSchema.HasColumn(productAttributeTable.Name(), anyColumnName)), "DBSchema.HasColumn")
	testutils.AssertEqualWithLabel(t, false, testutils.NoError[bool](t)(dbSchema.HasColumn(anyTableName, anyColumnName)), "DBSchema.HasColumn")
}

func TestHasColumnFailsWhenColumnsQueryFails(t *testing.T) {
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNotNilResultAndNilError(t, db, err, "ormshift.OpenDatabase") {
		return
	}
	defer func() { _ = db.Close() }()
	_, err = db.SQLExecutor().Exec(`CREATE TABLE "t" ("c" INTEGER)`)
	if !testutils.AssertNilError(t, err, "DB.Exec") {
		return
	}

	dbSchema, err := schema.NewDBSchema(db.DB(), "SELECT name FROM sqlite_master WHERE type = 'table'", func(string) string { return "not sql" })
	if !testutils.AssertNotNilResultAndNilError(t, dbSchema, err, "schema.NewDBSchema") {
		return
	}
	has, err := dbSchema.HasColumn("t", "c")
	testutils.AssertEqualWithLabel(t, false, has, "DBSchema.HasColumn")
	testutils.AssertErrorMessage(t, `failed to check column "c" in table "t": SQL logic error: near "not": syntax error (1)`, err, "DBSchema.HasColumn")
}

func TestHasTableAndHasColumnFailWhenDatabaseIsClosed(t *testing.T) {
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNotNilResultAndNilError(t, db, err, "ormshift.OpenDatabase") {
		return
	}
	defer func() { _ = db.Close() }()

	productAttributeTable := testutils.FakeProductAttributeTable(t)

	_, err = db.SQLExecutor().Exec(sqlite.Driver().SQLBuilder().CreateTable(productAttributeTable))
	if !testutils.AssertNilError(t, err, "DB.Exec") {
		return
	}

	err = db.Close()
	if !testutils.AssertNilError(t, err, "DB.Close") {
		return
	}
	dbSchema := db.DBSchema()
	has, err := dbSchema.HasTable(productAttributeTable.Name())
	testutils.AssertEqualWithLabel(t, false, has, "DBSchema.HasTable")
	testutils.AssertErrorMessage(t, `failed to check table "product_attribute": sql: database is closed`, err, "DBSchema.HasTable")
	if !errors.Is(err, errs.ErrFailedTo) {
		t.Errorf("HasTable error must wrap errs.ErrFailedTo, got %v", err)
	}

	has, err = dbSchema.HasColumn(productAttributeTable.Name(), "value")
	testutils.AssertEqualWithLabel(t, false, has, "DBSchema.HasColumn")
	testutils.AssertErrorMessage(t, `failed to check table "product_attribute": sql: database is closed`, err, "DBSchema.HasColumn")
}

func TestNewEmptyDBSchema(t *testing.T) {
	empty := schema.NewEmptyDBSchema()
	testutils.AssertEqualWithLabel(t, false, testutils.NoError[bool](t)(empty.HasTable("any")), "HasTable")
	testutils.AssertEqualWithLabel(t, false, testutils.NoError[bool](t)(empty.HasColumn("any", "c")), "HasColumn")
}

func TestDBSchemaWithQuerierSeesTheTransaction(t *testing.T) {
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNotNilResultAndNilError(t, db, err, "ormshift.OpenDatabase") {
		return
	}
	defer func() { _ = db.Close() }()
	tx, err := db.DB().Begin()
	if !testutils.AssertNilError(t, err, "DB.Begin") {
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`CREATE TABLE "in_tx" ("c" INTEGER)`); !testutils.AssertNilError(t, err, "tx.Exec") {
		return
	}
	inTx := db.DBSchema().WithQuerier(tx)
	testutils.AssertEqualWithLabel(t, true, testutils.NoError[bool](t)(inTx.HasColumn("in_tx", "c")), "HasColumn through the transaction")

	txDB := db.WithExecutor(tx, inTx)
	testutils.AssertEqualWithLabel(t, true, txDB.DBSchema() == inTx, "Database.WithExecutor DBSchema")
	testutils.AssertEqualWithLabel(t, true, txDB.SQLExecutor() == ormshift.SQLExecutor(tx), "Database.WithExecutor SQLExecutor")
	testutils.AssertEqualWithLabel(t, true, db.SQLExecutor() == ormshift.SQLExecutor(db.DB()), "original Database keeps its executor")
}
