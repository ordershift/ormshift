package schema

import (
	"fmt"

	"github.com/ordershift/ormshift/v2/errs"
)

type ColumnType int

// Column types. New types are only appended, so the values of the existing ones never change.
const (
	_ ColumnType = iota
	Integer
	Varchar
	Monetary
	DateTime
	Decimal
	Boolean
	Binary
	DateTimeOffSet
	Date // date without time of day or time zone
)

// MaxDecimalPrecision is the largest Precision accepted for a Decimal column, the limit of SQL Server.
const MaxDecimalPrecision = 38

type NewColumnParams struct {
	Name          string
	Type          ColumnType
	Size          uint // Varchar only: maximum length. 0 means no limit.
	Precision     uint // Decimal only: total number of digits (1 to MaxDecimalPrecision). 0 means a floating-point column.
	Scale         uint // Decimal only: digits after the decimal point (0 to Precision).
	NotNull       bool
	AutoIncrement bool
	Default       string // SQL expression for DEFAULT (e.g. "0", "'hello'", "now()"). Empty means no default.
	Check         string // SQL expression for CHECK (e.g. "price >= 0"). Empty means no check.
}

type Column struct {
	name          string
	columnType    ColumnType
	size          uint
	precision     uint
	scale         uint
	notNull       bool
	autoIncrement bool
	defaultExpr   string
	checkExpr     string
}

func NewColumn(params NewColumnParams) Column {
	return Column{
		name:          params.Name,
		columnType:    params.Type,
		size:          params.Size,
		precision:     params.Precision,
		scale:         params.Scale,
		notNull:       params.NotNull,
		autoIncrement: params.AutoIncrement,
		defaultExpr:   params.Default,
		checkExpr:     params.Check,
	}
}

func (c *Column) Name() string {
	return c.name
}

func (c *Column) Type() ColumnType {
	return c.columnType
}

func (c *Column) Size() uint {
	return c.size
}

// Precision is the total number of digits of a Decimal column; 0 means a floating-point column.
func (c *Column) Precision() uint {
	return c.precision
}

// Scale is the number of digits after the decimal point of a Decimal column with Precision.
func (c *Column) Scale() uint {
	return c.scale
}

func (c *Column) NotNull() bool {
	return c.notNull
}

func (c *Column) AutoIncrement() bool {
	return c.autoIncrement
}

func (c *Column) Default() string {
	return c.defaultExpr
}

func (c *Column) Check() string {
	return c.checkExpr
}

// validate checks the parameters that only make sense together: Precision and Scale belong to
// Decimal, Scale needs a Precision and cannot exceed it, and Precision has a portable maximum.
func (c *Column) validate() error {
	if c.columnType != Decimal && (c.precision > 0 || c.scale > 0) {
		return errs.Invalid("precision and scale: only Decimal columns have them")
	}
	if c.precision > MaxDecimalPrecision {
		return errs.Invalid(fmt.Sprintf("precision: %d is greater than %d", c.precision, MaxDecimalPrecision))
	}
	if c.scale > c.precision {
		return errs.Invalid(fmt.Sprintf("scale: %d is greater than the precision %d", c.scale, c.precision))
	}
	return nil
}
