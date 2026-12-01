package ormshift

import (
	"database/sql"
	"fmt"
	"strings"
)

// SQLWriter accumulates SQL text and its named arguments. Values are never written into the
// text: each one becomes a placeholder @p1, @p2… in the order it is written, so the result can
// go through InteroperateSQLCommandWithNamedArgs. Builders create one per statement.
type SQLWriter struct {
	quote func(string) string
	text  strings.Builder
	args  []sql.NamedArg
}

// NewSQLWriter returns a writer that quotes identifiers with quote (SQLBuilder.QuoteIdentifier).
func NewSQLWriter(quote func(string) string) *SQLWriter {
	return &SQLWriter{quote: quote}
}

// WriteString writes raw SQL text.
func (w *SQLWriter) WriteString(s string) {
	w.text.WriteString(s)
}

// WriteIdentifier writes a quoted table or column name.
func (w *SQLWriter) WriteIdentifier(name string) {
	w.text.WriteString(w.quote(name))
}

// WriteIdentifiers writes quoted names separated by ",".
func (w *SQLWriter) WriteIdentifiers(names []string) {
	for i, name := range names {
		if i > 0 {
			w.text.WriteString(",")
		}
		w.WriteIdentifier(name)
	}
}

// WriteValue writes a placeholder for value and keeps the value as an argument.
func (w *SQLWriter) WriteValue(value any) {
	name := fmt.Sprintf("p%d", len(w.args)+1)
	w.args = append(w.args, sql.Named(name, value))
	w.text.WriteString("@" + name)
}

// WriteCondition writes a condition built with Eq, In, And, Or…
func (w *SQLWriter) WriteCondition(condition Condition) {
	condition.writeSQL(w)
}

// WriteSetValue writes the right side of "column = …" in an UPDATE: a placeholder for a plain
// value, or the SQL of an Increment or Raw value.
func (w *SQLWriter) WriteSetValue(column string, value any) {
	if expr, ok := value.(setExpression); ok {
		expr.writeSet(w, column)
		return
	}
	w.WriteValue(value)
}

// WriteOrderBy writes " order by …" when there is at least one column.
func (w *SQLWriter) WriteOrderBy(orderBy []OrderBy) {
	for i, o := range orderBy {
		if i == 0 {
			w.text.WriteString(" order by ")
		} else {
			w.text.WriteString(", ")
		}
		w.WriteIdentifier(o.column)
		if o.descending {
			w.text.WriteString(" desc")
		}
	}
}

// String returns the SQL written so far.
func (w *SQLWriter) String() string {
	return w.text.String()
}

// Args returns the named arguments written so far, in placeholder order.
func (w *SQLWriter) Args() []sql.NamedArg {
	return w.args
}
