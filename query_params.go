package ormshift

// OrderBy is one column of an "order by". Build it with Asc or Desc.
type OrderBy struct {
	column     string
	descending bool
}

// Asc orders by column, ascending.
func Asc(column string) OrderBy { return OrderBy{column: column} }

// Desc orders by column, descending.
func Desc(column string) OrderBy { return OrderBy{column: column, descending: true} }

// SelectParams describes a select for SQLBuilder.SelectWith.
type SelectParams struct {
	Table   string
	Columns []string  // empty: all columns (*)
	Where   Condition // nil: every row
	OrderBy []OrderBy
	Limit   uint // 0: no limit
	Offset  uint // rows to skip, any number (not only whole pages)
}

// InsertParams describes an insert for SQLBuilder.InsertWith.
type InsertParams struct {
	Table     string
	Values    ColumnsValues
	Returning []string // columns of the inserted row to return; read them with Query or QueryRow
}

// UpdateParams describes an update for SQLBuilder.UpdateWith.
type UpdateParams struct {
	Table string
	// Set maps each column to its new value: a plain value, Increment(by) or Raw(sql).
	Set       ColumnsValues
	Where     Condition // nil: every row
	Returning []string  // columns of the updated rows to return
}

// DeleteParams describes a delete for SQLBuilder.DeleteWith.
type DeleteParams struct {
	Table     string
	Where     Condition // nil: every row
	Returning []string  // columns of the deleted rows to return
}

// UpsertParams describes an insert that updates the existing row instead when the conflict
// columns already exist (SQLBuilder.UpsertWith).
type UpsertParams struct {
	Table  string
	Values ColumnsValues
	// ConflictColumns identify the row: a primary key or unique constraint of the table.
	ConflictColumns []string
	// UpdateColumns are updated with the new values when the row exists. nil: every column of
	// Values except the conflict columns. Empty (non-nil): keep the existing row as it is.
	UpdateColumns []string
	Returning     []string
}

// setExpression is a value of UpdateParams.Set that is SQL instead of a parameter.
type setExpression interface {
	writeSet(w *SQLWriter, column string)
}

type increment struct {
	by any
}

func (i increment) writeSet(w *SQLWriter, column string) {
	w.WriteIdentifier(column)
	w.WriteString(" + ")
	w.WriteValue(i.by)
}

// Increment, as a value of UpdateParams.Set, sets the column to "column + by", e.g. a counter.
// Increment(0) leaves the value as it is and still locks the row.
func Increment(by any) any { return increment{by: by} }

type raw struct {
	sql string
}

func (r raw) writeSet(w *SQLWriter, _ string) {
	w.WriteString(r.sql)
}

// Raw, as a value of UpdateParams.Set, writes sqlText as the new value, without parameters
// (e.g. "CURRENT_TIMESTAMP"). Quote any identifier in it with SQLBuilder.QuoteIdentifier.
func Raw(sqlText string) any { return raw{sql: sqlText} }
