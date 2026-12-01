# 0001. Generate SQL with a generic builder that dialects wrap and override

- Status: Accepted (reconstructed from the code and from “Restructuring the project (#2)”)
- Date: 2026-01-24

## Context

Most SQL is the same in SQLite, PostgreSQL and SQL Server (`insert`, `update`, `delete`, `select`, `CREATE TABLE` with constraints). The differences are small and local: column types, auto-increment, identifier quoting, placeholders and pagination. Copying the whole builder per dialect would multiply every fix by three.

## Decision

- `internal.NewGenericSQLBuilder` implements the whole `SQLBuilder` once.
- It accepts three optional hooks for the most common differences: `ColumnDefinitionFunc`, `QuoteIdentifierFunc` and `InteroperateSQLCommandWithNamedArgsFunc`. A `nil` hook uses the generic behaviour.
- Each dialect builder holds a `generic` builder, delegates every method to it and overrides only the methods that differ (SQLite `CreateTable`, SQL Server `SelectWithPagination`, every `ColumnTypeAsString`).
- The generic builder lives in `internal/`, so other modules cannot depend on it.

## Consequences

- A fix in shared SQL lands in every dialect at once; a dialect difference stays inside that dialect.
- Every dialect still lists every method (most of them one-line delegations). Adding a method to `SQLBuilder` means touching the generic builder and the three dialects.
- The generic `ColumnTypeAsString` returns a placeholder (`<<TYPE_n>>`); a dialect must always implement its own.
- Because shared SQL is the default, a dialect can silently inherit SQL it does not accept (for example `ADD COLUMN` in SQL Server). Expected-SQL tests per dialect must be written against the database documentation, not copied from the generic output.
