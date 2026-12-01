# 0007. Use the pure Go SQLite driver (`modernc.org/sqlite`)

- Status: Accepted (reconstructed from PR #1, “free CGO dependency”)
- Date: 2026-01-13

## Context

The usual SQLite driver for Go, `mattn/go-sqlite3`, needs CGO and a C compiler. That complicates builds on Windows and in CI, and SQLite is the database that ormshift tests run against.

## Decision

Use `modernc.org/sqlite` (formerly `cznic/sqlite`), a translation of SQLite to Go, registered as the `sqlite` driver.

## Consequences

- `go test ./...` works anywhere without a C toolchain, and consumers can cross-compile.
- The driver is slower than the C version and adds large indirect dependencies (`modernc.org/libc`…), which is acceptable for a library whose focus is portability.
- Connection string parameters differ from `mattn/go-sqlite3`. The current SQLite connection string still uses `mattn`-style `_auth…`/`_locking` parameters; whether they have any effect with `modernc` must be verified (see [status.md](../status.md#attention-points)).
