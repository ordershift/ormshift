package postgresql_test

import (
	"testing"

	"github.com/ordershift/ormshift/v2/dialects/postgresql"
	"github.com/ordershift/ormshift/v2/internal/testutils"
	"github.com/ordershift/ormshift/v2/schema"
)

func fiscalRateTable(t *testing.T) schema.Table {
	t.Helper()
	tbl := schema.NewTable("fiscal_rate")
	err := tbl.AddColumns(
		schema.NewColumnParams{Name: "valid_from", Type: schema.Date, NotNull: true},
		schema.NewColumnParams{Name: "rate", Type: schema.Decimal, Precision: 15, Scale: 4},
		schema.NewColumnParams{Name: "ratio", Type: schema.Decimal},
	)
	if !testutils.AssertNilError(t, err, "Table.AddColumns") {
		t.FailNow()
	}
	return tbl
}

func TestCreateTableWithDateAndDecimalPrecision(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()
	expectedSQL := `CREATE TABLE "fiscal_rate" ("valid_from" DATE NOT NULL,"rate" NUMERIC(15,4),"ratio" DOUBLE PRECISION);`
	testutils.AssertEqualWithLabel(t, expectedSQL, sqlBuilder.CreateTable(fiscalRateTable(t)), "SQLBuilder.CreateTable")
}

func TestAlterTableAddNotNullDateColumn(t *testing.T) {
	sqlBuilder := postgresql.Driver().SQLBuilder()
	column := schema.NewColumn(schema.NewColumnParams{Name: "valid_to", Type: schema.Date, NotNull: true})
	expectedSQL := `ALTER TABLE "fiscal_rate" ADD COLUMN "valid_to" DATE NOT NULL DEFAULT '1900-01-01';`
	testutils.AssertEqualWithLabel(t, expectedSQL, sqlBuilder.AlterTableAddColumn("fiscal_rate", column), "SQLBuilder.AlterTableAddColumn")
	testutils.AssertEqualWithLabel(t, "DATE", sqlBuilder.ColumnTypeAsString(schema.Date), "SQLBuilder.ColumnTypeAsString")
}
