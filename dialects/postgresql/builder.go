package postgresql

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/internal"
	"github.com/ordershift/ormshift/v2/schema"
)

type postgresqlBuilder struct {
	generic ormshift.SQLBuilder
}

func newPostgreSQLBuilder() ormshift.SQLBuilder {
	sb := postgresqlBuilder{}
	sb.generic = internal.NewGenericSQLBuilder(sb.columnDefinition, nil, sb.InteroperateSQLCommandWithNamedArgs)
	return &sb
}

func (sb *postgresqlBuilder) CreateTable(table schema.Table) string {
	return sb.generic.CreateTable(table)
}

func (sb *postgresqlBuilder) DropTable(table string) string {
	return sb.generic.DropTable(table)
}

func (sb *postgresqlBuilder) AlterTableAddColumn(table string, column schema.Column) string {
	return sb.generic.AlterTableAddColumn(table, column)
}

func (sb *postgresqlBuilder) AlterTableDropColumn(table, column string) string {
	return sb.generic.AlterTableDropColumn(table, column)
}

func (sb *postgresqlBuilder) CreateIndex(table string, index schema.Index) string {
	return sb.generic.CreateIndex(table, index)
}

func (sb *postgresqlBuilder) DropIndex(table, index string) string {
	return sb.generic.DropIndex(table, index)
}

func (sb *postgresqlBuilder) ColumnTypeAsString(columnType schema.ColumnType) string {
	switch columnType {
	case schema.Varchar:
		return "VARCHAR"
	case schema.Boolean:
		return "SMALLINT"
	case schema.Integer:
		return "BIGINT"
	case schema.DateTime:
		return "TIMESTAMP(6)"
	case schema.Monetary:
		return "NUMERIC(17,2)"
	case schema.Decimal:
		return "DOUBLE PRECISION"
	case schema.Binary:
		return "BYTEA"
	case schema.DateTimeOffSet:
		return "TIMESTAMPTZ(6)"
	case schema.Date:
		return "DATE"
	default:
		return "VARCHAR"
	}
}

func (sb *postgresqlBuilder) columnDefinition(column schema.Column) string {
	columnDef := sb.QuoteIdentifier(column.Name())
	if column.AutoIncrement() {
		columnDef += " BIGSERIAL"
	} else {
		if column.Type() == schema.Varchar && column.Size() > 0 {
			columnDef += fmt.Sprintf(" %s(%d)", sb.ColumnTypeAsString(column.Type()), column.Size())
		} else if column.Type() == schema.Decimal && column.Precision() > 0 {
			columnDef += fmt.Sprintf(" NUMERIC(%d,%d)", column.Precision(), column.Scale())
		} else {
			// Also a VARCHAR without size, which has no length limit in PostgreSQL.
			columnDef += fmt.Sprintf(" %s", sb.ColumnTypeAsString(column.Type()))
		}
	}
	if column.NotNull() {
		columnDef += " NOT NULL"
	}
	if column.Default() != "" {
		columnDef += " DEFAULT " + column.Default()
	}
	if column.Check() != "" {
		columnDef += " CHECK (" + column.Check() + ")"
	}
	return columnDef
}

func (sb *postgresqlBuilder) Insert(table string, columns []string) string {
	return sb.generic.Insert(table, columns)
}

func (sb *postgresqlBuilder) InsertWithValues(table string, values ormshift.ColumnsValues) (string, []any) {
	return sb.generic.InsertWithValues(table, values)
}

func (sb *postgresqlBuilder) Update(table string, columns, where []string) string {
	return sb.generic.Update(table, columns, where)
}

func (sb *postgresqlBuilder) UpdateWithValues(table string, columns, where []string, values ormshift.ColumnsValues) (string, []any) {
	return sb.generic.UpdateWithValues(table, columns, where, values)
}

func (sb *postgresqlBuilder) Delete(table string, where []string) string {
	return sb.generic.Delete(table, where)
}

