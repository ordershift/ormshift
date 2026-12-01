# 0002. Use `@name` named parameters as the portable placeholder format

- Status: Accepted (reconstructed from the code)
- Date: 2026-01-24

## Context

Each driver expects a different placeholder: `lib/pq` uses positional `$1, $2…`, while `modernc.org/sqlite` and `go-mssqldb` accept named `@name` arguments (`sql.NamedArg`). Callers that write SQL by hand need one format that works everywhere.

## Decision

- Generated and handwritten SQL use `@column` placeholders, and values are passed as `sql.NamedArg`.
- `SQLBuilder.InteroperateSQLCommandWithNamedArgs(sql, args...)` converts both to what the dialect driver expects. PostgreSQL rewrites `@name` to `$n` (by argument position, case-insensitive) and unwraps the values; SQLite and SQL Server keep the SQL and pass the `sql.NamedArg` values.
- The `…WithValues` methods call it, so their results can be passed directly to `SQLExecutor`.
- PostgreSQL also converts `bool` to `int` 0/1, because `Boolean` columns are `SMALLINT` there.

## Consequences

- Consumers can write portable SQL for what the builder does not generate, as long as they use `QuoteIdentifier` and `@name`.
- The PostgreSQL conversion is a regular expression over the SQL text: an `@word` inside a string literal is replaced if an argument has that name.
- Value conversions live in one function per dialect; new conversions (`*bool`, `driver.Valuer`) go there.
- A MySQL dialect would need `?` placeholders and ordered values, which this design already allows.
