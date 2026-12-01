# 0006. Quote every identifier instead of restricting names

- Status: Accepted (reconstructed from “refactor: replace table column name limitations by quoting (#5)”)
- Date: 2026-01-28

## Context

Table and column names were wrapped in `TableName`/`ColumnName` types that restricted which characters were allowed, to avoid reserved words and SQL injection through identifiers. The restriction blocked legitimate names (such as `user`, a reserved word in PostgreSQL and SQL Server) and still did not cover every dialect.

## Decision

- Names are plain strings. Every identifier in generated SQL goes through `SQLBuilder.QuoteIdentifier`.
- PostgreSQL and SQLite use `"name"` and escape `"` as `""`; SQL Server uses `[name]` and escapes `]` as `]]`.
- `QuoteIdentifier` is public so that handwritten SQL can quote the same way.

## Consequences

- Any name works, including reserved words, and identifiers cannot break out of the quotes.
- In PostgreSQL, quoted names are case-sensitive: `"User"` and `user` are different tables. Schema introspection compares names case-insensitively, which hides that difference.
- `Default` and `Check` expressions are still raw SQL and are not quoted; they must reference columns in a way the database accepts.
