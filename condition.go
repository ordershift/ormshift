package ormshift

import (
	"database/sql"
	"reflect"
)

// Condition is a WHERE condition. Build it with Eq, Ne, Gt, Ge, Lt, Le, In, NotIn, IsNull,
// IsNotNull, Like, And, Or, Not or RawCondition; a nil Condition means "no condition".
type Condition interface {
	writeSQL(w *SQLWriter)
}

type comparison struct {
	column   string
	operator string
	value    any
}

func (c comparison) writeSQL(w *SQLWriter) {
	w.WriteIdentifier(c.column)
	w.WriteString(" " + c.operator + " ")
	w.WriteValue(c.value)
}

// Eq is "column = value". A nil value is written as "column is null", since "= NULL" is never true.
func Eq(column string, value any) Condition {
	if isNil(value) {
		return IsNull(column)
	}
	return comparison{column, "=", value}
}

// Ne is "column <> value". A nil value is written as "column is not null".
func Ne(column string, value any) Condition {
	if isNil(value) {
		return IsNotNull(column)
	}
	return comparison{column, "<>", value}
}

// Gt is "column > value".
func Gt(column string, value any) Condition { return comparison{column, ">", value} }

// Ge is "column >= value".
func Ge(column string, value any) Condition { return comparison{column, ">=", value} }

// Lt is "column < value".
func Lt(column string, value any) Condition { return comparison{column, "<", value} }

// Le is "column <= value".
func Le(column string, value any) Condition { return comparison{column, "<=", value} }

// Like is "column like pattern"; the pattern uses % and _ as wildcards.
func Like(column string, pattern string) Condition { return comparison{column, "like", pattern} }

type nullCheck struct {
	column string
	not    bool
}

func (n nullCheck) writeSQL(w *SQLWriter) {
	w.WriteIdentifier(n.column)
	if n.not {
		w.WriteString(" is not null")
	} else {
		w.WriteString(" is null")
	}
}

// IsNull is "column is null".
func IsNull(column string) Condition { return nullCheck{column: column} }

// IsNotNull is "column is not null".
func IsNotNull(column string) Condition { return nullCheck{column: column, not: true} }

type inList struct {
	column string
	values []any
	not    bool
}

func (in inList) writeSQL(w *SQLWriter) {
	if len(in.values) == 0 {
		// "in ()" is invalid SQL: an empty list matches nothing (and "not in" an empty list matches everything).
		if in.not {
			w.WriteString("1 = 1")
		} else {
			w.WriteString("1 = 0")
		}
		return
	}
	w.WriteIdentifier(in.column)
	if in.not {
		w.WriteString(" not in (")
	} else {
		w.WriteString(" in (")
	}
	for i, v := range in.values {
		if i > 0 {
			w.WriteString(", ")
		}
		w.WriteValue(v)
	}
	w.WriteString(")")
}

// In is "column in (v1, v2…)". An empty list is written as "1 = 0" (matches nothing).
func In(column string, values ...any) Condition { return inList{column: column, values: values} }

// NotIn is "column not in (v1, v2…)". An empty list is written as "1 = 1" (matches everything).
func NotIn(column string, values ...any) Condition {
	return inList{column: column, values: values, not: true}
}

type junction struct {
	operator   string
	conditions []Condition
}

func (j junction) writeSQL(w *SQLWriter) {
	conditions := make([]Condition, 0, len(j.conditions))
	for _, c := range j.conditions {
		if c != nil {
			conditions = append(conditions, c)
		}
	}
	if len(conditions) == 0 {
		// an empty "and" is true and an empty "or" is false, as in logic
		if j.operator == "and" {
			w.WriteString("1 = 1")
		} else {
			w.WriteString("1 = 0")
		}
		return
	}
	if len(conditions) == 1 {
		conditions[0].writeSQL(w)
		return
	}
	w.WriteString("(")
	for i, c := range conditions {
		if i > 0 {
			w.WriteString(" " + j.operator + " ")
		}
		c.writeSQL(w)
	}
	w.WriteString(")")
}

// And joins conditions with "and", in parentheses. Nil conditions are skipped.
func And(conditions ...Condition) Condition { return junction{"and", conditions} }

// Or joins conditions with "or", in parentheses. Nil conditions are skipped.
func Or(conditions ...Condition) Condition { return junction{"or", conditions} }

type negation struct {
	condition Condition
}

func (n negation) writeSQL(w *SQLWriter) {
	w.WriteString("not (")
	n.condition.writeSQL(w)
	w.WriteString(")")
}

// Not is "not (condition)".
func Not(condition Condition) Condition { return negation{condition} }

type rawCondition struct {
	sql  string
	args []sql.NamedArg
}

func (r rawCondition) writeSQL(w *SQLWriter) {
	w.WriteString(r.sql)
	w.args = append(w.args, r.args...)
}

// RawCondition writes sqlText as it is, with its own named arguments (@name), for conditions the
// other functions do not cover. Quote identifiers with SQLBuilder.QuoteIdentifier and do not name
// arguments p1, p2…, which the writer uses.
func RawCondition(sqlText string, args ...sql.NamedArg) Condition {
	return rawCondition{sql: sqlText, args: args}
}

func isNil(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}
