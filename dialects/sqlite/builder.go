package sqlite

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/internal"
	"github.com/ordershift/ormshift/v2/schema"
)

type sqliteBuilder struct {
	generic ormshift.SQLBuilder
}

func newSQLiteBuilder() ormshift.SQLBuilder {
	sb := sqliteBuilder{}
	sb.generic = internal.NewGenericSQLBuilder(sb.columnDefinition, nil, nil, internal.WithLimitOffset(limitOffset))
	return &sb
}

func (sb *sqliteBuilder) CreateTable(table schema.Table) string {
	useInlinePK, pkColName := sb.useInlineSingleIntegerAutoIncrementPK(table)
	parts := sb.buildCreateTableColumnParts(table, useInlinePK, pkColName)
	parts = sb.appendPKConstraintPart(parts, table, useInlinePK)
	parts = sb.appendFKConstraintParts(parts, table)
	parts = sb.appendUCConstraintParts(parts, table)
	return fmt.Sprintf("CREATE TABLE %s (%s);", sb.QuoteIdentifier(table.Name()), strings.Join(parts, ","))
}

// useInlineSingleIntegerAutoIncrementPK finds the column that becomes "INTEGER PRIMARY KEY AUTOINCREMENT",
// the only form of auto-increment SQLite accepts: the first auto-increment Integer column that is part
// of the primary key or, when the table has no primary key, the first one of the table.
// With a composite primary key, the table-level PRIMARY KEY constraint is then left out: the
// auto-increment column alone is already unique, so the composite key stays unique too (issue #23).
func (sb *sqliteBuilder) useInlineSingleIntegerAutoIncrementPK(table schema.Table) (bool, string) {
	pk := table.PrimaryKey()
	for _, col := range table.Columns() {
		if col.Type() != schema.Integer || !col.AutoIncrement() {
			continue
		}
		if pk == nil || slices.ContainsFunc(pk.Columns(), func(c string) bool { return strings.EqualFold(c, col.Name()) }) {
			return true, col.Name()
		}
	}
	return false, ""
}

func (sb *sqliteBuilder) buildCreateTableColumnParts(table schema.Table, useInlinePK bool, pkColName string) []string {
	var parts []string
	for _, column := range table.Columns() {
		if useInlinePK && strings.EqualFold(column.Name(), pkColName) {
			parts = append(parts, fmt.Sprintf("%s INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT", sb.QuoteIdentifier(column.Name())))
		} else {
			parts = append(parts, sb.columnDefinition(column))
		}
	}
	return parts
}

func (sb *sqliteBuilder) appendPKConstraintPart(parts []string, table schema.Table, useInlinePK bool) []string {
	pk := table.PrimaryKey()
	if pk == nil || useInlinePK {
		return parts
	}
	return append(parts, fmt.Sprintf("CONSTRAINT %s PRIMARY KEY (%s)", sb.QuoteIdentifier(pk.Name()), sb.quotedColumnList(pk.Columns())))
}

func (sb *sqliteBuilder) appendFKConstraintParts(parts []string, table schema.Table) []string {
	for _, fk := range table.ForeignKeys() {
		parts = append(parts, fmt.Sprintf("CONSTRAINT %s FOREIGN KEY (%s) REFERENCES %s (%s)",
			sb.QuoteIdentifier(fk.Name()), sb.quotedColumnList(fk.FromColumns()), sb.QuoteIdentifier(fk.ToTable()), sb.quotedColumnList(fk.ToColumns())))
	}
	return parts
}

func (sb *sqliteBuilder) appendUCConstraintParts(parts []string, table schema.Table) []string {
	for _, uc := range table.UniqueConstraints() {
		parts = append(parts, fmt.Sprintf("CONSTRAINT %s UNIQUE (%s)", sb.QuoteIdentifier(uc.Name()), sb.quotedColumnList(uc.Columns())))
	}
	return parts
}

func (sb *sqliteBuilder) quotedColumnList(cols []string) string {
	parts := make([]string, len(cols))
	for i, col := range cols {
		parts[i] = sb.QuoteIdentifier(col)
	}
	return strings.Join(parts, ",")
}

func (sb *sqliteBuilder) DropTable(table string) string {
	return sb.generic.DropTable(table)
}

func (sb *sqliteBuilder) AlterTableAddColumn(table string, column schema.Column) string {
	return sb.generic.AlterTableAddColumn(table, column)
}

func (sb *sqliteBuilder) AlterTableDropColumn(table, column string) string {
	return sb.generic.AlterTableDropColumn(table, column)
}

func (sb *sqliteBuilder) CreateIndex(table string, index schema.Index) string {
	return sb.generic.CreateIndex(table, index)
}

