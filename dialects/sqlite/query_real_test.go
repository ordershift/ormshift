package sqlite_test

import (
	"strings"
	"testing"

	"github.com/ordershift/ormshift/v2"
	"github.com/ordershift/ormshift/v2/dialects/sqlite"
	"github.com/ordershift/ormshift/v2/internal/testutils"
	"github.com/ordershift/ormshift/v2/schema"
)

func openRecordDatabase(t *testing.T) *ormshift.Database {
	t.Helper()
	db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
	if !testutils.AssertNilError(t, err, "ormshift.OpenDatabase") {
		t.FailNow()
	}
	t.Cleanup(func() { _ = db.Close() })
	tbl := schema.NewTable("record")
	_ = tbl.AddColumns(
		schema.NewColumnParams{Name: "id", Type: schema.Integer, NotNull: true},
		schema.NewColumnParams{Name: "key", Type: schema.Varchar, NotNull: true},
		schema.NewColumnParams{Name: "type", Type: schema.Integer},
		schema.NewColumnParams{Name: "revision", Type: schema.Integer, NotNull: true, Default: "0"},
		schema.NewColumnParams{Name: "deleted_at", Type: schema.DateTime},
	)
	_ = tbl.SetPrimaryKey("id")
	if _, err := db.SQLExecutor().Exec(db.SQLBuilder().CreateTable(tbl)); !testutils.AssertNilError(t, err, "CreateTable") {
		t.FailNow()
	}
	return db
}

func selectKeys(t *testing.T, db *ormshift.Database, params ormshift.SelectParams) string {
	t.Helper()
	params.Table = "record"
	params.Columns = []string{"key"}
	q, args := db.SQLBuilder().SelectWith(params)
	rows, err := db.SQLExecutor().Query(q, args...)
	if !testutils.AssertNilError(t, err, "Query "+q) {
		return ""
	}
	defer func() { _ = rows.Close() }()
	var keys []string
	for rows.Next() {
		var key string
		_ = rows.Scan(&key)
		keys = append(keys, key)
	}
	return strings.Join(keys, ",")
}

func TestQueriesOnARealDatabase(t *testing.T) {
	db := openRecordDatabase(t)
	b, ex := db.SQLBuilder(), db.SQLExecutor()

	// insert … returning, read with QueryRow
	for i, key := range []string{"a", "b", "c", "d"} {
		q, args := b.InsertWith(ormshift.InsertParams{
			Table:     "record",
			Values:    ormshift.ColumnsValues{"id": i + 1, "key": key, "type": 50 + i},
			Returning: []string{"revision"},
		})
		var revision int
		if err := ex.QueryRow(q, args...).Scan(&revision); !testutils.AssertNilError(t, err, "InsertWith returning") {
			return
		}
		testutils.AssertEqualWithLabel(t, 0, revision, "returned default revision")
	}

	// update with Increment … returning
	q, args := b.UpdateWith(ormshift.UpdateParams{
		Table:     "record",
		Set:       ormshift.ColumnsValues{"revision": ormshift.Increment(5), "deleted_at": "2026-12-01 00:00:00"},
		Where:     ormshift.Eq("key", "d"),
		Returning: []string{"revision"},
	})
	var revision int
	if err := ex.QueryRow(q, args...).Scan(&revision); testutils.AssertNilError(t, err, "UpdateWith returning") {
		testutils.AssertEqualWithLabel(t, 5, revision, "incremented revision")
	}

	// conditions, order and offset
	testutils.AssertEqualWithLabel(t, "a,b,c", selectKeys(t, db, ormshift.SelectParams{Where: ormshift.IsNull("deleted_at"), OrderBy: []ormshift.OrderBy{ormshift.Asc("key")}}), "is null")
	testutils.AssertEqualWithLabel(t, "a,b,c", selectKeys(t, db, ormshift.SelectParams{Where: ormshift.Eq("deleted_at", nil), OrderBy: []ormshift.OrderBy{ormshift.Asc("key")}}), "eq nil")
	testutils.AssertEqualWithLabel(t, "c,b", selectKeys(t, db, ormshift.SelectParams{Where: ormshift.And(ormshift.In("type", 51, 52, 53), ormshift.IsNull("deleted_at")), OrderBy: []ormshift.OrderBy{ormshift.Desc("key")}}), "in and is null")
	testutils.AssertEqualWithLabel(t, "", selectKeys(t, db, ormshift.SelectParams{Where: ormshift.In("type")}), "empty in")
	testutils.AssertEqualWithLabel(t, "c,d", selectKeys(t, db, ormshift.SelectParams{OrderBy: []ormshift.OrderBy{ormshift.Asc("key")}, Offset: 2}), "offset without limit")
	testutils.AssertEqualWithLabel(t, "b", selectKeys(t, db, ormshift.SelectParams{OrderBy: []ormshift.OrderBy{ormshift.Asc("key")}, Offset: 1, Limit: 1}), "limit and offset")
	testutils.AssertEqualWithLabel(t, "a,d", selectKeys(t, db, ormshift.SelectParams{Where: ormshift.Or(ormshift.Eq("key", "a"), ormshift.Gt("revision", 0)), OrderBy: []ormshift.OrderBy{ormshift.Asc("key")}}), "or")

	// upsert: updates an existing row, inserts a new one, keeps a row with UpdateColumns empty
	upsert := func(params ormshift.UpsertParams) {
		t.Helper()
		params.Table = "record"
		params.ConflictColumns = []string{"id"}
		q, args := b.UpsertWith(params)
		if _, err := ex.Exec(q, args...); !testutils.AssertNilError(t, err, "UpsertWith "+q) {
			t.FailNow()
		}
	}
	upsert(ormshift.UpsertParams{Values: ormshift.ColumnsValues{"id": 1, "key": "a2", "type": 50}})
	upsert(ormshift.UpsertParams{Values: ormshift.ColumnsValues{"id": 9, "key": "z", "type": 90}})
	upsert(ormshift.UpsertParams{Values: ormshift.ColumnsValues{"id": 2, "key": "ignored"}, UpdateColumns: []string{}})
	testutils.AssertEqualWithLabel(t, "a2,b,c,d,z", selectKeys(t, db, ormshift.SelectParams{OrderBy: []ormshift.OrderBy{ormshift.Asc("id")}}), "after upserts")

	// delete … returning
	q, args = b.DeleteWith(ormshift.DeleteParams{Table: "record", Where: ormshift.IsNotNull("deleted_at"), Returning: []string{"key"}})
	var deleted string
	if err := ex.QueryRow(q, args...).Scan(&deleted); testutils.AssertNilError(t, err, "DeleteWith returning") {
		testutils.AssertEqualWithLabel(t, "d", deleted, "deleted key")
	}
	testutils.AssertEqualWithLabel(t, "a2,b,c,z", selectKeys(t, db, ormshift.SelectParams{OrderBy: []ormshift.OrderBy{ormshift.Asc("key")}}), "after delete")
}
