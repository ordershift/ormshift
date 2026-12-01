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
