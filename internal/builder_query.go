package internal

import (
	"fmt"

	"github.com/ordershift/ormshift/v2"
)

// LimitOffsetFunc writes the limit and offset of a select. hasOrderBy tells whether the select
// already has an "order by". A zero limit means no limit and a zero offset, no offset.
type LimitOffsetFunc func(w *ormshift.SQLWriter, hasOrderBy bool, limit, offset uint)

// DefaultLimitOffset writes " limit n" and " offset m" (PostgreSQL).
func DefaultLimitOffset(w *ormshift.SQLWriter, _ bool, limit, offset uint) {
	if limit > 0 {
		w.WriteString(fmt.Sprintf(" limit %d", limit))
	}
	if offset > 0 {
		w.WriteString(fmt.Sprintf(" offset %d", offset))
	}
}

func (sb *genericSQLBuilder) newWriter() *ormshift.SQLWriter {
	return ormshift.NewSQLWriter(sb.QuoteIdentifier)
}

func (sb *genericSQLBuilder) result(w *ormshift.SQLWriter) (string, []any) {
	return sb.InteroperateSQLCommandWithNamedArgs(w.String(), w.Args()...)
}

func (sb *genericSQLBuilder) SelectWith(params ormshift.SelectParams) (string, []any) {
	w := sb.newWriter()
	w.WriteString("select ")
	if len(params.Columns) == 0 {
		w.WriteString("*")
	} else {
		w.WriteIdentifiers(params.Columns)
	}
	w.WriteString(" from ")
	w.WriteIdentifier(params.Table)
	writeWhere(w, params.Where)
	w.WriteOrderBy(params.OrderBy)
	if params.Limit > 0 || params.Offset > 0 {
		limitOffset := sb.LimitOffsetFunc
		if limitOffset == nil {
			limitOffset = DefaultLimitOffset
		}
		limitOffset(w, len(params.OrderBy) > 0, params.Limit, params.Offset)
	}
	return sb.result(w)
}

func (sb *genericSQLBuilder) InsertWith(params ormshift.InsertParams) (string, []any) {
	w := sb.newWriter()
	w.WriteString("insert into ")
	w.WriteIdentifier(params.Table)
	columns := params.Values.ToColumns()
	if len(columns) > 0 {
		w.WriteString(" (")
		w.WriteIdentifiers(columns)
		w.WriteString(")")
	}
	sb.writeOutput(w, "inserted", params.Returning)
	if len(columns) == 0 {
		w.WriteString(" default values")
	} else {
		writeValues(w, params.Values, columns)
	}
	sb.writeReturning(w, params.Returning)
	return sb.result(w)
}

func (sb *genericSQLBuilder) UpdateWith(params ormshift.UpdateParams) (string, []any) {
	w := sb.newWriter()
	w.WriteString("update ")
	w.WriteIdentifier(params.Table)
	w.WriteString(" set ")
	for i, column := range params.Set.ToColumns() {
		if i > 0 {
			w.WriteString(", ")
		}
		w.WriteIdentifier(column)
		w.WriteString(" = ")
		w.WriteSetValue(column, params.Set[column])
	}
	sb.writeOutput(w, "inserted", params.Returning)
	writeWhere(w, params.Where)
	sb.writeReturning(w, params.Returning)
	return sb.result(w)
}

func (sb *genericSQLBuilder) DeleteWith(params ormshift.DeleteParams) (string, []any) {
	w := sb.newWriter()
	w.WriteString("delete from ")
	w.WriteIdentifier(params.Table)
	sb.writeOutput(w, "deleted", params.Returning)
	writeWhere(w, params.Where)
	sb.writeReturning(w, params.Returning)
	return sb.result(w)
}

// UpsertWith writes "insert … on conflict (…) do update set c = excluded.c" (PostgreSQL, SQLite),
// or "do nothing" when there is nothing to update.
func (sb *genericSQLBuilder) UpsertWith(params ormshift.UpsertParams) (string, []any) {
	w := sb.newWriter()
	columns := params.Values.ToColumns()
	w.WriteString("insert into ")
	w.WriteIdentifier(params.Table)
	w.WriteString(" (")
	w.WriteIdentifiers(columns)
	w.WriteString(")")
	writeValues(w, params.Values, columns)
	w.WriteString(" on conflict (")
	w.WriteIdentifiers(params.ConflictColumns)
	w.WriteString(")")
	update := UpsertUpdateColumns(params)
	if len(update) == 0 {
		w.WriteString(" do nothing")
	} else {
		w.WriteString(" do update set ")
		for i, column := range update {
			if i > 0 {
				w.WriteString(", ")
			}
			w.WriteIdentifier(column)
			w.WriteString(" = excluded.")
			w.WriteIdentifier(column)
		}
	}
	sb.writeReturning(w, params.Returning)
	return sb.result(w)
}

// UpsertUpdateColumns returns the columns an upsert updates: UpdateColumns when it is not nil,
// otherwise every column of Values that is not a conflict column, sorted by name.
func UpsertUpdateColumns(params ormshift.UpsertParams) []string {
	if params.UpdateColumns != nil {
		return params.UpdateColumns
	}
	conflict := map[string]bool{}
	for _, column := range params.ConflictColumns {
		conflict[column] = true
	}
	var update []string
	for _, column := range params.Values.ToColumns() {
		if !conflict[column] {
			update = append(update, column)
		}
	}
	return update
}

func writeWhere(w *ormshift.SQLWriter, where ormshift.Condition) {
	if where == nil {
		return
	}
	w.WriteString(" where ")
	w.WriteCondition(where)
}

func writeValues(w *ormshift.SQLWriter, values ormshift.ColumnsValues, columns []string) {
	w.WriteString(" values (")
	for i, column := range columns {
		if i > 0 {
			w.WriteString(",")
		}
		w.WriteValue(values[column])
	}
	w.WriteString(")")
}

// WriteOutput writes " output inserted.[a],inserted.[b]" (SQL Server) for the returned columns.
func WriteOutput(w *ormshift.SQLWriter, prefix string, columns []string) {
	for i, column := range columns {
		if i == 0 {
			w.WriteString(" output ")
		} else {
			w.WriteString(",")
		}
		w.WriteString(prefix + ".")
		w.WriteIdentifier(column)
	}
}

func (sb *genericSQLBuilder) writeOutput(w *ormshift.SQLWriter, prefix string, columns []string) {
	if sb.outputClause {
		WriteOutput(w, prefix, columns)
	}
}

func (sb *genericSQLBuilder) writeReturning(w *ormshift.SQLWriter, columns []string) {
	if sb.outputClause || len(columns) == 0 {
		return
	}
	w.WriteString(" returning ")
	w.WriteIdentifiers(columns)
}
