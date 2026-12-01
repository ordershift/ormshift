package schema

import (
	"fmt"
	"strings"
)

// ConstraintNaming builds the names of the constraints and indexes of a table. A nil function
// uses the default format of DefaultConstraintNaming. To give a constraint an exact name, return
// it from the function, e.g. by switching on the columns.
type ConstraintNaming struct {
	PrimaryKey func(table string, columns []string) string
	ForeignKey func(table string, columns []string, toTable string) string
	Unique     func(table string, columns []string) string
	Index      func(table string, columns []string, unique bool) string
}

// DefaultConstraintNaming returns the default formats: PK_<table>, FK_<table>_<toTable>,
// UC_<table>_<col1>_<col2>…, IX_<table>_<col1>… and UX_<table>_<col1>… (unique index).
func DefaultConstraintNaming() ConstraintNaming {
	return ConstraintNaming{
		PrimaryKey: func(table string, _ []string) string {
			return fmt.Sprintf("PK_%s", table)
		},
		ForeignKey: func(table string, _ []string, toTable string) string {
			return fmt.Sprintf("FK_%s_%s", table, toTable)
		},
		Unique: func(table string, columns []string) string {
			return fmt.Sprintf("UC_%s_%s", table, strings.Join(columns, "_"))
		},
		Index: func(table string, columns []string, unique bool) string {
			prefix := "IX"
			if unique {
				prefix = "UX"
			}
			return fmt.Sprintf("%s_%s_%s", prefix, table, strings.Join(columns, "_"))
		},
	}
}

// withDefaults fills the nil functions with the default ones.
func (n ConstraintNaming) withDefaults() ConstraintNaming {
	d := DefaultConstraintNaming()
	if n.PrimaryKey == nil {
		n.PrimaryKey = d.PrimaryKey
	}
	if n.ForeignKey == nil {
		n.ForeignKey = d.ForeignKey
	}
	if n.Unique == nil {
		n.Unique = d.Unique
	}
	if n.Index == nil {
		n.Index = d.Index
	}
	return n
}
