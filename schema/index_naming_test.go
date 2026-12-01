package schema_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/ordershift/ormshift/v2/errs"
	"github.com/ordershift/ormshift/v2/internal/testutils"
	"github.com/ordershift/ormshift/v2/schema"
)

func orderTable(t *testing.T) schema.Table {
	t.Helper()
	tbl := schema.NewTable("order")
	err := tbl.AddColumns(
		schema.NewColumnParams{Name: "id", Type: schema.Integer},
		schema.NewColumnParams{Name: "number", Type: schema.Varchar, Size: 20},
		schema.NewColumnParams{Name: "customer_id", Type: schema.Integer},
		schema.NewColumnParams{Name: "billing_address_id", Type: schema.Integer},
		schema.NewColumnParams{Name: "shipping_address_id", Type: schema.Integer},
	)
	if !testutils.AssertNilError(t, err, "Table.AddColumns") {
		t.FailNow()
	}
	return tbl
}

func TestAddIndexAndAddUniqueIndex(t *testing.T) {
	tbl := orderTable(t)
	if !testutils.AssertNilError(t, tbl.AddIndex("customer_id", "id"), "Table.AddIndex") {
		return
	}
	if !testutils.AssertNilError(t, tbl.AddUniqueIndex("number"), "Table.AddUniqueIndex") {
		return
	}
	indexes := tbl.Indexes()
	testutils.AssertEqualWithLabel(t, 2, len(indexes), "len(Table.Indexes)")
	testutils.AssertEqualWithLabel(t, "IX_order_customer_id_id", indexes[0].Name(), "Index.Name")
	testutils.AssertEqualWithLabel(t, "customer_id,id", strings.Join(indexes[0].Columns(), ","), "Index.Columns")
	testutils.AssertEqualWithLabel(t, false, indexes[0].Unique(), "Index.Unique")
	testutils.AssertEqualWithLabel(t, "UX_order_number", indexes[1].Name(), "Index.Name")
	testutils.AssertEqualWithLabel(t, true, indexes[1].Unique(), "Index.Unique")
}

func TestAddIndexFails(t *testing.T) {
	tests := []struct {
		name     string
		add      func(tbl *schema.Table) error
		message  string
		category error
	}{
		{"without columns", func(tbl *schema.Table) error { return tbl.AddIndex() }, `failed to add index in table "order": invalid columns: an index needs at least one`, errs.ErrInvalid},
		{"unknown column", func(tbl *schema.Table) error { return tbl.AddUniqueIndex("missing") }, `failed to add index in table "order": column "missing" not found`, errs.ErrNotFound},
		{"same index twice", func(tbl *schema.Table) error { _ = tbl.AddIndex("number"); return tbl.AddIndex("number") }, `failed to add index in table "order": constraint name "IX_order_number" already exists`, errs.ErrAlreadyExists},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tbl := orderTable(t)
			err := tt.add(&tbl)
			testutils.AssertErrorMessage(t, tt.message, err, "Table.AddIndex")
			if !errors.Is(err, tt.category) {
				t.Errorf("error must wrap %v, got %v", tt.category, err)
			}
		})
	}
}

func TestTwoForeignKeysToTheSameTableNeedNaming(t *testing.T) {
	tbl := orderTable(t)
	_ = tbl.AddForeignKey([]string{"billing_address_id"}, "address", []string{"id"})
	err := tbl.AddForeignKey([]string{"shipping_address_id"}, "address", []string{"id"})
	testutils.AssertErrorMessage(t, `failed to add foreign key in table "order": constraint name "FK_order_address" already exists`, err, "Table.AddForeignKey")
	if !errors.Is(err, errs.ErrAlreadyExists) {
		t.Errorf("error must wrap errs.ErrAlreadyExists, got %v", err)
	}

	err = tbl.SetConstraintNaming(schema.ConstraintNaming{
		ForeignKey: func(table string, columns []string, toTable string) string {
			return fmt.Sprintf("fk_%s_%s", table, strings.Join(columns, "_"))
		},
	})
	if !testutils.AssertNilError(t, err, "Table.SetConstraintNaming") {
		return
	}
	if !testutils.AssertNilError(t, tbl.AddForeignKey([]string{"shipping_address_id"}, "address", []string{"id"}), "Table.AddForeignKey") {
		return
	}
	fks := tbl.ForeignKeys()
	testutils.AssertEqualWithLabel(t, "fk_order_billing_address_id", fks[0].Name(), "renamed ForeignKey.Name")
	testutils.AssertEqualWithLabel(t, "fk_order_shipping_address_id", fks[1].Name(), "ForeignKey.Name")
}