func (sb *postgresqlBuilder) DeleteWithValues(table string, where ormshift.ColumnsValues) (string, []any) {
	return sb.generic.DeleteWithValues(table, where)
}

func (sb *postgresqlBuilder) Select(table string, columns, where []string) string {
	return sb.generic.Select(table, columns, where)
}

func (sb *postgresqlBuilder) SelectWithValues(table string, columns []string, where ormshift.ColumnsValues) (string, []any) {
	return sb.generic.SelectWithValues(table, columns, where)
}

func (sb *postgresqlBuilder) SelectWithPagination(sql string, size, number uint) string {
	return sb.generic.SelectWithPagination(sql, size, number)
}

func (sb *postgresqlBuilder) QuoteIdentifier(identifier string) string {
	return sb.generic.QuoteIdentifier(identifier)
}

func (sb *postgresqlBuilder) InteroperateSQLCommandWithNamedArgs(sql string, args ...sql.NamedArg) (string, []any) {
	a := []any{}
	indexes := map[string]int{}
	for i, param := range args {
		indexes[strings.ToLower(param.Name)] = i + 1
		a = append(a, booleanAsSmallint(param.Value))
	}
	regex := regexp.MustCompile(`@([a-zA-Z_][a-zA-Z0-9_]*)`)
	sql = regex.ReplaceAllStringFunc(sql, func(m string) string {
		name := m[1:]
		if idx, ok := indexes[strings.ToLower(name)]; ok {
			return fmt.Sprintf("$%d", idx)
		}
		return m
	})
	return sql, a
}

// booleanAsSmallint converts booleans to 1/0, because Boolean columns are SMALLINT in PostgreSQL.
// It handles bool, *bool (nil stays NULL) and a driver.Valuer whose value is a bool (e.g. sql.NullBool).
// A nil pointer to a type with a value-receiver Value method (e.g. a nil *decimal.Decimal) becomes
// NULL, as database/sql does, because calling Value on it would panic. Other values are returned unchanged.
func booleanAsSmallint(value any) any {
	switch v := value.(type) {
	case bool:
		if v {
			return int(1)
		}
		return int(0)
	case *bool:
		if v == nil {
			return nil
		}
		return booleanAsSmallint(*v)
	case driver.Valuer:
		if isNilPointerToValuer(v) {
			return nil
		}
		inner, err := v.Value()
		if err != nil {
			// let the driver call Value again and report the error
			return value
		}
		if b, ok := inner.(bool); ok {
			return booleanAsSmallint(b)
		}
		return value
	default:
		return value
	}
}

var valuerType = reflect.TypeFor[driver.Valuer]()

// isNilPointerToValuer reports whether value is a nil pointer whose element type implements
// driver.Valuer (a value-receiver Value method), the check callValuerValue does in database/sql.
// A pointer-receiver Value method is still called, as database/sql does.
func isNilPointerToValuer(value driver.Valuer) bool {
	v := reflect.ValueOf(value)
	return v.Kind() == reflect.Pointer && v.IsNil() && v.Type().Elem().Implements(valuerType)
}

func (sb *postgresqlBuilder) SelectWith(params ormshift.SelectParams) (string, []any) {
	return sb.generic.SelectWith(params)
}

func (sb *postgresqlBuilder) InsertWith(params ormshift.InsertParams) (string, []any) {
	return sb.generic.InsertWith(params)
}

func (sb *postgresqlBuilder) UpdateWith(params ormshift.UpdateParams) (string, []any) {
	return sb.generic.UpdateWith(params)
}

func (sb *postgresqlBuilder) DeleteWith(params ormshift.DeleteParams) (string, []any) {
	return sb.generic.DeleteWith(params)
}

func (sb *postgresqlBuilder) UpsertWith(params ormshift.UpsertParams) (string, []any) {
	return sb.generic.UpsertWith(params)
}
