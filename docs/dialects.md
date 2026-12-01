# Dialects

What each dialect generates and where they differ. Keep this file in sync with `dialects/<name>/*.go`: every row here must match an expected-SQL test.

| | PostgreSQL | SQLite | SQL Server |
|---|---|---|---|
| Package | `dialects/postgresql` | `dialects/sqlite` | `dialects/sqlserver` |
| `database/sql` driver | `github.com/lib/pq` | `modernc.org/sqlite` (pure Go) | `github.com/microsoft/go-mssqldb` |
| `Driver().Name()` | `postgres` | `sqlite` | `sqlserver` |
| Tested against a real database | in CI (`integration_test.go`, PostgreSQL 17) | always, in memory | in CI (`integration_test.go`, SQL Server 2022) |

## Column types

`ColumnTypeAsString` of each dialect. The zero value and unknown types fall back to the `default` branch.

| `schema.ColumnType` | PostgreSQL | SQLite | SQL Server |
|---|---|---|---|
| `Integer` | `BIGINT` | `INTEGER` | `BIGINT` |
| `Varchar` | `VARCHAR(size)` | `TEXT` (size ignored) | `VARCHAR(size)` |
| `Monetary` | `NUMERIC(17,2)` | `REAL` | `MONEY` |
| `Decimal` | `DOUBLE PRECISION` | `REAL` | `FLOAT` |
| `Decimal` with `Precision: p, Scale: s` | `NUMERIC(p,s)` | `NUMERIC(p,s)` (see below) | `DECIMAL(p,s)` |
| `DateTime` | `TIMESTAMP(6)` | `DATETIME` | `DATETIME2(6)` |
| `DateTimeOffSet` | `TIMESTAMPTZ(6)` | `DATETIME` | `DATETIMEOFFSET(6)` |
| `Date` | `DATE` | `DATE` | `DATE` |
| `Boolean` | `SMALLINT` | `INTEGER` | `BIT` |
| `Binary` | `BYTEA` | `BLOB` | `VARBINARY(MAX)` |
| default | `VARCHAR` | `TEXT` | `VARCHAR` |

- `Varchar` with `Size: 0` has no length limit: `VARCHAR` in PostgreSQL, `VARCHAR(MAX)` in SQL Server and `TEXT` in SQLite.
- `Decimal` without `Precision` is a floating-point type. With `Precision` (1 to `schema.MaxDecimalPrecision`, 38, the SQL Server limit) and `Scale` (0 to `Precision`) it is an exact decimal in PostgreSQL and SQL Server. `Table.AddColumns` rejects `Precision`/`Scale` on other types, a `Scale` greater than `Precision` and a `Precision` above 38 (`errs.ErrInvalid`); a column built alone with `NewColumn` (for `AlterTableAddColumn`) is not validated.
- SQLite has no exact decimal: `NUMERIC(p,s)` only gives the column NUMERIC affinity, so values are stored as `INTEGER` or `REAL` (exact up to about 15 significant digits) and trailing zeros are lost (`"1.6500"` is read back as `"1.65"`).
- `Date` is a date without time of day or time zone. In SQLite the driver writes a `time.Time` as text and reads it back as `time.Time`.

## Column definition

Order of the parts, per dialect (`columnDefinition` in each `builder.go`):

| Dialect | Definition |
|---|---|
| PostgreSQL | `"name" TYPE [NOT NULL] [DEFAULT expr] [CHECK (expr)]`; with `AutoIncrement`, the type is replaced by `BIGSERIAL` |
| SQLite | `"name" TYPE [NOT NULL] [AUTOINCREMENT] [DEFAULT expr] [CHECK (expr)]` |
| SQL Server | `[name] TYPE [NOT NULL] [IDENTITY (1, 1)] [DEFAULT expr] [CHECK (expr)]` |

`Default` and `Check` are raw SQL expressions, copied as they are. They are not quoted nor validated.

### Auto-increment

