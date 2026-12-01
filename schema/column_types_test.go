package schema_test

import (
	"errors"
	"testing"

	"github.com/ordershift/ormshift/v2/errs"
	"github.com/ordershift/ormshift/v2/internal/testutils"
	"github.com/ordershift/ormshift/v2/schema"
)

func TestDecimalPrecisionAndScale(t *testing.T) {
	column := schema.NewColumn(schema.NewColumnParams{Name: "rate", Type: schema.Decimal, Precision: 15, Scale: 4})
	testutils.AssertEqualWithLabel(t, uint(15), column.Precision(), "Column.Precision")
	testutils.AssertEqualWithLabel(t, uint(4), column.Scale(), "Column.Scale")
}

func TestAddColumnsValidatesPrecisionAndScale(t *testing.T) {
	tests := []struct {
		name    string
		params  schema.NewColumnParams
		wantErr string
	}{
		{"decimal with precision and scale", schema.NewColumnParams{Name: "c", Type: schema.Decimal, Precision: 15, Scale: 4}, ""},
		{"decimal with maximum precision", schema.NewColumnParams{Name: "c", Type: schema.Decimal, Precision: schema.MaxDecimalPrecision, Scale: schema.MaxDecimalPrecision}, ""},
		{"decimal without precision is floating point", schema.NewColumnParams{Name: "c", Type: schema.Decimal}, ""},
		{"precision on another type", schema.NewColumnParams{Name: "c", Type: schema.Integer, Precision: 10}, `failed to add column "c" in table "t": invalid precision and scale: only Decimal columns have them`},
		{"scale on another type", schema.NewColumnParams{Name: "c", Type: schema.Monetary, Scale: 2}, `failed to add column "c" in table "t": invalid precision and scale: only Decimal columns have them`},
		{"precision above the maximum", schema.NewColumnParams{Name: "c", Type: schema.Decimal, Precision: 39}, `failed to add column "c" in table "t": invalid precision: 39 is greater than 38`},
		{"scale greater than precision", schema.NewColumnParams{Name: "c", Type: schema.Decimal, Precision: 4, Scale: 5}, `failed to add column "c" in table "t": invalid scale: 5 is greater than the precision 4`},
		{"scale without precision", schema.NewColumnParams{Name: "c", Type: schema.Decimal, Scale: 2}, `failed to add column "c" in table "t": invalid scale: 2 is greater than the precision 0`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tbl := schema.NewTable("t")
			err := tbl.AddColumns(tt.params)
			if tt.wantErr == "" {
				testutils.AssertNilError(t, err, "Table.AddColumns")
				return
			}
			testutils.AssertErrorMessage(t, tt.wantErr, err, "Table.AddColumns")
			if !errors.Is(err, errs.ErrInvalid) {
				t.Errorf("error must wrap errs.ErrInvalid, got %v", err)
			}
			testutils.AssertEqualWithLabel(t, 0, len(tbl.Columns()), "len(Table.Columns)")
		})
	}
}