func TestSetConstraintNaming(t *testing.T) {
	tbl := orderTable(t)
	_ = tbl.SetPrimaryKey("id")
	_ = tbl.AddForeignKey([]string{"customer_id"}, "customer", []string{"id"})
	_ = tbl.AddUniqueConstraint("number")
	_ = tbl.AddIndex("customer_id")
	_ = tbl.AddUniqueIndex("billing_address_id")

	err := tbl.SetConstraintNaming(schema.ConstraintNaming{
		PrimaryKey: func(table string, _ []string) string { return table + "_pkey" },
		Unique:     func(table string, columns []string) string { return "orders_number_key" }, // exact name
		Index: func(table string, columns []string, unique bool) string {
			return fmt.Sprintf("%s_%s_idx_%t", table, strings.Join(columns, "_"), unique)
		},
	})
	if !testutils.AssertNilError(t, err, "Table.SetConstraintNaming") {
		return
	}
	pk := tbl.PrimaryKey()
	testutils.AssertEqualWithLabel(t, "order_pkey", pk.Name(), "PrimaryKey.Name")
	fks := tbl.ForeignKeys()
	testutils.AssertEqualWithLabel(t, "FK_order_customer", fks[0].Name(), "ForeignKey.Name keeps the default format")
	ucs := tbl.UniqueConstraints()
	testutils.AssertEqualWithLabel(t, "orders_number_key", ucs[0].Name(), "UniqueConstraint.Name")
	indexes := tbl.Indexes()
	testutils.AssertEqualWithLabel(t, "order_customer_id_idx_false", indexes[0].Name(), "Index.Name")
	testutils.AssertEqualWithLabel(t, "order_billing_address_id_idx_true", indexes[1].Name(), "Index.Name")

	// New constraints use the naming too.
	_ = tbl.AddIndex("shipping_address_id")
	indexes = tbl.Indexes()
	testutils.AssertEqualWithLabel(t, "order_shipping_address_id_idx_false", indexes[2].Name(), "Index.Name")
}

func TestSetConstraintNamingFailsOnDuplicateNames(t *testing.T) {
	tbl := orderTable(t)
	_ = tbl.AddIndex("customer_id")
	_ = tbl.AddIndex("number")

	err := tbl.SetConstraintNaming(schema.ConstraintNaming{
		Index: func(string, []string, bool) string { return "same" },
	})
	testutils.AssertErrorMessage(t, `failed to set constraint naming in table "order": constraint name "same" already exists`, err, "Table.SetConstraintNaming")
	indexes := tbl.Indexes()
	testutils.AssertEqualWithLabel(t, "IX_order_customer_id", indexes[0].Name(), "Index.Name is kept")
	testutils.AssertEqualWithLabel(t, "IX_order_number", indexes[1].Name(), "Index.Name is kept")

	_ = tbl.AddIndex("id")
	testutils.AssertEqualWithLabel(t, "IX_order_id", tbl.Indexes()[2].Name(), "the old naming is still in use")
}

func TestSetPrimaryKeyFailsWhenNameIsTaken(t *testing.T) {
	tbl := orderTable(t)
	_ = tbl.SetConstraintNaming(schema.ConstraintNaming{
		PrimaryKey: func(string, []string) string { return "IX_order_number" },
	})
	_ = tbl.AddIndex("number")
	err := tbl.SetPrimaryKey("id")
	testutils.AssertErrorMessage(t, `failed to set primary key in table "order": constraint name "IX_order_number" already exists`, err, "Table.SetPrimaryKey")

	err = tbl.AddUniqueConstraint("number")
	testutils.AssertNilError(t, err, "Table.AddUniqueConstraint")
	err = tbl.AddUniqueConstraint("number")
	testutils.AssertErrorMessage(t, `failed to add unique constraint in table "order": constraint name "UC_order_number" already exists`, err, "Table.AddUniqueConstraint")
}