- **PostgreSQL:** `BIGSERIAL`, whatever the declared type.
- **SQL Server:** `IDENTITY (1, 1)`.
- **SQLite:** only works as `INTEGER PRIMARY KEY AUTOINCREMENT`. `CreateTable` writes `"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT` inline, with no separate `PRIMARY KEY` constraint, for the first auto-increment `Integer` column that is part of the primary key, or of the table when it has no primary key. A composite primary key that contains that column is therefore left out: the column alone is unique, so the composite stays unique too (issue #23). An auto-increment column outside an existing primary key, or of another type, still gets a plain `AUTOINCREMENT`, which SQLite rejects.

## CREATE TABLE

```
CREATE TABLE <table> (<columns>, CONSTRAINT <PK_table> PRIMARY KEY (<cols>),
  CONSTRAINT <FK_from_to> FOREIGN KEY (<cols>) REFERENCES <to> (<cols>),
  CONSTRAINT <UC_table_cols> UNIQUE (<cols>));
```

- Default names: `PK_<table>`, `FK_<fromTable>_<toTable>` and `UC_<table>_<col1>_<col2>…`. `Table.SetConstraintNaming` changes the format per type, or gives exact names, for the constraints already added and the next ones (issue #7). Two constraints or indexes of a table cannot share a name (case-insensitive): adding the second returns `errs.ErrAlreadyExists`, e.g. two foreign keys to the same table with the default format.
- The generic builder separates parts with `,` and constraints with `, `; SQLite joins every part with `,`. Both are valid SQL; the tests pin the exact text.
- Indexes are not part of `CREATE TABLE`; see [Indexes](#indexes).

## Indexes

`Table.AddIndex(cols...)` and `AddUniqueIndex(cols...)` describe indexes (default names `IX_<table>_<cols>` and `UX_<table>_<cols>`); create each one after the table, with `CreateIndex`. Both statements are idempotent, so migrations can run them again:

| Dialect | `CreateIndex(table, index)` | `DropIndex(table, name)` |
|---|---|---|
| PostgreSQL, SQLite | `CREATE [UNIQUE ]INDEX IF NOT EXISTS "ix" ON "t" ("a","b");` | `DROP INDEX IF EXISTS "ix";` |
| SQL Server | `IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name = N'ix' AND object_id = OBJECT_ID(N'[t]')) CREATE [UNIQUE ]INDEX [ix] ON [t] ([a],[b]);` | `DROP INDEX IF EXISTS [ix] ON [t];` |

- In PostgreSQL and SQLite an index name is unique in the whole schema/database, not per table; the default names include the table to avoid clashes.
- `IF NOT EXISTS` only looks at the name: an existing index with the same name and other columns is kept as it is.
- `DROP INDEX IF EXISTS … ON` needs SQL Server 2016 or later.
- SQL Server cannot index a `VARCHAR(MAX)` column (a `Varchar` without `Size`), and an index key is limited to 900 bytes (1,700 for nonclustered indexes): give indexed text columns a `Size`.

## ALTER TABLE

- `AlterTableAddColumn(table, column)` → `ALTER TABLE <t> ADD COLUMN <definition>[ DEFAULT <value>];` in PostgreSQL and SQLite, and `ALTER TABLE <t> ADD <definition>…;` in SQL Server, which does not accept the `COLUMN` keyword.
- When the column is `NotNull` and has no `Default`, a default is added so that existing rows get a value:

| Type | Default |
|---|---|
| `Integer`, `Boolean` | `0` |
| `Monetary`, `Decimal` | `0.0` |
| `DateTime` | `'1900-01-01 00:00:00.000000'` |
| `DateTimeOffSet` | `'1900-01-01 00:00:00.000000 +00:00'` |
| `Date` | `'1900-01-01'` |
| others | `''` |

- `AlterTableDropColumn(table, column)` → `ALTER TABLE <t> DROP COLUMN <c>;`. In SQL Server it first drops the column's default constraint, if any: `ADD … DEFAULT` creates one with a generated name, and SQL Server refuses to drop a column that has one.

## Queries

The query methods take a params struct and return the SQL and the arguments, already converted by the dialect. Values are always placeholders `@p1, @p2…` in the order they appear (`$1, $2…` in PostgreSQL); `ormshift.SQLWriter` builds them.

| Method | Params |
|---|---|
| `SelectWith` | `Table`, `Columns` (empty: `*`), `Where`, `OrderBy` (`Asc`, `Desc`), `Limit`, `Offset` |
| `InsertWith` | `Table`, `Values` (empty: `default values`), `Returning` |
| `UpdateWith` | `Table`, `Set` (plain values, `Increment(by)`, `Raw(sql)`), `Where`, `Returning` |
| `DeleteWith` | `Table`, `Where`, `Returning` |
| `UpsertWith` | `Table`, `Values`, `ConflictColumns`, `UpdateColumns` (nil: every other column; empty: keep the row), `Returning` |

### Conditions

| Function | SQL |
|---|---|
| `Eq(c, v)`, `Ne`, `Gt`, `Ge`, `Lt`, `Le`, `Like(c, pattern)` | `"c" = @p1`, `<>`, `>`, `>=`, `<`, `<=`, `like` |
| `Eq(c, nil)`, `Ne(c, nil)` (also nil pointers) | `"c" is null`, `"c" is not null` |
| `IsNull(c)`, `IsNotNull(c)` | `"c" is null`, `"c" is not null` |
| `In(c, v1, v2)`, `NotIn(…)` | `"c" in (@p1, @p2)`; an empty list is `1 = 0` (`NotIn`: `1 = 1`) |
| `And(…)`, `Or(…)` | `(a and b)`, `(a or b)`; nil conditions are skipped, one condition has no parentheses, none is `1 = 1` (`And`) or `1 = 0` (`Or`) |
| `Not(c)` | `not (…)` |
| `RawCondition(sql, args…)` | `sql` as it is, with its own named arguments (do not name them `p1`, `p2`…) |

A nil `Where` means every row, as in SQL: an `UpdateWith` or `DeleteWith` without `Where` changes the whole table.

### Differences per dialect

| | PostgreSQL | SQLite | SQL Server |
|---|---|---|---|
| `Limit: 50, Offset: 120` | ` limit 50 offset 120` | ` limit 50 offset 120` | ` offset 120 rows fetch next 50 rows only` |
| `Offset` without `Limit` | ` offset 10` | ` limit -1 offset 10` | ` offset 10 rows` |
| `Limit`/`Offset` without `OrderBy` | as above | as above | ` order by (select null)` first (row order undefined) |
| `Returning: ["id"]` | ` returning "id"` at the end | ` returning "id"` at the end | `output inserted.[id]` before `values`/`where` (`deleted.` in a delete) |
| Upsert | `insert … on conflict ("k") do update set "c" = excluded."c"` (`do nothing` without update columns) | same as PostgreSQL | `merge into [t] with (holdlock) as target using (values (…)) as source (…) on target.[k] = source.[k] when matched then update set … when not matched then insert … [output inserted.…];` |

- `Returning` needs SQLite 3.35 (included in `modernc.org/sqlite`). Read returned columns with `SQLExecutor.Query` or `QueryRow`.
- With `do nothing` (PostgreSQL, SQLite), a conflicting row returns nothing even with `Returning`.
- `ConflictColumns` must match a primary key or unique constraint in PostgreSQL and SQLite.
- `Increment(0)` writes `"c" = "c" + @p1`: it changes nothing but still locks the row inside a transaction.
- `UpdateWith` with an empty `Set` produces invalid SQL; the database rejects it.

## DML with equality conditions

The older methods are kept. The generic builder writes DML in lowercase and DDL in uppercase. Every method has a plain version (returns only SQL with `@column` placeholders) and a `…WithValues` version (returns SQL and arguments already converted by the dialect).

| Method | SQL |
|---|---|
| `Insert(t, cols)` | `insert into "t" ("a","b") values (@a,@b)` |
| `Update(t, cols, where)` | `update "t" set "a" = @a,"b" = @b where "id" = @id` |
| `Delete(t, where)` | `delete from "t" where "id" = @id` |
| `Select(t, cols, where)` | `select "a","b" from "t" where "id" = @id` |
| `SelectWithPagination(sql, size, page)` | see [Pagination](#pagination) |

- `where` conditions are always `column = @column`, joined with ` and `; a `nil` value never matches (`= NULL`). Use [Queries](#queries) for anything else.
- Without `where`, `Update`, `Delete` and `Select` end with a trailing space (`select "a" from "t" `). Callers that append text rely on it.
- `…WithValues` sorts columns and arguments by name (`ColumnsValues.ToColumns` / `ToNamedArgs`), so the output is deterministic.
- In `UpdateWithValues`, `values` must contain the `set` columns and the `where` columns.

## Identifier quoting

| Dialect | Quote | Escape |
|---|---|---|
| PostgreSQL, SQLite | `"name"` | `"` → `""` |
| SQL Server | `[name]` | `]` → `]]` |

Every table, column and constraint name in generated SQL goes through `QuoteIdentifier` ([ADR 0006](decisions/0006-quote-identifiers.md)). Quoted identifiers are case-sensitive in PostgreSQL: a table created as `"User"` is not `user`.

## Parameters

`InteroperateSQLCommandWithNamedArgs(sql, args...)` converts the portable `@name` placeholders ([ADR 0002](decisions/0002-named-parameters-as-portable-placeholders.md)):

| Dialect | SQL | Arguments |
|---|---|---|
| PostgreSQL | `@name` → `$n`, where `n` is the position of the argument with that name (case-insensitive); unknown `@names` are left as they are | plain values; booleans become `int` 1/0 (the column is `SMALLINT`) |
| SQLite, SQL Server | unchanged | the `sql.NamedArg` values themselves |

- PostgreSQL converts `bool`, `*bool` (a `nil` pointer stays `NULL`) and any `driver.Valuer` whose value is a `bool`, such as a valid `sql.NullBool`. A `nil` pointer to a type whose `Value` method has a value receiver (e.g. a `nil` `*decimal.Decimal`) becomes `NULL` without calling `Value`, as `database/sql` does. Other values, and a `Valuer` that fails, are passed unchanged.
- A literal `@` in SQL text followed by an identifier (for example inside a string) is also treated as a placeholder in PostgreSQL when an argument with that name exists.

## Pagination

For any offset, use `SelectWith` with `Limit` and `Offset` ([Queries](#queries)). `SelectWithPagination(sql, size, number)` appends to an existing `select`. `size == 0` returns the SQL unchanged; `number` starts at 1.

| Dialect | Appended text |
|---|---|
| PostgreSQL, SQLite | ` LIMIT size` and, when `number > 1`, ` OFFSET size*(number-1)` |
| SQL Server | `[ ORDER BY (SELECT NULL)] OFFSET size*(number-1) ROWS FETCH NEXT size ROWS ONLY` |

SQL Server only accepts `OFFSET … FETCH` after an `ORDER BY`. When `sql` has none (case-insensitive search for `order by`), `ORDER BY (SELECT NULL)` is added, which makes the statement valid but leaves the row order undefined: write your own `order by` for stable pages. Only multiples of the page size can be skipped.

## Connection strings

| Dialect | `ConnectionString(params)` |
|---|---|
| PostgreSQL | `host=<Host or localhost> port=<Port or 5432> user=<User> password=<Password> dbname=<Database> sslmode=disable [<option>=<value>…]` |
| SQLite | `:memory:` (with options: `file::memory:?<options>`) when `InMemory`; otherwise `file:<Database>.db[?<options>]` |
| SQL Server | `sqlserver://<User>:<Password>@<Host or localhost>[:<Port>][/<Instance>]?database=<Database>[&<options>]` |

- `ConnectionParams.Options` (`url.Values`) adds driver parameters: `{"sslmode": {"require"}}` (replaces the default `sslmode=disable`), `{"encrypt": {"disable"}}`, `{"_pragma": {"foreign_keys(1)", "busy_timeout(5000)"}}`.
- PostgreSQL values that are empty or have white space, `'` or `` are quoted (`password='a b\x27c'`). SQL Server uses the URL format of go-mssqldb, so user, password and options are URL-escaped. SQLite options are URL-encoded.
- SQLite has no users: `User` and `Password` are ignored. (v1 wrote `_auth…` and `_locking` parameters from `mattn/go-sqlite3`, which `modernc.org/sqlite` silently ignores.)
- Each new connection to `:memory:` is a different, empty database. `OpenDatabase` does not limit the pool: when one in-memory database must be shared by a transaction and other queries, call `db.DB().SetMaxOpenConns(1)`.
- `Instance` is only used by SQL Server; `InMemory` only by SQLite.

## Introspection

`DBSchema` runs two queries per dialect (`dialects/<name>/schema.go`):

| Dialect | Table names | Columns of a table |
|---|---|---|
| PostgreSQL | `information_schema.tables`, base tables outside `pg_catalog` and `information_schema` | `SELECT * FROM <t> WHERE 1=0` + `rows.ColumnTypes()` |
| SQLite | `sqlite_master` where `type = 'table'` | same |
| SQL Server | `sys.tables` without system objects (`is_ms_shipped = 0`, no `microsoft_database_tools_support`) | same |

`HasTable` and `HasColumn` compare names case-insensitively and return `(bool, error)`: a failed query is an error, never `false`. `HasColumn` on a missing table is `false, nil`.

## Adding a dialect

1. Create `dialects/<name>/` with `driver.go` (blank import of the driver, `Driver()`, `Name`, `ConnectionString`, `SQLBuilder`, `DBSchema`), `builder.go` (wrap `internal.NewGenericSQLBuilder` and pass only the hooks that differ) and `schema.go` (introspection queries).
2. Implement `ColumnTypeAsString` for every `schema.ColumnType`.
3. Copy the test files of an existing dialect and adapt every expected SQL string.
4. Add the package to `layer()` in `tools/docgen/packages.go` (it already matches `dialects/*`), a column to every table in this file, the README “Supported dialects” table, the scopes in CONTRIBUTING.md and an ADR.

## Adding a builder feature

1. Add the method to `DDLSQLBuilder` or `DMLSQLBuilder` (a breaking change for external implementations of `SQLBuilder`: `feat!:`).
2. Implement it in `internal/builder_generic.go` when the SQL is the same, and delegate from each dialect; otherwise implement it per dialect.
3. Test the generic builder in `internal/builder_generic_test.go` and the exact SQL of each dialect in its `builder_test.go`. When possible, also execute it against SQLite.
4. Document it in this file and in the README.
