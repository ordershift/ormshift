package sqlserver

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/internal"
	"github.com/ordershift/ormshift/v2/schema"
)

type sqlserverBuilder struct {
	generic ormshift.SQLBuilder
}

func newSQLServerBuilder() ormshift.SQLBuilder {
	sb := sqlserverBuilder{}
	sb.generic = internal.NewGenericSQLBuilder(sb.columnDefinition, sb.QuoteIdentifier, nil, internal.WithLimitOffset(limitOffset), internal.WithOutputClause())
	return &sb
}

func (sb *sqlserverBuilder) CreateTable(table schema.Table) string {
	return sb.generic.CreateTable(table)
}

func (sb *sqlserverBuilder) DropTable(table string) string {
	return sb.generic.DropTable(table)
}

// AlterTableAddColumn uses "ALTER TABLE t ADD c …": T-SQL does not accept the COLUMN keyword after ADD.
func (sb *sqlserverBuilder) AlterTableAddColumn(table string, column schema.Column) string {
	return fmt.Sprintf("ALTER TABLE %s ADD %s%s;", sb.QuoteIdentifier(table), sb.columnDefinition(column), internal.AddColumnDefault(column))
}

// AlterTableDropColumn first drops the column's default constraint, if any: ADD with DEFAULT
// creates one with a generated name, and SQL Server refuses to drop a column that has one.
func (sb *sqlserverBuilder) AlterTableDropColumn(table, column string) string {
	return fmt.Sprintf("DECLARE @df sysname = (SELECT d.name FROM sys.default_constraints d "+
		"JOIN sys.columns c ON c.object_id = d.parent_object_id AND c.column_id = d.parent_column_id "+
		"WHERE d.parent_object_id = OBJECT_ID(%s) AND c.name = %s); "+
		"IF @df IS NOT NULL EXEC(N'ALTER TABLE %s DROP CONSTRAINT [' + @df + N']'); "+
		"ALTER TABLE %s DROP COLUMN %s;",
		unicodeLiteral(sb.QuoteIdentifier(table)), unicodeLiteral(column),
		strings.ReplaceAll(sb.QuoteIdentifier(table), "'", "''"), sb.QuoteIdentifier(table), sb.QuoteIdentifier(column))
}

// CreateIndex checks sys.indexes, because SQL Server has no CREATE INDEX IF NOT EXISTS.
func (sb *sqlserverBuilder) CreateIndex(table string, index schema.Index) string {
	unique := ""
	if index.Unique() {
		unique = "UNIQUE "
	}
	return fmt.Sprintf("IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name = %s AND object_id = OBJECT_ID(%s)) CREATE %sINDEX %s ON %s (%s);",
		unicodeLiteral(index.Name()), unicodeLiteral(sb.QuoteIdentifier(table)), unique, sb.QuoteIdentifier(index.Name()), sb.QuoteIdentifier(table), sb.quotedColumnList(index.Columns()))
}

// DropIndex names the table, as SQL Server requires: DROP INDEX IF EXISTS [ix] ON [t].
func (sb *sqlserverBuilder) DropIndex(table, index string) string {
	return fmt.Sprintf("DROP INDEX IF EXISTS %s ON %s;", sb.QuoteIdentifier(index), sb.QuoteIdentifier(table))
}

// unicodeLiteral writes s as an N'…' string literal, doubling its single quotes.
func unicodeLiteral(s string) string {
	return "N'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func (sb *sqlserverBuilder) quotedColumnList(columns []string) string {
	quoted := make([]string, len(columns))
	for i, column := range columns {
		quoted[i] = sb.QuoteIdentifier(column)
	}
	return strings.Join(quoted, ",")
}

func (sb *sqlserverBuilder) ColumnTypeAsString(columnType schema.ColumnType) string {
	switch columnType {
	case schema.Varchar:
		return "VARCHAR"
	case schema.Boolean:
		return "BIT"
	case schema.Integer:
		return "BIGINT"
	case schema.DateTime:
		return "DATETIME2(6)"
	case schema.Monetary:
		return "MONEY"
	case schema.Decimal:
		return "FLOAT"
	case schema.Binary:
		return "VARBINARY(MAX)"
	case schema.DateTimeOffSet:
		return "DATETIMEOFFSET(6)"
	case schema.Date:
		return "DATE"
	default:
		return "VARCHAR"
	}
}

func (sb *sqlserverBuilder) columnDefinition(column schema.Column) string {
	columnDef := sb.QuoteIdentifier(column.Name())
	if column.Type() == schema.Varchar {
		columnDef += fmt.Sprintf(" %s(%s)", sb.ColumnTypeAsString(column.Type()), varcharSize(column.Size()))
	} else if column.Type() == schema.Decimal && column.Precision() > 0 {
		columnDef += fmt.Sprintf(" DECIMAL(%d,%d)", column.Precision(), column.Scale())
	} else {
		columnDef += fmt.Sprintf(" %s", sb.ColumnTypeAsString(column.Type()))
	}
	if column.NotNull() {
		columnDef += " NOT NULL"
	}
	if column.AutoIncrement() {
		columnDef += " IDENTITY (1, 1)"
	}
	if column.Default() != "" {
		columnDef += " DEFAULT " + column.Default()
	}
	if column.Check() != "" {
		columnDef += " CHECK (" + column.Check() + ")"
	}
	return columnDef
}

func (sb *sqlserverBuilder) Insert(table string, columns []string) string {
	return sb.generic.Insert(table, columns)
}

func (sb *sqlserverBuilder) InsertWithValues(table string, values ormshift.ColumnsValues) (string, []any) {
	return sb.generic.InsertWithValues(table, values)
}

