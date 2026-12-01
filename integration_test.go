package ormshift_test

import (
	"database/sql/driver"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/internal/testutils"
	"github.com/ordershift/ormshift/v2/migrations"
	"github.com/ordershift/ormshift/v2/schema"
)

// The integration tests run the generated SQL on real databases: SQLite always, PostgreSQL and
// SQL Server when their ORMSHIFT_TEST_* variables are set (see testutils.ForEachDatabase and the CI).

// itDecimal has a value-receiver Value, like decimal.Decimal.
type itDecimal struct{ text string }

func (d itDecimal) Value() (driver.Value, error) { return d.text, nil }

func createIntegrationTables(t *testing.T, db *ormshift.Database) {
	t.Helper()
	testutils.DropTables(t, db, "it_product", "it_category")

	category := schema.NewTable("it_category")
	_ = category.AddColumns(
		schema.NewColumnParams{Name: "id", Type: schema.Integer, NotNull: true},
		schema.NewColumnParams{Name: "name", Type: schema.Varchar, Size: 50, NotNull: true},
	)
	_ = category.SetPrimaryKey("id")

	product := schema.NewTable("it_product")
	err := product.AddColumns(
		schema.NewColumnParams{Name: "id", Type: schema.Integer, NotNull: true, AutoIncrement: true},
		schema.NewColumnParams{Name: "code", Type: schema.Varchar, Size: 20, NotNull: true},
		schema.NewColumnParams{Name: "description", Type: schema.Varchar, Size: 200}, // SQL Server cannot index VARCHAR(MAX)
		schema.NewColumnParams{Name: "category_id", Type: schema.Integer},
		schema.NewColumnParams{Name: "price", Type: schema.Monetary},
		schema.NewColumnParams{Name: "rate", Type: schema.Decimal, Precision: 15, Scale: 4},
		schema.NewColumnParams{Name: "ratio", Type: schema.Decimal},
		schema.NewColumnParams{Name: "stock", Type: schema.Integer, NotNull: true, Default: "0"},
		schema.NewColumnParams{Name: "active", Type: schema.Boolean},
		schema.NewColumnParams{Name: "valid_from", Type: schema.Date},
		schema.NewColumnParams{Name: "created_at", Type: schema.DateTime},
		schema.NewColumnParams{Name: "changed_at", Type: schema.DateTimeOffSet},
		schema.NewColumnParams{Name: "photo", Type: schema.Binary},
		schema.NewColumnParams{Name: "deleted_at", Type: schema.DateTime},
	)
	if !testutils.AssertNilError(t, err, "AddColumns") {
		t.FailNow()
	}
	_ = product.SetPrimaryKey("id")
	_ = product.AddUniqueConstraint("code")
	_ = product.AddForeignKey([]string{"category_id"}, "it_category", []string{"id"})
	_ = product.AddIndex("category_id", "stock")
	_ = product.AddUniqueIndex("description")

	for _, tbl := range []schema.Table{category, product} {
		if _, err := db.SQLExecutor().Exec(db.SQLBuilder().CreateTable(tbl)); !testutils.AssertNilError(t, err, "CreateTable "+tbl.Name()) {
			t.FailNow()
		}
	}
	for i := 0; i < 2; i++ { // CreateIndex is idempotent
		for _, index := range product.Indexes() {
			if _, err := db.SQLExecutor().Exec(db.SQLBuilder().CreateIndex(product.Name(), index)); !testutils.AssertNilError(t, err, "CreateIndex "+index.Name()) {
				t.FailNow()
			}
		}
	}
	t.Cleanup(func() { testutils.DropTables(t, db, "it_product", "it_category") })
}

func productCodes(t *testing.T, db *ormshift.Database, params ormshift.SelectParams) string {
	t.Helper()
	params.Table = "it_product"
	params.Columns = []string{"code"}
	q, args := db.SQLBuilder().SelectWith(params)
	rows, err := db.SQLExecutor().Query(q, args...)
	if !testutils.AssertNilError(t, err, "Query "+q) {
		t.FailNow()
	}
	defer func() { _ = rows.Close() }()
	var codes []string
	for rows.Next() {
		var code string
		_ = rows.Scan(&code)
		codes = append(codes, code)
	}
	return strings.Join(codes, ",")
}

