package schema_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/ordershift/ormshift/v2/errs"
	"github.com/ordershift/ormshift/v2/internal/testutils"
	"github.com/ordershift/ormshift/v2/schema"
)

func TestAddColumnFailsWhenAlreadyExists(t *testing.T) {
	productAttributeTable := testutils.FakeProductAttributeTable(t)
	err := productAttributeTable.AddColumns(schema.NewColumnParams{
		Name: "value",
		Type: schema.Integer,
	})
	if !testutils.AssertNotNilError(t, err, "Table.AddColumns") {
		return
	}
	testutils.AssertErrorMessage(t, fmt.Sprintf("failed to add column %q in table %q: column already exists", "value", "product_attribute"), err, "Table.AddColumns")
}

func TestPrimaryKeyFailsWhenAlreadySet(t *testing.T) {
	tbl := schema.NewTable("t")
	_ = tbl.AddColumns(schema.NewColumnParams{Name: "id", Type: schema.Integer})
	_ = tbl.SetPrimaryKey("id")
	err := tbl.SetPrimaryKey("id")
	if !testutils.AssertNotNilError(t, err, "Table.SetPrimaryKey when already set") {
		return
	}
	testutils.AssertErrorMessage(t, "failed to set primary key in table \"t\": primary key already exists", err, "Table.PrimaryKey")
}

func TestPrimaryKeyFailsWhenColumnDoesNotExist(t *testing.T) {
	tbl := schema.NewTable("t")
	_ = tbl.AddColumns(schema.NewColumnParams{Name: "id", Type: schema.Integer})
	err := tbl.SetPrimaryKey("missing")
	if !testutils.AssertNotNilError(t, err, "Table.SetPrimaryKey when column missing") {
		return
	}
	testutils.AssertErrorMessage(t, "failed to set primary key in table \"t\": column \"missing\" not found", err, "Table.PrimaryKey")
}

func TestAddForeignKeyFailsWhenColumnDoesNotExist(t *testing.T) {
	tbl := schema.NewTable("t")
	_ = tbl.AddColumns(schema.NewColumnParams{Name: "id", Type: schema.Integer})
	err := tbl.AddForeignKey([]string{"ref_id"}, "other", []string{"id"})
	if !testutils.AssertNotNilError(t, err, "Table.AddForeignKey when column missing") {
		return
	}
	testutils.AssertErrorMessage(t, "failed to add foreign key in table \"t\": column \"ref_id\" not found", err, "Table.AddForeignKey")
}

func TestAddUniqueConstraintFailsWhenColumnDoesNotExist(t *testing.T) {
	tbl := schema.NewTable("t")
	_ = tbl.AddColumns(schema.NewColumnParams{Name: "id", Type: schema.Integer})
	err := tbl.AddUniqueConstraint("missing")
	if !testutils.AssertNotNilError(t, err, "Table.AddUniqueConstraint when column missing") {
		return
	}
	testutils.AssertErrorMessage(t, "failed to add unique constraint in table \"t\": column \"missing\" not found", err, "Table.AddUniqueConstraint")
}

func TestAddUniqueConstraintAndUCs(t *testing.T) {
	tbl := schema.NewTable("user")
	err := tbl.AddColumns(
		schema.NewColumnParams{Name: "id", Type: schema.Integer},
		schema.NewColumnParams{Name: "email", Type: schema.Varchar, Size: 80},
	)
	if !testutils.AssertNilError(t, err, "Table.AddColumns") {
		return
	}
	err = tbl.AddUniqueConstraint("email")
	if !testutils.AssertNilError(t, err, "Table.AddUniqueConstraint") {
		return
	}
	ucs := tbl.UniqueConstraints()
	if len(ucs) != 1 {
		t.Fatalf("expected 1 unique constraint, got %d", len(ucs))
	}
	uc := &ucs[0]
	testutils.AssertEqualWithLabel(t, "UC_user_email", uc.Name(), "UniqueConstraint.Name")
	testutils.AssertEqualWithLabel(t, 1, len(uc.Columns()), "UniqueConstraint.Columns length")
	testutils.AssertEqualWithLabel(t, "email", uc.Columns()[0], "UniqueConstraint.Columns[0]")
}

func TestTableErrorsWrapCategories(t *testing.T) {
	tbl := schema.NewTable("t")
	_ = tbl.AddColumns(schema.NewColumnParams{Name: "id", Type: schema.Integer})
	_ = tbl.SetPrimaryKey("id")

	tests := []struct {
		name     string
		err      error
		category error
	}{
		{"primary key already set", tbl.SetPrimaryKey("id"), errs.ErrAlreadyExists},
		{"foreign key column missing", tbl.AddForeignKey([]string{"x"}, "o", []string{"id"}), errs.ErrNotFound},
		{"unique constraint column missing", tbl.AddUniqueConstraint("x"), errs.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !errors.Is(tt.err, errs.ErrFailedTo) || !errors.Is(tt.err, tt.category) {
				t.Errorf("error %v must wrap errs.ErrFailedTo and %v", tt.err, tt.category)
			}
		})
	}
}
