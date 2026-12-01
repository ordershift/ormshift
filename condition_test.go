package ormshift_test

import (
	"database/sql"
	"fmt"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/internal/testutils"
)

func quote(s string) string { return `"` + s + `"` }

func render(c ormshift.Condition) (string, []sql.NamedArg) {
	w := ormshift.NewSQLWriter(quote)
	w.WriteCondition(c)
	return w.String(), w.Args()
}

func TestConditions(t *testing.T) {
	var nilPointer *int
	tests := []struct {
		name      string
		condition ormshift.Condition
		sql       string
		args      []any
	}{
		{"eq", ormshift.Eq("id", 1), `"id" = @p1`, []any{1}},
		{"eq nil is null", ormshift.Eq("deleted_at", nil), `"deleted_at" is null`, nil},
		{"eq nil pointer is null", ormshift.Eq("deleted_at", nilPointer), `"deleted_at" is null`, nil},
		{"ne", ormshift.Ne("id", 1), `"id" <> @p1`, []any{1}},
		{"ne nil is not null", ormshift.Ne("deleted_at", nil), `"deleted_at" is not null`, nil},
		{"gt", ormshift.Gt("n", 1), `"n" > @p1`, []any{1}},
		{"ge", ormshift.Ge("n", 1), `"n" >= @p1`, []any{1}},
		{"lt", ormshift.Lt("n", 1), `"n" < @p1`, []any{1}},
		{"le", ormshift.Le("n", 1), `"n" <= @p1`, []any{1}},
		{"like", ormshift.Like("name", "A%"), `"name" like @p1`, []any{"A%"}},
		{"is null", ormshift.IsNull("x"), `"x" is null`, nil},
		{"is not null", ormshift.IsNotNull("x"), `"x" is not null`, nil},
		{"in", ormshift.In("type", 51, 52), `"type" in (@p1, @p2)`, []any{51, 52}},
		{"in empty matches nothing", ormshift.In("type"), `1 = 0`, nil},
		{"not in", ormshift.NotIn("type", 1), `"type" not in (@p1)`, []any{1}},
		{"not in empty matches everything", ormshift.NotIn("type"), `1 = 1`, nil},
		{"and", ormshift.And(ormshift.Eq("a", 1), ormshift.IsNull("b")), `("a" = @p1 and "b" is null)`, []any{1}},
		{"and skips nil", ormshift.And(nil, ormshift.Eq("a", 1), nil), `"a" = @p1`, []any{1}},
		{"empty and is true", ormshift.And(), `1 = 1`, nil},
		{"empty or is false", ormshift.Or(nil), `1 = 0`, nil},
		{"nested", ormshift.Or(ormshift.And(ormshift.Eq("a", 1), ormshift.Eq("b", 2)), ormshift.Gt("c", 3)), `(("a" = @p1 and "b" = @p2) or "c" > @p3)`, []any{1, 2, 3}},
		{"not", ormshift.Not(ormshift.Eq("a", 1)), `not ("a" = @p1)`, []any{1}},
		{"raw", ormshift.And(ormshift.Eq("a", 1), ormshift.RawCondition(`lower("b") = @b`, sql.Named("b", "x"))), `("a" = @p1 and lower("b") = @b)`, []any{1, "x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotSQL, gotArgs := render(tt.condition)
			testutils.AssertEqualWithLabel(t, tt.sql, gotSQL, "SQL")
			testutils.AssertEqualWithLabel(t, len(tt.args), len(gotArgs), "len(args)")
			for i := range gotArgs {
				if i < len(tt.args) {
					testutils.AssertEqualWithLabel(t, fmt.Sprint(tt.args[i]), fmt.Sprint(gotArgs[i].Value), fmt.Sprintf("args[%d]", i))
				}
			}
		})
	}
}

func TestSQLWriter(t *testing.T) {
	w := ormshift.NewSQLWriter(quote)
	w.WriteString("select ")
	w.WriteIdentifiers([]string{"a", "b"})
	w.WriteOrderBy([]ormshift.OrderBy{ormshift.Asc("a"), ormshift.Desc("b")})
	w.WriteOrderBy(nil)
	testutils.AssertEqualWithLabel(t, `select "a","b" order by "a", "b" desc`, w.String(), "SQLWriter.String")

	w = ormshift.NewSQLWriter(quote)
	w.WriteSetValue("n", ormshift.Increment(1))
	w.WriteString(", ")
	w.WriteSetValue("at", ormshift.Raw("CURRENT_TIMESTAMP"))
	w.WriteString(", ")
	w.WriteSetValue("x", 5)
	testutils.AssertEqualWithLabel(t, `"n" + @p1, CURRENT_TIMESTAMP, @p2`, w.String(), "SQLWriter.WriteSetValue")
	testutils.AssertEqualWithLabel(t, "p2", w.Args()[1].Name, "SQLWriter.Args[1].Name")
}