func (sb *sqlserverBuilder) Update(table string, columns, where []string) string {
	return sb.generic.Update(table, columns, where)
}

func (sb *sqlserverBuilder) UpdateWithValues(table string, columns, where []string, values ormshift.ColumnsValues) (string, []any) {
	return sb.generic.UpdateWithValues(table, columns, where, values)
}

func (sb *sqlserverBuilder) Delete(table string, where []string) string {
	return sb.generic.Delete(table, where)
}

func (sb *sqlserverBuilder) DeleteWithValues(table string, where ormshift.ColumnsValues) (string, []any) {
	return sb.generic.DeleteWithValues(table, where)
}

func (sb *sqlserverBuilder) Select(table string, columns, where []string) string {
	return sb.generic.Select(table, columns, where)
}

func (sb *sqlserverBuilder) SelectWithValues(table string, columns []string, where ormshift.ColumnsValues) (string, []any) {
	return sb.generic.SelectWithValues(table, columns, where)
}

// varcharSize returns the size of a VARCHAR column; without a size, the column takes up to VARCHAR(MAX).
func varcharSize(size uint) string {
	if size == 0 {
		return "MAX"
	}
	return fmt.Sprintf("%d", size)
}

var orderByRegex = regexp.MustCompile(`(?i)\border\s+by\b`)

// SelectWithPagination appends OFFSET … FETCH. SQL Server only accepts it after an ORDER BY,
// so when sql has none, "ORDER BY (SELECT NULL)" is added first (the row order is then undefined).
func (sb *sqlserverBuilder) SelectWithPagination(sql string, size, number uint) string {
	selectWithPagination := sql
	if size > 0 {
		if !orderByRegex.MatchString(sql) {
			selectWithPagination += " ORDER BY (SELECT NULL)"
		}
		offset := uint(0)
		if number > 1 {
			offset = size * (number - 1)
		}
		selectWithPagination += fmt.Sprintf(" OFFSET %d ROWS FETCH NEXT %d ROWS ONLY", offset, size)
	}
	return selectWithPagination
}

func (sb *sqlserverBuilder) QuoteIdentifier(identifier string) string {
	// SQL Server uses square brackets: [identifier]
	// Escape rule: ] becomes ]]
	// Example: users -> [users], table]name -> [table]]name]
	identifier = strings.ReplaceAll(identifier, "]", "]]")
	return fmt.Sprintf("[%s]", identifier)
}

func (sb *sqlserverBuilder) InteroperateSQLCommandWithNamedArgs(sql string, args ...sql.NamedArg) (string, []any) {
	return sb.generic.InteroperateSQLCommandWithNamedArgs(sql, args...)
}

func (sb *sqlserverBuilder) SelectWith(params ormshift.SelectParams) (string, []any) {
	return sb.generic.SelectWith(params)
}

func (sb *sqlserverBuilder) InsertWith(params ormshift.InsertParams) (string, []any) {
	return sb.generic.InsertWith(params)
}

func (sb *sqlserverBuilder) UpdateWith(params ormshift.UpdateParams) (string, []any) {
	return sb.generic.UpdateWith(params)
}

func (sb *sqlserverBuilder) DeleteWith(params ormshift.DeleteParams) (string, []any) {
	return sb.generic.DeleteWith(params)
}

// limitOffset writes "offset m rows [fetch next n rows only]". SQL Server only accepts it after
// an order by, so "order by (select null)" is added when the select has none.
func limitOffset(w *ormshift.SQLWriter, hasOrderBy bool, limit, offset uint) {
	if !hasOrderBy {
		w.WriteString(" order by (select null)")
	}
	w.WriteString(fmt.Sprintf(" offset %d rows", offset))
	if limit > 0 {
		w.WriteString(fmt.Sprintf(" fetch next %d rows only", limit))
	}
}

// UpsertWith uses MERGE, since SQL Server has no "on conflict". HOLDLOCK keeps two concurrent
// upserts of the same key from both inserting.
func (sb *sqlserverBuilder) UpsertWith(params ormshift.UpsertParams) (string, []any) {
	w := ormshift.NewSQLWriter(sb.QuoteIdentifier)
	columns := params.Values.ToColumns()
	w.WriteString("merge into ")
	w.WriteIdentifier(params.Table)
	w.WriteString(" with (holdlock) as target using (values (")
	for i, column := range columns {
		if i > 0 {
			w.WriteString(",")
		}
		w.WriteValue(params.Values[column])
	}
	w.WriteString(")) as source (")
	w.WriteIdentifiers(columns)
	w.WriteString(") on ")
	for i, column := range params.ConflictColumns {
		if i > 0 {
			w.WriteString(" and ")
		}
		w.WriteString("target.")
		w.WriteIdentifier(column)
		w.WriteString(" = source.")
		w.WriteIdentifier(column)
	}
	if update := internal.UpsertUpdateColumns(params); len(update) > 0 {
		w.WriteString(" when matched then update set ")
		for i, column := range update {
			if i > 0 {
				w.WriteString(", ")
			}
			w.WriteString("target.")
			w.WriteIdentifier(column)
			w.WriteString(" = source.")
			w.WriteIdentifier(column)
		}
	}
	w.WriteString(" when not matched then insert (")
	w.WriteIdentifiers(columns)
	w.WriteString(") values (")
	for i, column := range columns {
		if i > 0 {
			w.WriteString(",")
		}
		w.WriteString("source.")
		w.WriteIdentifier(column)
	}
	w.WriteString(")")
	internal.WriteOutput(w, "inserted", params.Returning)
	w.WriteString(";")
	return sb.InteroperateSQLCommandWithNamedArgs(w.String(), w.Args()...)
}
