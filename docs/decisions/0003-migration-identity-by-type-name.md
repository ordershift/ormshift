# 0003. Identify migrations by their Go type name

- Status: Accepted (reconstructed from the code and from #20)
- Date: 2026-01-24

## Context

The migrator must know which migrations were already applied to a database. Options were an explicit `Name()`/version method, a numeric version, or the Go type name.

## Decision

- A migration is any type with `Up(*Migrator) error` and `Down(*Migrator) error`; there is no `Name()` method.
- Its identity is `reflect.TypeOf(migration).Name()`. It is stored in the control table (`__ormshift_migrations` by default, `name` as primary key, plus `applied_at` in UTC).
- The order is the order in which migrations are passed to `Migrate`/`Add`. `Add` ignores a migration whose name already exists, case-insensitively (#20).

## Consequences

- Migrations are short to write: a `struct{}` with two methods.
- **Renaming a type re-runs the migration** on databases that recorded the old name. Applied migrations must never be renamed (issue #10 discusses immutability).
- **Pointer migrations have an empty name** (`reflect.TypeOf(&M{}).Name() == ""`), so they collide with each other. Migrations must be value types until this is handled.
- Two migrations with the same type name in different packages collide.
- Changing how the name is computed requires a data migration of the control table and a new ADR.
