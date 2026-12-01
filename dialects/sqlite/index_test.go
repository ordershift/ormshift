package sqlite_test

import (
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/sqlite"
	"github.com/ordershift/ormshift/v2/internal/testutils"
	"github.com/ordershift/ormshift/v2/schema"
)

func indexedOrderTable(t *testing.T) schema.Table {
	t.Helper()
	tbl := schema.NewTable("order")
	_ = tbl.AddColumns(
		schema.NewColumnParams{Name: "id", Type: schema.Integer},
		schema.NewColumnParams{Name: "number", Type: schema.Varchar, Size: 20},
		schema.NewColumnParams{Name: "customer_id", Type: schema.Integer},
	)
	if err := tbl.AddIndex("customer_id", "id"); !testutils.AssertNilError(t, err, "Table.AddIndex") {
		t.FailNow()
	}
	if err := tbl.AddUniqueIndex("number"); !testutils.AssertNilError(t, err, "Table.AddUniqueIndex") {
		t.FailNow()
	}
	return tbl
}

func TestCreateIndexAndDropIndex(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()
	tbl := indexedOrderTable(t)
	indexes := tbl.Indexes()
	testutils.AssertEqualWithLabel(t, `CREATE INDEX IF NOT EXISTS "IX_order_customer_id_id" ON "order" ("customer_id","id");`, sqlBuilder.CreateIndex(tbl.Name(), indexes[0]), "SQLBuilder.CreateIndex")
	testutils.AssertEqualWithLabel(t, `CREATE UNIQUE INDEX IF NOT EXISTS "UX_order_number" ON "order" ("number");`, sqlBuilder.CreateIndex(tbl.Name(), indexes[1]), "SQLBuilder.CreateIndex unique")
	testutils.AssertEqualWithLabel(t, `DROP INDEX IF EXISTS "IX_order_customer_id_id";`, sqlBuilder.DropIndex(tbl.Name(), indexes[0].Name()), "SQLBuilder.DropIndex")
}

func TestIndexesOnARealDatabase(t *testing.T) {
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNilError(t, err, "ormshift.OpenDatabase") {
		return
	}
	defer func() { _ = db.Close() }()
	tbl := indexedOrderTable(t)
	exec := func(query string, args ...any) error {
		_, err := db.SQLExecutor().Exec(query, args...)
		return err
	}
	if !testutils.AssertNilError(t, exec(db.SQLBuilder().CreateTable(tbl)), "CreateTable") {
		return
	}
	for i := 0; i < 2; i++ { // creating twice is a no-op
		for _, ix := range tbl.Indexes() {
			if !testutils.AssertNilError(t, exec(db.SQLBuilder().CreateIndex(tbl.Name(), ix)), "CreateIndex") {
				return
			}
		}
	}

	insert := func(id int, number string) error {
		q, args := db.SQLBuilder().InsertWithValues("order", ormshift.ColumnsValues{"id": id, "number": number, "customer_id": 1})
		return exec(q, args...)
	}
	if !testutils.AssertNilError(t, insert(1, "A-1"), "first insert") {
		return
	}
	if err := insert(2, "A-1"); err == nil {
		t.Error("the unique index must reject a duplicate number")
	}

	ux := tbl.Indexes()[1]
	for i := 0; i < 2; i++ { // dropping twice is a no-op
		if !testutils.AssertNilError(t, exec(db.SQLBuilder().DropIndex(tbl.Name(), ux.Name())), "DropIndex") {
			return
		}
	}
	testutils.AssertNilError(t, insert(2, "A-1"), "insert after dropping the unique index")
}
