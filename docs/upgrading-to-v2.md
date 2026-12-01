# Upgrading to v2

v2 is a new major version ([ADR 0008](decisions/0008-module-v2.md)): it changes the public API where v1 hid errors or could not grow. This file lists every breaking change, in the order they were merged. Keep it updated in the same PR as each breaking change.

## Import path

Replace `github.com/ordershift/ormshift` with `github.com/ordershift/ormshift/v2` in every import and in `go.mod`:

```sh
go get github.com/ordershift/ormshift/v2
# then, in every .go file:
#   "github.com/ordershift/ormshift"            -> "github.com/ordershift/ormshift/v2"
#   "github.com/ordershift/ormshift/schema"     -> "github.com/ordershift/ormshift/v2/schema"
#   … and the same for errs, migrations and dialects/*
```

v1 and v2 can live side by side in one build, so a large project can move package by package.

## Schema introspection returns errors

`DBSchema.HasTable` and `HasColumn` now return `(bool, error)`. In v1 a failed query returned `false`, so a lost connection looked like a missing table and a migration could try to create it again.

```go
// v1
if db.DBSchema().HasTable("user") {
    return nil
}

// v2
hasTable, err := db.DBSchema().HasTable("user")
if err != nil || hasTable {
    return err
}
```

`HasColumn` on a table that does not exist returns `false, nil`.

## Error messages

Errors from `schema.Table` and from `NewColumnsValues` now wrap the `errs` categories, so they can be checked with `errors.Is`. Their text changed:

| Call | v1 message | v2 message | Category |
|---|---|---|---|
| `SetPrimaryKey` twice | `primary key already set for table "t"` | `failed to set primary key in table "t": primary key already exists` | `ErrFailedTo`, `ErrAlreadyExists` |
| `SetPrimaryKey` with an unknown column | `primary key column "x" does not exist in table "t"` | `failed to set primary key in table "t": column "x" not found` | `ErrFailedTo`, `ErrNotFound` |
| `AddForeignKey` with an unknown column | `foreign key column "x" does not exist in table "t"` | `failed to add foreign key in table "t": column "x" not found` | `ErrFailedTo`, `ErrNotFound` |
| `AddUniqueConstraint` with an unknown column | `unique constraint column "x" does not exist in table "t"` | `failed to add unique constraint in table "t": column "x" not found` | `ErrFailedTo`, `ErrNotFound` |
| `NewColumnsValues` with different lengths | `failed to get columns values: columns len must be equal to values len` | `failed to get columns values: invalid lengths: 2 columns and 1 values` | `ErrFailedTo`, `ErrInvalid` |
| `Migrate` / `NewMigrator` when the database cannot be queried | `failed to migrate: failed to get applied migration names: <cause>` | `failed to migrate: failed to get applied migration names: failed to check table "__ormshift_migrations": <cause>` | `ErrFailedTo` |

The migrator messages (`failed to apply migration "M": …` and the like) keep their text and now also wrap `ErrFailedTo`.

`errs` has a new category, `ErrNotFound`, built with `errs.NotFound(label)`.

## SQLBuilder has CreateIndex and DropIndex

`DDLSQLBuilder` (and so `SQLBuilder`) gained `CreateIndex(table string, index schema.Index) string` and `DropIndex(table, index string) string`. Code that only calls the builders returned by the dialects needs no change; a type of your own that implements `SQLBuilder` must add both methods.

## Duplicate constraint names are rejected

`SetPrimaryKey`, `AddForeignKey`, `AddUniqueConstraint` and the new `AddIndex`/`AddUniqueIndex` return an `errs.ErrAlreadyExists` error when another constraint or index of the table already has the same name. In v1 two foreign keys to the same table silently got the same name (`FK_<table>_<toTable>`) and `CREATE TABLE` failed in the database. Name them apart with `Table.SetConstraintNaming`:

```go
_ = table.SetConstraintNaming(schema.ConstraintNaming{
    ForeignKey: func(table string, columns []string, _ string) string {
        return "FK_" + table + "_" + strings.Join(columns, "_")
    },
})
```

## Query building methods and QueryRow

