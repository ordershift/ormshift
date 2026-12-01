package sqlserver_test

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/sqlserver"
	"github.com/ordershift/ormshift/v2/internal/testutils"
)

func argValues(args []any) string {
	values := make([]any, len(args))
	for i, a := range args {
		if named, ok := a.(sql.NamedArg); ok {
			values[i] = named.Value
		} else {
			values[i] = a
		}
	}
	return strings.TrimSuffix(fmt.Sprintln(values...), "\n")
}

func TestQueryBuilding(t *testing.T) {
	b := sqlserver.Driver().SQLBuilder()
	tests := []struct {
		name string
		got  func() (string, []any)
		sql  string
		args string
	}{
		{"select with conditions, order, limit and offset", func() (string, []any) {
			return b.SelectWith(ormshift.SelectParams{
				Table: "record", Columns: []string{"id", "key"},
				Where:   ormshift.And(ormshift.Eq("key", "x"), ormshift.IsNull("deleted_at"), ormshift.In("type", 51, 52)),
				OrderBy: []ormshift.OrderBy{ormshift.Asc("key"), ormshift.Desc("id")},
				Limit:   50, Offset: 120,
			})
		}, "select [id],[key] from [record] where ([key] = @p1 and [deleted_at] is null and [type] in (@p2, @p3)) order by [key], [id] desc offset 120 rows fetch next 50 rows only", "x 51 52"},
		{"select all with offset only", func() (string, []any) {
			return b.SelectWith(ormshift.SelectParams{Table: "record", Offset: 10})
		}, "select * from [record] order by (select null) offset 10 rows", ""},
		{"select without limit nor offset", func() (string, []any) {
			return b.SelectWith(ormshift.SelectParams{Table: "record", Where: ormshift.Eq("id", 1)})
		}, "select * from [record] where [id] = @p1", "1"},
		{"insert returning", func() (string, []any) {
			return b.InsertWith(ormshift.InsertParams{Table: "record", Values: ormshift.ColumnsValues{"key": "x", "id": 1}, Returning: []string{"revision"}})
		}, "insert into [record] ([id],[key]) output inserted.[revision] values (@p1,@p2)", "1 x"},
		{"insert default values", func() (string, []any) {
			return b.InsertWith(ormshift.InsertParams{Table: "counter"})
		}, "insert into [counter] default values", ""},
		{"update with increment and returning", func() (string, []any) {
			return b.UpdateWith(ormshift.UpdateParams{Table: "revision_counter", Set: ormshift.ColumnsValues{"last_revision": ormshift.Increment(1)}, Where: ormshift.Eq("id", 1), Returning: []string{"last_revision"}})
		}, "update [revision_counter] set [last_revision] = [last_revision] + @p1 output inserted.[last_revision] where [id] = @p2", "1 1"},
		{"delete returning", func() (string, []any) {
			return b.DeleteWith(ormshift.DeleteParams{Table: "record", Where: ormshift.Lt("revision", 10), Returning: []string{"id"}})
		}, "delete from [record] output deleted.[id] where [revision] < @p1", "10"},
		{"upsert updating every other column", func() (string, []any) {
			return b.UpsertWith(ormshift.UpsertParams{Table: "record", Values: ormshift.ColumnsValues{"id": 1, "key": "x", "value": 2}, ConflictColumns: []string{"id"}, Returning: []string{"value"}})
		}, "merge into [record] with (holdlock) as target using (values (@p1,@p2,@p3)) as source ([id],[key],[value]) on target.[id] = source.[id] when matched then update set target.[key] = source.[key], target.[value] = source.[value] when not matched then insert ([id],[key],[value]) values (source.[id],source.[key],source.[value]) output inserted.[value];", "1 x 2"},
		{"upsert keeping the existing row", func() (string, []any) {
			return b.UpsertWith(ormshift.UpsertParams{Table: "record", Values: ormshift.ColumnsValues{"id": 1, "key": "x"}, ConflictColumns: []string{"id"}, UpdateColumns: []string{}})
		}, "merge into [record] with (holdlock) as target using (values (@p1,@p2)) as source ([id],[key]) on target.[id] = source.[id] when not matched then insert ([id],[key]) values (source.[id],source.[key]);", "1 x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotSQL, gotArgs := tt.got()
			testutils.AssertEqualWithLabel(t, tt.sql, gotSQL, "SQL")
			testutils.AssertEqualWithLabel(t, tt.args, argValues(gotArgs), "args")
		})
	}
}