func TestIntegrationSchemaAndQueries(t *testing.T) {
	testutils.ForEachDatabase(t, func(t *testing.T, it testutils.IntegrationDatabase) {
		db, b := it.DB, it.DB.SQLBuilder()
		ex := db.SQLExecutor()
		createIntegrationTables(t, db)

		testutils.AssertEqualWithLabel(t, true, testutils.NoError[bool](t)(db.DBSchema().HasTable("IT_PRODUCT")), "HasTable ignores case")
		testutils.AssertEqualWithLabel(t, true, testutils.NoError[bool](t)(db.DBSchema().HasColumn("it_product", "valid_from")), "HasColumn")

		q, args := b.InsertWithValues("it_category", ormshift.ColumnsValues{"id": 1, "name": "food"})
		if _, err := ex.Exec(q, args...); !testutils.AssertNilError(t, err, "insert category") {
			return
		}

		validFrom := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
		ids := map[string]int64{}
		for i, code := range []string{"A", "B", "C", "D"} {
			q, args := b.InsertWith(ormshift.InsertParams{
				Table: "it_product",
				Values: ormshift.ColumnsValues{
					"code": code, "description": "product " + code, "category_id": 1, "price": 9.9,
					"rate": "1.6500", "ratio": 0.25, "stock": 10 * (i + 1), "active": i%2 == 0,
					"valid_from": validFrom, "created_at": validFrom, "changed_at": validFrom, "photo": []byte{1, 2, 3},
				},
				Returning: []string{"id"},
			})
			var id int64
			if err := ex.QueryRow(q, args...).Scan(&id); !testutils.AssertNilError(t, err, "insert returning id") {
				return
			}
			ids[code] = id
		}
		testutils.AssertEqualWithLabel(t, true, ids["A"] > 0 && ids["B"] > ids["A"], "auto-increment ids")

		var rate string
		var active bool
		var gotValidFrom time.Time
		q, args = b.SelectWith(ormshift.SelectParams{Table: "it_product", Columns: []string{"rate", "active", "valid_from"}, Where: ormshift.Eq("code", "A")})
		if err := ex.QueryRow(q, args...).Scan(&rate, &active, &gotValidFrom); testutils.AssertNilError(t, err, "read typed values") {
			expectedRate := "1.6500"
			if it.Name == "sqlite" {
				expectedRate = "1.65" // SQLite has no exact decimal
			}
			testutils.AssertEqualWithLabel(t, expectedRate, rate, "Decimal(15,4)")
			testutils.AssertEqualWithLabel(t, true, active, "Boolean")
			testutils.AssertEqualWithLabel(t, "2026-12-01", gotValidFrom.Format(time.DateOnly), "Date")
		}

		asc := []ormshift.OrderBy{ormshift.Asc("code")}
		testutils.AssertEqualWithLabel(t, "B,C", productCodes(t, db, ormshift.SelectParams{Where: ormshift.And(ormshift.In("stock", 20, 30), ormshift.IsNull("deleted_at")), OrderBy: asc}), "in and is null")
		testutils.AssertEqualWithLabel(t, "A,D", productCodes(t, db, ormshift.SelectParams{Where: ormshift.Or(ormshift.Lt("stock", 15), ormshift.Ge("stock", 40)), OrderBy: asc}), "or")
		testutils.AssertEqualWithLabel(t, "C,D", productCodes(t, db, ormshift.SelectParams{OrderBy: asc, Offset: 2}), "offset without limit")
		testutils.AssertEqualWithLabel(t, "B", productCodes(t, db, ormshift.SelectParams{OrderBy: asc, Limit: 1, Offset: 1}), "limit and offset")
		testutils.AssertEqualWithLabel(t, 2, len(strings.Split(productCodes(t, db, ormshift.SelectParams{Limit: 2}), ",")), "limit without order")
		testutils.AssertEqualWithLabel(t, "", productCodes(t, db, ormshift.SelectParams{Where: ormshift.In("code")}), "empty in")
		testutils.AssertEqualWithLabel(t, "A", productCodes(t, db, ormshift.SelectParams{Where: ormshift.Like("description", "%t A")}), "like")

		q, args = b.UpdateWith(ormshift.UpdateParams{Table: "it_product", Set: ormshift.ColumnsValues{"stock": ormshift.Increment(5)}, Where: ormshift.Eq("code", "A"), Returning: []string{"stock"}})
		var stock int
		if err := ex.QueryRow(q, args...).Scan(&stock); testutils.AssertNilError(t, err, "update returning") {
			testutils.AssertEqualWithLabel(t, 15, stock, "incremented stock")
		}

		upsert := func(values ormshift.ColumnsValues, update []string) {
			t.Helper()
			q, args := b.UpsertWith(ormshift.UpsertParams{Table: "it_product", Values: values, ConflictColumns: []string{"code"}, UpdateColumns: update})
			if _, err := ex.Exec(q, args...); !testutils.AssertNilError(t, err, "upsert "+q) {
				t.FailNow()
			}
		}
		upsert(ormshift.ColumnsValues{"code": "A", "stock": 99, "description": "renamed"}, nil)
		upsert(ormshift.ColumnsValues{"code": "E", "stock": 50, "description": "new"}, nil)
		upsert(ormshift.ColumnsValues{"code": "B", "stock": 0, "description": "ignored"}, []string{})
		testutils.AssertEqualWithLabel(t, "A,E", productCodes(t, db, ormshift.SelectParams{Where: ormshift.Gt("stock", 45), OrderBy: asc}), "after upserts")
		testutils.AssertEqualWithLabel(t, "B", productCodes(t, db, ormshift.SelectParams{Where: ormshift.Eq("description", "product B")}), "upsert kept B")

		q, args = b.DeleteWith(ormshift.DeleteParams{Table: "it_product", Where: ormshift.Eq("code", "E"), Returning: []string{"code"}})
		var deleted string
		if err := ex.QueryRow(q, args...).Scan(&deleted); testutils.AssertNilError(t, err, "delete returning") {
			testutils.AssertEqualWithLabel(t, "E", deleted, "deleted code")
		}

		q, args = b.InsertWithValues("it_product", ormshift.ColumnsValues{"code": "F", "description": "product B"})
		if _, err := ex.Exec(q, args...); err == nil {
			t.Error("the unique index on description must reject a duplicate")
		}

		// A nil pointer to a type with a value-receiver Value (like *decimal.Decimal) is NULL.
		var nilRate *itDecimal
		for code, rate := range map[string]*itDecimal{"G": nilRate, "H": {text: "2.5000"}} {
			q, args = b.InsertWithValues("it_product", ormshift.ColumnsValues{"code": code, "description": "product " + code, "rate": rate})
			if _, err := ex.Exec(q, args...); !testutils.AssertNilError(t, err, "insert pointer valuer "+code) {
				return
			}
		}
		testutils.AssertEqualWithLabel(t, "G", productCodes(t, db, ormshift.SelectParams{Where: ormshift.And(ormshift.In("code", "G", "H"), ormshift.IsNull("rate"))}), "nil pointer valuer is NULL")

		page := b.SelectWithPagination(b.Select("it_product", []string{"code"}, nil), 2, 2)
		rows, err := ex.Query(page)
		if testutils.AssertNilError(t, err, "SelectWithPagination") {
			_ = rows.Close()
		}

		for _, column := range []schema.Column{
			schema.NewColumn(schema.NewColumnParams{Name: "valid_to", Type: schema.Date, NotNull: true}),
			schema.NewColumn(schema.NewColumnParams{Name: "notes", Type: schema.Varchar, NotNull: true}),
		} {
			if _, err := ex.Exec(b.AlterTableAddColumn("it_product", column)); !testutils.AssertNilError(t, err, "AlterTableAddColumn "+column.Name()) {
				return
			}
			if _, err := ex.Exec(b.AlterTableDropColumn("it_product", column.Name())); !testutils.AssertNilError(t, err, "AlterTableDropColumn "+column.Name()) {
				return
			}
		}
		for _, index := range []string{"IX_it_product_category_id_stock", "UX_it_product_description"} {
			for i := 0; i < 2; i++ { // DropIndex is idempotent
				if _, err := ex.Exec(b.DropIndex("it_product", index)); !testutils.AssertNilError(t, err, "DropIndex "+index) {
					return
				}
			}
		}
	})
}