`DMLSQLBuilder` (and so `SQLBuilder`) gained `SelectWith`, `InsertWith`, `UpdateWith`, `DeleteWith` and `UpsertWith`, and `SQLExecutor` gained `QueryRow` and `QueryRowContext`. `*sql.DB` and `*sql.Tx` already have them, so only types of your own that implement these interfaces must add the methods.

The older `Select`/`Insert`/`Update`/`Delete` and `…WithValues` methods are unchanged. SQL that you wrote by hand for conditions, ordering, offsets, `returning` or upserts can now be built:

```go
// v1: hand-written "where … is null and … in (…) order by … limit … offset …"
q, args := db.SQLBuilder().SelectWith(ormshift.SelectParams{
    Table:   "record",
    Columns: []string{"id", "key"},
    Where:   ormshift.And(ormshift.IsNull("deleted_at"), ormshift.In("type", 51, 52)),
    OrderBy: []ormshift.OrderBy{ormshift.Asc("key"), ormshift.Asc("id")},
    Limit:   50,
    Offset:  120,
})

// v1: hand-written "update … set n = n + 1 … returning n"
q, args = db.SQLBuilder().UpdateWith(ormshift.UpdateParams{
    Table:     "revision_counter",
    Set:       ormshift.ColumnsValues{"last_revision": ormshift.Increment(1)},
    Where:     ormshift.Eq("id", 1),
    Returning: []string{"last_revision"},
})
err := db.SQLExecutor().QueryRow(q, args...).Scan(&revision)

// v1: update, and insert when no row changed
q, args = db.SQLBuilder().UpsertWith(ormshift.UpsertParams{
    Table:           "record",
    Values:          values,
    ConflictColumns: []string{"id"},
})
```

## Migrations run in a transaction and are checksummed

- Each migration now runs, together with its record, inside a transaction. While it runs, `migrator.Database()` goes through that transaction. **Use `migrator.Database().SQLExecutor()` and `.DBSchema()`, never `migrator.Database().DB()`**, which bypasses the transaction. For statements that cannot run in a transaction, use `migrations.NewMigratorConfig().WithoutTransactions()`.
- Before applying a migration, the migrator runs its `Up` once in a dry run, against a schema in which nothing exists, to compute a checksum (see ADR 0009). `Up` must therefore be deterministic: do not pass values such as `time.Now()` as arguments, and do not cause side effects outside `migrator.Database()`. A migration that reads data is still applied, but gets no checksum.
- The control table gains a `checksum` column (`WithChecksumColumn` renames it). Tables created by v1 get the column added automatically; their migrations have no checksum.
- New: `Migrator.ValidateAppliedMigrations() []error` reports applied migrations that were edited afterwards:

```go
migrator, err := migrations.Migrate(db, migrations.NewMigratorConfig(), M0001{}, M0002{})
if problems := migrator.ValidateAppliedMigrations(); len(problems) > 0 {
    log.Fatal(errors.Join(problems...))
}
```

- `schema.NewDBSchema` accepts any `schema.Querier` (`*sql.DB` and `*sql.Tx` both work), so existing calls with a `*sql.DB` still compile.

## Connection strings

`ConnectionString` (and `Database.ConnectionString()`) changed format; opening a database with `ConnectionParams` works as before.

| Dialect | v1 | v2 |
|---|---|---|
| PostgreSQL | values written as they are | values with spaces, quotes or backslashes are quoted; `sslmode=disable` unless `Options` sets `sslmode` |
| SQL Server | `server=host\instance;port=…;user id=…;password=…;database=…` | `sqlserver://user:password@host:port/instance?database=…`, URL-escaped |
| SQLite | `file:db.db?_auth&_auth_user=…&_auth_pass=…&_locking=NORMAL` | `file:db.db` (the removed parameters had no effect with `modernc.org/sqlite`) |

New: `ConnectionParams.Options` (`url.Values`) passes extra driver parameters, e.g. `{"sslmode": {"require"}}` or `{"_pragma": {"foreign_keys(1)"}}`.

## SQL Server drops a column's default constraint

`AlterTableDropColumn` in SQL Server now drops the column's default constraint first, so a column added with `AlterTableAddColumn` (which creates one for `NOT NULL` columns) can be dropped again.
