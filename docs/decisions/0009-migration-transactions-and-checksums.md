# 0009. Run each migration in a transaction and checksum it with a dry run

- Status: Accepted
- Date: 2026-12-01

## Context

- A migration that failed halfway left its partial changes and was not recorded, so the next run started from an unknown state.
- An applied migration could be edited afterwards without any warning: the migrator only looks at names ([ADR 0003](0003-migration-identity-by-type-name.md)), so the edit never runs (issue #10).
- Issue #10 proposed recording the commands a migration runs, hashing them and comparing the hash later by running the migration again without executing it. Migrations, however, are idempotent by convention: `Up` checks `HasTable`/`HasColumn` and may do nothing when the schema already exists, so a hash of what actually ran depends on the state of the database.

## Decision

- **Transactions:** the migrator runs each `Up`/`Down`, with the insert or delete of its record, in one transaction. `Migrator.Database()` returns, while it runs, a copy of the database (`Database.WithExecutor`) whose executor is the `*sql.Tx` and whose schema queries through it (`DBSchema.WithQuerier`). `MigratorConfig.WithoutTransactions` turns this off for statements that cannot run in a transaction.
- **Checksums:** before applying, the migrator runs `Up` once more in a dry run: `Migrator.Database()` then has a `*sql.DB` opened on a private driver that records every `Exec` and fails every query, and `schema.NewEmptyDBSchema()`, in which nothing exists. The SHA-256 of the recorded commands and arguments is stored in a new `checksum` column of the control table. Because the dry run always starts from "nothing exists", the checksum does not depend on the real database.
- `Migrator.ValidateAppliedMigrations()` recomputes the checksums of the applied migrations and returns one error per difference; the caller decides what to do.
- A migration that reads data fails in the dry run: it is still applied, without a checksum, and is not validated. Control tables created by v1 get the `checksum` column added; their migrations have no checksum and are not validated.

## Consequences

- A failing migration leaves no partial schema (in databases with transactional DDL: PostgreSQL, SQL Server, SQLite) and is retried cleanly.
- Edited migrations are detected, as long as the edit changes the SQL or the arguments the migration sends. Changes that produce the same SQL in a dialect (e.g. a `Varchar` size in SQLite) are not differences.
- `Up` runs twice for each new migration (dry run, then real run): it must be deterministic and free of side effects outside `migrator.Database()`. A value like `time.Now()` passed as an argument changes the checksum every time.
- Migrations that use `Database().DB()` directly bypass both the transaction and the dry run; the dry run could then even execute statements for real. The documentation tells migrations to use `SQLExecutor()` and `DBSchema()` only.
