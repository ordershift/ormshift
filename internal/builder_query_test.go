package internal_test

import (
	"fmt"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/internal"
	"github.com/ordershift/ormshift/v2/internal/testutils"
)

func TestGenericQueryBuilding(t *testing.T) {
	plain := internal.NewGenericSQLBuilder(nil, nil, nil)
	output := internal.NewGenericSQLBuilder(nil, nil, nil,
		internal.WithOutputClause(),
		internal.WithLimitOffset(func(w *ormshift.SQLWriter, hasOrderBy bool, limit, offset uint) {
			w.WriteString(fmt.Sprintf(" /*order=%t*/ take %d skip %d", hasOrderBy, limit, offset))
		}),
	)
	tests := []struct {
		name     string
		got      func() (string, []any)
		expected string
		args     int
	}{
		{"default limit and offset", func() (string, []any) {
			return plain.SelectWith(ormshift.SelectParams{Table: "t", Columns: []string{"a"}, Limit: 5, Offset: 10})
		}, `select "a" from "t" limit 5 offset 10`, 0},
		{"limit only", func() (string, []any) {
			return plain.SelectWith(ormshift.SelectParams{Table: "t", Limit: 5})
		}, `select * from "t" limit 5`, 0},
		{"custom limit and offset", func() (string, []any) {
			return output.SelectWith(ormshift.SelectParams{Table: "t", OrderBy: []ormshift.OrderBy{ormshift.Asc("a")}, Limit: 5})
		}, `select * from "t" order by "a" /*order=true*/ take 5 skip 0`, 0},
		{"insert returning", func() (string, []any) {
			return plain.InsertWith(ormshift.InsertParams{Table: "t", Values: ormshift.ColumnsValues{"a": 1}, Returning: []string{"id", "at"}})
		}, `insert into "t" ("a") values (@p1) returning "id","at"`, 1},
		{"insert output", func() (string, []any) {
			return output.InsertWith(ormshift.InsertParams{Table: "t", Values: ormshift.ColumnsValues{"a": 1}, Returning: []string{"id", "at"}})
		}, `insert into "t" ("a") output inserted."id",inserted."at" values (@p1)`, 1},
		{"update every row with raw and plain values", func() (string, []any) {
			return plain.UpdateWith(ormshift.UpdateParams{Table: "t", Set: ormshift.ColumnsValues{"at": ormshift.Raw("CURRENT_TIMESTAMP"), "b": 2}})
		}, `update "t" set "at" = CURRENT_TIMESTAMP, "b" = @p1`, 1},
		{"delete output", func() (string, []any) {
			return output.DeleteWith(ormshift.DeleteParams{Table: "t", Where: ormshift.Eq("a", 1), Returning: []string{"a"}})
		}, `delete from "t" output deleted."a" where "a" = @p1`, 1},
		{"delete every row", func() (string, []any) {
			return plain.DeleteWith(ormshift.DeleteParams{Table: "t"})
		}, `delete from "t"`, 0},
		{"upsert with explicit update columns and composite key", func() (string, []any) {
			return plain.UpsertWith(ormshift.UpsertParams{Table: "t", Values: ormshift.ColumnsValues{"k1": 1, "k2": 2, "a": 3, "b": 4}, ConflictColumns: []string{"k1", "k2"}, UpdateColumns: []string{"b"}})
		}, `insert into "t" ("a","b","k1","k2") values (@p1,@p2,@p3,@p4) on conflict ("k1","k2") do update set "b" = excluded."b"`, 4},
		{"upsert with only conflict columns does nothing", func() (string, []any) {
			return plain.UpsertWith(ormshift.UpsertParams{Table: "t", Values: ormshift.ColumnsValues{"k": 1}, ConflictColumns: []string{"k"}, Returning: []string{"k"}})
		}, `insert into "t" ("k") values (@p1) on conflict ("k") do nothing returning "k"`, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotSQL, gotArgs := tt.got()
			testutils.AssertEqualWithLabel(t, tt.expected, gotSQL, "SQL")
			testutils.AssertEqualWithLabel(t, tt.args, len(gotArgs), "len(args)")
		})
	}
}

func TestUpsertUpdateColumns(t *testing.T) {
	params := ormshift.UpsertParams{Values: ormshift.ColumnsValues{"id": 1, "b": 2, "a": 3}, ConflictColumns: []string{"id"}}
	testutils.AssertEqualWithLabel(t, "[a b]", fmt.Sprint(internal.UpsertUpdateColumns(params)), "nil UpdateColumns: every other column")
	params.UpdateColumns = []string{}
	testutils.AssertEqualWithLabel(t, 0, len(internal.UpsertUpdateColumns(params)), "empty UpdateColumns")
}