// itNotes creates a table; itFails creates one and then fails.
type itNotes struct{}

func (itNotes) Up(m *migrations.Migrator) error {
	db := m.Database()
	has, err := db.DBSchema().HasTable("it_note")
	if err != nil || has {
		return err
	}
	tbl := schema.NewTable("it_note")
	_ = tbl.AddColumns(schema.NewColumnParams{Name: "id", Type: schema.Integer, NotNull: true}, schema.NewColumnParams{Name: "text", Type: schema.Varchar, Size: 100})
	_ = tbl.SetPrimaryKey("id")
	_, err = db.SQLExecutor().Exec(db.SQLBuilder().CreateTable(tbl))
	return err
}
func (itNotes) Down(m *migrations.Migrator) error {
	db := m.Database()
	_, err := db.SQLExecutor().Exec(db.SQLBuilder().DropTable("it_note"))
	return err
}

type itFails struct{}

func (itFails) Up(m *migrations.Migrator) error {
	db := m.Database()
	tbl := schema.NewTable("it_half_done")
	_ = tbl.AddColumns(schema.NewColumnParams{Name: "id", Type: schema.Integer})
	if _, err := db.SQLExecutor().Exec(db.SQLBuilder().CreateTable(tbl)); err != nil {
		return err
	}
	return errors.New("intentional failure")
}
func (itFails) Down(*migrations.Migrator) error { return nil }

