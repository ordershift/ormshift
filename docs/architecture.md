# Architecture

How the code is organized today, which dependency rules apply and where to put new code.

## Overview

ormshift separates **describing** a schema, **generating** SQL and **executing** it:

- `schema` describes tables (columns, primary key, foreign keys, unique constraints) and introspects an open database (`DBSchema.HasTable`, `HasColumn`).
- `SQLBuilder` turns those descriptions, and column/value maps, into SQL text plus driver-ready arguments. It never touches the database.
- `SQLExecutor` runs the SQL. Today it is the `*sql.DB` itself.
- `DatabaseDriver` bundles, per dialect, the `database/sql` driver name, the connection string, the `SQLBuilder` and the `DBSchema` queries.
- `migrations` applies ordered `Up`/`Down` steps and records the applied ones in a table.

```
builder.go               SQLBuilder = DDLSQLBuilder + DMLSQLBuilder + QuoteIdentifier; ColumnsValues
database.go              ConnectionParams, DatabaseDriver, Database, OpenDatabase
executor.go              SQLExecutor (Exec/Query and their Context variants)
errs/                    sentinel errors and helpers (FailedTo, Nil, Invalid, AlreadyExists, NotFound)
schema/                  Table, Column, PrimaryKey, ForeignKey, UniqueConstraint, DBSchema
internal/                genericSQLBuilder: the SQL shared by every dialect, with three hooks
internal/testutils/      assertions, fake drivers, fake tables and migrations (tests only)
dialects/postgresql/     driver, builder and introspection queries for PostgreSQL (lib/pq)
dialects/sqlite/         driver, builder and introspection queries for SQLite (modernc.org/sqlite)
dialects/sqlserver/      driver, builder and introspection queries for SQL Server (go-mssqldb)
migrations/              Migration, Migrator, MigratorConfig, Migrate
tools/docgen/            generator of the generated sections of this documentation
```

## Layers

Packages form layers. A package only imports packages of **strictly lower** layers, so packages of the same layer never import each other. `go run ./tools/docgen` checks this (function `layer` in `tools/docgen/packages.go`).

| Layer | Packages | Role |
|---|---|---|
| 5. Test utilities | `internal/testutils` | assertions, fakes and fixtures used only by `_test.go` files |
| 4. Dialects | `dialects/postgresql`, `dialects/sqlite`, `dialects/sqlserver` | one `DatabaseDriver` per database; the only place that imports a driver |
| 3. Generic builder and migrations | `internal`, `migrations` | SQL shared by all dialects; dialect-agnostic migrations |
| 2. Core API | `ormshift` (root) | interfaces (`SQLBuilder`, `DatabaseDriver`, `SQLExecutor`), `Database`, `ColumnsValues` |
| 1. Schema model | `schema` | table description and introspection |
| 0. Errors | `errs` | sentinel errors and helpers |

## Dependency rules

1. **Lower layers only.** The core never imports a dialect, dialects never import each other, and `migrations` does not import `internal` nor any dialect: it works with whatever `Database` it receives.
2. **No cycles.** The compiler already prevents them. If a type is needed both ways, move it to a lower layer (usually `schema` or the root).
3. **Drivers stay in their dialect.** A `database/sql` driver is registered with a blank import in `dialects/<name>/driver.go`. Consumers pull only the drivers of the dialects they import.
4. **Minimal dependencies.** Besides the three drivers, there are none. A new dependency needs a reason in the PR and, if structural, an ADR in [decisions/](decisions/).
5. **`internal` is private.** Go forbids importing `internal/...` from other modules, so consumers only see the root, `schema`, `errs`, `migrations` and `dialects/*`.

## How a call flows

```go
db, err := ormshift.OpenDatabase(sqlite.Driver(), ormshift.ConnectionParams{InMemory: true})
q, args := db.SQLBuilder().InsertWithValues("product", ormshift.ColumnsValues{"id": 1, "name": "X"})
_, err = db.SQLExecutor().Exec(q, args...)
```

