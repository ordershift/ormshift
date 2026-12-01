package sqlserver_test

import (
	"testing"

	"github.com/ordershift/ormshift/v2/dialects/sqlserver"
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
	sqlBuilder := sqlserver.Driver().SQLBuilder()
	tbl := indexedOrderTable(t)
	indexes := tbl.Indexes()
	testutils.AssertEqualWithLabel(t, "IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name = N'IX_order_customer_id_id' AND object_id = OBJECT_ID(N'[order]')) CREATE INDEX [IX_order_customer_id_id] ON [order] ([customer_id],[id]);", sqlBuilder.CreateIndex(tbl.Name(), indexes[0]), "SQLBuilder.CreateIndex")
	testutils.AssertEqualWithLabel(t, "IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name = N'UX_order_number' AND object_id = OBJECT_ID(N'[order]')) CREATE UNIQUE INDEX [UX_order_number] ON [order] ([number]);", sqlBuilder.CreateIndex(tbl.Name(), indexes[1]), "SQLBuilder.CreateIndex unique")
	testutils.AssertEqualWithLabel(t, "DROP INDEX IF EXISTS [IX_order_customer_id_id] ON [order];", sqlBuilder.DropIndex(tbl.Name(), indexes[0].Name()), "SQLBuilder.DropIndex")
}

func TestCreateIndexEscapesQuotesInLiterals(t *testing.T) {
	tbl := schema.NewTable("o'rder")
	_ = tbl.AddColumns(schema.NewColumnParams{Name: "id", Type: schema.Integer})
	_ = tbl.AddIndex("id")
	expectedSQL := "IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name = N'IX_o''rder_id' AND object_id = OBJECT_ID(N'[o''rder]')) CREATE INDEX [IX_o'rder_id] ON [o'rder] ([id]);"
	testutils.AssertEqualWithLabel(t, expectedSQL, sqlserver.Driver().SQLBuilder().CreateIndex(tbl.Name(), tbl.Indexes()[0]), "SQLBuilder.CreateIndex")
}