func TestIntegrationMigrations(t *testing.T) {
	testutils.ForEachDatabase(t, func(t *testing.T, it testutils.IntegrationDatabase) {
		db := it.DB
		testutils.DropTables(t, db, "it_migrations", "it_note", "it_half_done")
		t.Cleanup(func() { testutils.DropTables(t, db, "it_migrations", "it_note", "it_half_done") })
		config := func() *migrations.MigratorConfig {
			return migrations.NewMigratorConfig().WithTableName("it_migrations")
		}

		migrator, err := migrations.Migrate(db, config(), itNotes{})
		if !testutils.AssertNilError(t, err, "Migrate") {
			return
		}
		testutils.AssertEqualWithLabel(t, true, testutils.NoError[bool](t)(db.DBSchema().HasTable("it_note")), "table created by the migration")
		testutils.AssertEqualWithLabel(t, 0, len(migrator.ValidateAppliedMigrations()), "checksum problems")

		_, err = migrations.Migrate(db, config(), itNotes{}, itFails{})
		testutils.AssertErrorMessage(t, `failed to apply migration "itFails": intentional failure`, err, "Migrate with a failing migration")
		testutils.AssertEqualWithLabel(t, false, testutils.NoError[bool](t)(db.DBSchema().HasTable("it_half_done")), "failed migration rolled back")

		again, err := migrations.NewMigrator(db, config())
		if !testutils.AssertNilError(t, err, "NewMigrator") {
			return
		}
		again.Add(itNotes{})
		if !testutils.AssertNilError(t, again.RevertLastAppliedMigration(), "RevertLastAppliedMigration") {
			return
		}
		testutils.AssertEqualWithLabel(t, false, testutils.NoError[bool](t)(db.DBSchema().HasTable("it_note")), "reverted table")
	})
}
