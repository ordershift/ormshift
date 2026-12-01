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
	indexes []Index

	constraintNaming *ConstraintNaming // nil: DefaultConstraintNaming
}

func NewTable(name string) Table {
	return Table{
		name:    name,
		columns: []Column{},
		pk:      nil,
		fks:     []ForeignKey{},
		ucs:     []UniqueConstraint{},
		indexes: []Index{},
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
	pk := PrimaryKey{name: t.naming().PrimaryKey(t.name, columns), columns: columns}
	if err := t.checkNameIsFree(pk.name); err != nil {
		return t.failedTo("set primary key", err)
	}
	t.pk = &pk
	return nil
}

func (t *Table) AddForeignKey(fromColumns []string, toTable string, toColumns []string) error {
	if err := t.checkColumnsExist(fromColumns); err != nil {
		return t.failedTo("add foreign key", err)
	}
	fk := ForeignKey{name: t.naming().ForeignKey(t.name, fromColumns, toTable), fromColumns: fromColumns, toTable: toTable, toColumns: toColumns}
	if err := t.checkNameIsFree(fk.name); err != nil {
		return t.failedTo("add foreign key", err)
	}
	t.fks = append(t.fks, fk)
	return nil
}

func (t *Table) AddUniqueConstraint(columns ...string) error {
	if err := t.checkColumnsExist(columns); err != nil {
		return t.failedTo("add unique constraint", err)
	}
	uc := UniqueConstraint{name: t.naming().Unique(t.name, columns), columns: columns}
	if err := t.checkNameIsFree(uc.name); err != nil {
		return t.failedTo("add unique constraint", err)
	}
	t.ucs = append(t.ucs, uc)
	return nil
}

// AddIndex adds an index on the columns, in order. Indexes are created apart from the table,
// with SQLBuilder.CreateIndex.
func (t *Table) AddIndex(columns ...string) error {
	return t.addIndex(columns, false)
}

// AddUniqueIndex adds an index that rejects duplicate values of the columns.
func (t *Table) AddUniqueIndex(columns ...string) error {
	return t.addIndex(columns, true)
}

func (t *Table) addIndex(columns []string, unique bool) error {
	if len(columns) == 0 {
		return t.failedTo("add index", errs.Invalid("columns: an index needs at least one"))
	}
	if err := t.checkColumnsExist(columns); err != nil {
		return t.failedTo("add index", err)
	}
	ix := Index{name: t.naming().Index(t.name, columns, unique), columns: columns, unique: unique}
	if err := t.checkNameIsFree(ix.name); err != nil {
		return t.failedTo("add index", err)
	}
	t.indexes = append(t.indexes, ix)
	return nil
}

func (t *Table) Indexes() []Index {
	return t.indexes
}

// SetConstraintNaming changes how the constraints and indexes of the table are named, including
// the ones already added. Nil functions keep the default format. It fails, and keeps the
// current names, when two constraints or indexes would get the same name.
func (t *Table) SetConstraintNaming(naming ConstraintNaming) error {
	renamed := *t
	renamed.constraintNaming = &naming
	n := renamed.naming()
	if renamed.pk != nil {
		pk := *renamed.pk
		pk.name = n.PrimaryKey(t.name, pk.columns)
		renamed.pk = &pk
	}
	renamed.fks = make([]ForeignKey, len(t.fks))
	for i, fk := range t.fks {
		fk.name = n.ForeignKey(t.name, fk.fromColumns, fk.toTable)
		renamed.fks[i] = fk
	}
	renamed.ucs = make([]UniqueConstraint, len(t.ucs))
	for i, uc := range t.ucs {
		uc.name = n.Unique(t.name, uc.columns)
		renamed.ucs[i] = uc
	}
	renamed.indexes = make([]Index, len(t.indexes))
	for i, ix := range t.indexes {
		ix.name = n.Index(t.name, ix.columns, ix.unique)
		renamed.indexes[i] = ix
	}
	names := renamed.names()
	for i, name := range names {
		if slices.ContainsFunc(names[:i], func(other string) bool { return strings.EqualFold(name, other) }) {
			return t.failedTo("set constraint naming", errs.AlreadyExists(fmt.Sprintf("constraint name %q", name)))
		}
	}
	*t = renamed
	return nil
}

func (t *Table) naming() ConstraintNaming {
	if t.constraintNaming == nil {
		return DefaultConstraintNaming()
	}
	return t.constraintNaming.withDefaults()
}

// names returns the names of every constraint and index of the table.
func (t *Table) names() []string {
	var names []string
	if t.pk != nil {
		names = append(names, t.pk.name)
	}
	for _, fk := range t.fks {
		names = append(names, fk.name)
	}
	for _, uc := range t.ucs {
		names = append(names, uc.name)
	}
	for _, ix := range t.indexes {
		names = append(names, ix.name)
	}
	return names
}

// checkNameIsFree returns an ErrAlreadyExists error when a constraint or index of the table
// already has the name (case-insensitive). Two foreign keys to the same table, for example,
// need a ConstraintNaming that tells them apart.
func (t *Table) checkNameIsFree(name string) error {
	if slices.ContainsFunc(t.names(), func(other string) bool { return strings.EqualFold(name, other) }) {
		return errs.AlreadyExists(fmt.Sprintf("constraint name %q", name))
	}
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
