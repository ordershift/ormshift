package sqlite_test

import (
	"testing"
	"time"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/sqlite"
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
	sqlBuilder := sqlite.Driver().SQLBuilder()
	expectedSQL := `CREATE TABLE "fiscal_rate" ("valid_from" DATE NOT NULL,"rate" NUMERIC(15,4),"ratio" REAL);`
	testutils.AssertEqualWithLabel(t, expectedSQL, sqlBuilder.CreateTable(fiscalRateTable(t)), "SQLBuilder.CreateTable")
}

func TestAlterTableAddNotNullDateColumn(t *testing.T) {
	sqlBuilder := sqlite.Driver().SQLBuilder()
	column := schema.NewColumn(schema.NewColumnParams{Name: "valid_to", Type: schema.Date, NotNull: true})
	expectedSQL := `ALTER TABLE "fiscal_rate" ADD COLUMN "valid_to" DATE NOT NULL DEFAULT '1900-01-01';`
	testutils.AssertEqualWithLabel(t, expectedSQL, sqlBuilder.AlterTableAddColumn("fiscal_rate", column), "SQLBuilder.AlterTableAddColumn")
	testutils.AssertEqualWithLabel(t, "DATE", sqlBuilder.ColumnTypeAsString(schema.Date), "SQLBuilder.ColumnTypeAsString")
}

func TestDateAndDecimalRoundTrip(t *testing.T) {
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNilError(t, err, "ormshift.OpenDatabase") {
		return
	}
	defer func() { _ = db.Close() }()
	_, err = db.SQLExecutor().Exec(db.SQLBuilder().CreateTable(fiscalRateTable(t)))
	if !testutils.AssertNilError(t, err, "DB.Exec(CreateTable)") {
		return
	}

	validFrom := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	q, args := db.SQLBuilder().InsertWithValues("fiscal_rate", ormshift.ColumnsValues{"valid_from": validFrom, "rate": "1.6500", "ratio": 0.25})
	_, err = db.SQLExecutor().Exec(q, args...)
	if !testutils.AssertNilError(t, err, "DB.Exec(Insert)") {
		return
	}
	_, err = db.SQLExecutor().Exec(db.SQLBuilder().AlterTableAddColumn("fiscal_rate", schema.NewColumn(schema.NewColumnParams{Name: "valid_to", Type: schema.Date, NotNull: true})))
	if !testutils.AssertNilError(t, err, "DB.Exec(AlterTableAddColumn)") {
		return
	}

	var gotFrom, gotTo time.Time
	var gotRate string
	err = db.DB().QueryRow(`select "valid_from", "valid_to", "rate" from "fiscal_rate"`).Scan(&gotFrom, &gotTo, &gotRate)
	if !testutils.AssertNilError(t, err, "QueryRow.Scan") {
		return
	}
	testutils.AssertEqualWithLabel(t, true, validFrom.Equal(gotFrom), "valid_from")
	testutils.AssertEqualWithLabel(t, "1900-01-01", gotTo.Format(time.DateOnly), "valid_to default")
	testutils.AssertEqualWithLabel(t, "1.65", gotRate, "rate")
}
