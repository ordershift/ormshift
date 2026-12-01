package schema

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ordershift/ormshift/v2/errs"
)

type Table struct {
	name    string
	columns []Column
	pk      *PrimaryKey
	fks     []ForeignKey
	ucs     []UniqueConstraint
}

func NewTable(name string) Table {
	return Table{
		name:    name,
		columns: []Column{},
		pk:      nil,
		fks:     []ForeignKey{},
		ucs:     []UniqueConstraint{},
	}
}

func (t *Table) Name() string {
	return t.name
}

func (t *Table) Columns() []Column {
	return t.columns
}

func (t *Table) PrimaryKey() *PrimaryKey {
	return t.pk
}

func (t *Table) ForeignKeys() []ForeignKey {
	return t.fks
}

func (t *Table) UniqueConstraints() []UniqueConstraint {
	return t.ucs
}

func (t *Table) AddColumns(params ...NewColumnParams) error {
	for _, colParams := range params {
		column := NewColumn(colParams)
		if err := column.validate(); err != nil {
			return failedToAddColumnInTable(*t, column, err)
		}
		exists := slices.ContainsFunc(t.columns, func(c Column) bool {
			return strings.EqualFold(column.Name(), c.Name())
		})
		if exists {
			return failedToAddColumnInTable(*t, column, errs.AlreadyExists("column"))
		}
		t.columns = append(t.columns, column)
	}
	return nil
}

func failedToAddColumnInTable(table Table, column Column, err error) error {
	msg := fmt.Sprintf("add column %q in table %q", column.Name(), table.Name())
	return errs.FailedTo(msg, err)
}

func (t *Table) SetPrimaryKey(columns ...string) error {
	if t.pk != nil {
		return t.failedTo("set primary key", errs.AlreadyExists("primary key"))
	}
	if err := t.checkColumnsExist(columns); err != nil {
		return t.failedTo("set primary key", err)
	}
	pk := newPrimaryKey(t.Name(), columns)
	t.pk = &pk
	return nil
}

func (t *Table) AddForeignKey(fromColumns []string, toTable string, toColumns []string) error {
	if err := t.checkColumnsExist(fromColumns); err != nil {
		return t.failedTo("add foreign key", err)
	}
	fk := newForeignKey(t.Name(), fromColumns, toTable, toColumns)
	t.fks = append(t.fks, fk)
	return nil
}

func (t *Table) AddUniqueConstraint(columns ...string) error {
	if err := t.checkColumnsExist(columns); err != nil {
		return t.failedTo("add unique constraint", err)
	}
	uc := newUniqueConstraint(t.Name(), columns)
	t.ucs = append(t.ucs, uc)
	return nil
}

// failedTo wraps err with the action and the table name: `failed to <action> in table "t": <err>`.
func (t *Table) failedTo(action string, err error) error {
	return errs.FailedTo(fmt.Sprintf("%s in table %q", action, t.Name()), err)
}

// checkColumnsExist returns an ErrNotFound error for the first column the table does not have.
func (t *Table) checkColumnsExist(columns []string) error {
	for _, col := range columns {
		exists := slices.ContainsFunc(t.columns, func(c Column) bool {
			return strings.EqualFold(col, c.Name())
		})
		if !exists {
			return errs.NotFound(fmt.Sprintf("column %q", col))
		}
	}
	return nil
}