func (sb *sqliteBuilder) DropIndex(table, index string) string {
	return sb.generic.DropIndex(table, index)
}

func (sb *sqliteBuilder) ColumnTypeAsString(columnType schema.ColumnType) string {
	switch columnType {
	case schema.Varchar:
		return "TEXT"
	case schema.Boolean:
		return "INTEGER"
	case schema.Integer:
		return "INTEGER"
	case schema.DateTime:
		return "DATETIME"
	case schema.Monetary:
		return "REAL"
	case schema.Decimal:
		return "REAL"
	case schema.Binary:
		return "BLOB"
	case schema.DateTimeOffSet:
		return "DATETIME"
	case schema.Date:
		return "DATE"
	default:
		return "TEXT"
	}
}

func (sb *sqliteBuilder) columnDefinition(column schema.Column) string {
	columnType := sb.ColumnTypeAsString(column.Type())
	if column.Type() == schema.Decimal && column.Precision() > 0 {
		// SQLite keeps NUMERIC affinity: values are stored as INTEGER or REAL, exact up to about 15 digits.
		columnType = fmt.Sprintf("NUMERIC(%d,%d)", column.Precision(), column.Scale())
	}
	columnDef := fmt.Sprintf("%s %s", sb.QuoteIdentifier(column.Name()), columnType)
	if column.NotNull() {
		columnDef += " NOT NULL"
	}
	if column.AutoIncrement() {
		columnDef += " AUTOINCREMENT"
	}
	if column.Default() != "" {
		columnDef += " DEFAULT " + column.Default()
	}
	if column.Check() != "" {
		columnDef += " CHECK (" + column.Check() + ")"
	}
	return columnDef
}

func (sb *sqliteBuilder) Insert(table string, columns []string) string {
	return sb.generic.Insert(table, columns)
}

func (sb *sqliteBuilder) InsertWithValues(table string, values ormshift.ColumnsValues) (string, []any) {
	return sb.generic.InsertWithValues(table, values)
}

func (sb *sqliteBuilder) Update(table string, columns, where []string) string {
	return sb.generic.Update(table, columns, where)
}

func (sb *sqliteBuilder) UpdateWithValues(table string, columns, where []string, values ormshift.ColumnsValues) (string, []any) {
	return sb.generic.UpdateWithValues(table, columns, where, values)
}

func (sb *sqliteBuilder) Delete(table string, where []string) string {
	return sb.generic.Delete(table, where)
}

func (sb *sqliteBuilder) DeleteWithValues(table string, where ormshift.ColumnsValues) (string, []any) {
	return sb.generic.DeleteWithValues(table, where)
}

func (sb *sqliteBuilder) Select(table string, columns, where []string) string {
	return sb.generic.Select(table, columns, where)
}

func (sb *sqliteBuilder) SelectWithValues(table string, columns []string, where ormshift.ColumnsValues) (string, []any) {
	return sb.generic.SelectWithValues(table, columns, where)
}

func (sb *sqliteBuilder) SelectWithPagination(sql string, size, number uint) string {
	return sb.generic.SelectWithPagination(sql, size, number)
}

func (sb *sqliteBuilder) QuoteIdentifier(identifier string) string {
	return sb.generic.QuoteIdentifier(identifier)
}

func (sb *sqliteBuilder) InteroperateSQLCommandWithNamedArgs(sql string, args ...sql.NamedArg) (string, []any) {
	return sb.generic.InteroperateSQLCommandWithNamedArgs(sql, args...)
}

func (sb *sqliteBuilder) SelectWith(params ormshift.SelectParams) (string, []any) {
	return sb.generic.SelectWith(params)
}

func (sb *sqliteBuilder) InsertWith(params ormshift.InsertParams) (string, []any) {
	return sb.generic.InsertWith(params)
}

func (sb *sqliteBuilder) UpdateWith(params ormshift.UpdateParams) (string, []any) {
	return sb.generic.UpdateWith(params)
}

func (sb *sqliteBuilder) DeleteWith(params ormshift.DeleteParams) (string, []any) {
	return sb.generic.DeleteWith(params)
}

func (sb *sqliteBuilder) UpsertWith(params ormshift.UpsertParams) (string, []any) {
	return sb.generic.UpsertWith(params)
}

// limitOffset writes " limit n offset m". SQLite only accepts an offset after a limit, so an
// offset without a limit uses "limit -1" (no limit).
func limitOffset(w *ormshift.SQLWriter, _ bool, limit, offset uint) {
	if limit > 0 {
		w.WriteString(fmt.Sprintf(" limit %d", limit))
	} else {
		w.WriteString(" limit -1")
	}
	if offset > 0 {
		w.WriteString(fmt.Sprintf(" offset %d", offset))
	}
}