1. `sqlite.Driver()` creates the dialect driver and its builder.
2. `OpenDatabase` builds the connection string, calls `sql.Open(driver.Name(), …)` and creates the `DBSchema` with the dialect introspection queries. `sql.Open` does not connect: an unreachable database only fails on first use.
3. `InsertWithValues` sorts the columns by name, writes `insert into "product" ("id","name") values (@id,@name)` and calls the dialect `InteroperateSQLCommandWithNamedArgs`, which converts the placeholders and arguments to what the driver expects ([ADR 0002](decisions/0002-named-parameters-as-portable-placeholders.md)).
4. The caller executes the result with `SQLExecutor`.

## How a dialect is built

Every dialect builder wraps a `genericSQLBuilder` (from `internal.NewGenericSQLBuilder`) and delegates to it, overriding only what differs ([ADR 0001](decisions/0001-generic-builder-with-dialect-delegation.md)):

| Hook passed to `NewGenericSQLBuilder` | What it customizes | PostgreSQL | SQLite | SQL Server |
|---|---|---|---|---|
| `ColumnDefinitionFunc` | column definition in `CREATE TABLE` / `ALTER TABLE ADD COLUMN` | own | own | own |
| `QuoteIdentifierFunc` | identifier quoting | generic `"x"` | generic `"x"` | own `[x]` |
| `InteroperateSQLCommandWithNamedArgsFunc` | placeholders and argument values | own (`$n`, `bool` → 0/1) | generic (`sql.NamedArg`) | generic (`sql.NamedArg`) |
| option `WithLimitOffset` | limit and offset of `SelectWith` | generic (`limit`, `offset`) | own (`limit -1` for an offset alone) | own (`offset … rows fetch next …`) |
| option `WithOutputClause` | where `InsertWith`/`UpdateWith`/`DeleteWith` return columns | `returning` | `returning` | `output inserted.…` |

Methods each dialect overrides completely instead of delegating:

- SQLite: `CreateTable` (inline `INTEGER PRIMARY KEY AUTOINCREMENT` for the auto-increment integer key).
- SQL Server: `AlterTableAddColumn` (`ADD` without `COLUMN`), `UpsertWith` (`MERGE`), `SelectWithPagination` (`OFFSET … ROWS FETCH NEXT … ROWS ONLY`) and `QuoteIdentifier`.
- All three: `ColumnTypeAsString`, because the generic one only returns a placeholder (`<<TYPE_n>>`).

The details per dialect are in [dialects.md](dialects.md).

## Migrations

