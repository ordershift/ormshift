package postgresql_test

import (
	"testing"

	"github.com/ordershift/ormshift/v2/dialects/postgresql"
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
	sqlBuilder := postgresql.Driver().SQLBuilder()
	tbl := indexedOrderTable(t)
	indexes := tbl.Indexes()
	testutils.AssertEqualWithLabel(t, `CREATE INDEX IF NOT EXISTS "IX_order_customer_id_id" ON "order" ("customer_id","id");`, sqlBuilder.CreateIndex(tbl.Name(), indexes[0]), "SQLBuilder.CreateIndex")
	testutils.AssertEqualWithLabel(t, `CREATE UNIQUE INDEX IF NOT EXISTS "UX_order_number" ON "order" ("number");`, sqlBuilder.CreateIndex(tbl.Name(), indexes[1]), "SQLBuilder.CreateIndex unique")
	testutils.AssertEqualWithLabel(t, `DROP INDEX IF EXISTS "IX_order_customer_id_id";`, sqlBuilder.DropIndex(tbl.Name(), indexes[0].Name()), "SQLBuilder.DropIndex")
}