- `migrations.Migrate(db, config, m1, m2, …)` creates a `Migrator`, adds the migrations in order and applies the pending ones. `NewMigrator` creates the control table (`__ormshift_migrations` by default, with `name` as primary key and `applied_at`) when it does not exist, and loads the applied names.
- A migration is any type with `Up(*Migrator) error` and `Down(*Migrator) error`. Its identity is the name of its Go type, the same for `M{}` and `&M{}` (`nameOf` in `migrations/migrator.go`, [ADR 0003](decisions/0003-migration-identity-by-type-name.md)). `Add` ignores a second migration with the same name (case-insensitive).
- `ApplyAllMigrations` runs `Up` and records the name and a checksum; `RevertLastAppliedMigration` runs `Down` of the last applied migration, in list order, and deletes its record.
- Each `Up`/`Down` runs with its record in **one transaction** (`MigratorConfig.WithoutTransactions` turns it off). While it runs, `migrator.Database()` is a copy of the database (`Database.WithExecutor`) whose `SQLExecutor` is the `*sql.Tx` and whose `DBSchema` queries through it (`DBSchema.WithQuerier`). Migrations must use it, not `Database().DB()`.
- **Checksums** ([ADR 0009](decisions/0009-migration-transactions-and-checksums.md)): before applying, the migrator runs `Up` against a `*sql.DB` whose driver only records commands (`migrations/dry_run.go`) and a `schema.NewEmptyDBSchema()` in which nothing exists, and stores the SHA-256 of the commands and arguments. `ValidateAppliedMigrations` repeats that and returns one error per migration edited after being applied (issue #10). A migration that reads data cannot run in the dry run and gets no checksum.
- Migrations are idempotent by convention: use `migrator.Database().DBSchema()` to check tables and columns before changing them.
- `MigratorConfig` changes the control table and column names (`WithTableName`, `WithColumnNames`, `WithMigrationNameMaxLength`).

## Where to put new code

| Kind of code | Place |
|---|---|
| New condition (`Between`, …) | `condition.go` in the root package, written through `SQLWriter` |
| New query option | `query_params.go` (params structs) and `internal/builder_query.go` |
| New SQL that is the same in every dialect | `internal/builder_generic.go`, plus a delegating method in each dialect and, if public, in `DDLSQLBuilder`/`DMLSQLBuilder` |
| SQL that differs per dialect | the dialect `builder.go` (or a new hook in `NewGenericSQLBuilder` when two or more dialects share it) |
| New column type | `schema.ColumnType` + `ColumnTypeAsString` of every dialect + the `AlterTableAddColumn` default |
| New table element (check, …) | `schema/<element>.go` + `Table` methods + `CreateTable` of the generic builder and of SQLite |
| Introspection | `schema/schema.go` (`DBSchema`) and the queries in `dialects/<name>/schema.go` |
| New dialect | `dialects/<name>/` with `driver.go`, `builder.go`, `schema.go` and tests (checklist in [dialects.md](dialects.md#adding-a-dialect)) |
| Migration features | `migrations/` |
| Test helpers | `internal/testutils` |
| Development tools | `tools/<name>` |

## Packages

<!-- docgen:packages:start -->

_Generated by `go run ./tools/docgen`. Do not edit by hand._

| Package | Code | Tests | Coverage | Imports | Imported by |
|---|---:|---:|---:|---|---|
| `ormshift` | 629 | 670 | 100.0% | errs, schema | postgresql, sqlite, sqlserver, internal, testutils, migrations |
| `dialects/postgresql` | 323 | 542 | 100.0% | ormshift, internal, schema | testutils |
| `dialects/sqlite` | 311 | 718 | 99.0% | ormshift, internal, schema | testutils |
| `dialects/sqlserver` | 369 | 496 | 98.5% | ormshift, internal, schema | testutils |
| `errs` | 50 | 57 | 100.0% | — | ormshift, migrations, schema |
| `internal` | 482 | 320 | 98.7% | ormshift, schema | postgresql, sqlite, sqlserver |
| `internal/testutils` | 727 | 0 | no tests | ormshift, postgresql, sqlite, sqlserver, migrations, schema | — |
| `migrations` | 502 | 602 | 96.4% | ormshift, errs, schema | testutils |
| `schema` | 611 | 489 | 98.5% | errs | ormshift, postgresql, sqlite, sqlserver, internal, testutils, migrations |

<!-- docgen:packages:end -->

## Dependency graph

<!-- docgen:graph:start -->

_Generated by `go run ./tools/docgen`. Do not edit by hand._ Arrows point to the imported package. Edges implied by transitivity are omitted; the full list is in the package table.

```mermaid
flowchart TD
  subgraph g0["test utilities"]
    p6["testutils<br/>727 lines"]
  end
  subgraph g1["dialects"]
    p1["postgresql<br/>323 lines"]
    p2["sqlite<br/>311 lines"]
    p3["sqlserver<br/>369 lines"]
  end
  subgraph g2["generic builder and migrations"]
    p5["internal<br/>482 lines"]
    p7["migrations<br/>502 lines"]
  end
  subgraph g3["core API"]
    p0["ormshift<br/>629 lines"]
  end
  subgraph g4["schema model"]
    p8["schema<br/>611 lines"]
  end
  subgraph g5["errors"]
    p4["errs<br/>50 lines"]
  end
  p0 --> p8
  p1 --> p5
  p2 --> p5
  p3 --> p5
  p5 --> p0
  p6 --> p1
  p6 --> p2
  p6 --> p3
  p6 --> p7
  p7 --> p0
  p8 --> p4
```

<!-- docgen:graph:end -->
