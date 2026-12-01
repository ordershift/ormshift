# 0005. Build errors from sentinel categories in the `errs` package

- Status: Accepted (reconstructed from “refactor: improve error handling pattern (#13)”)
- Date: 2026-02-24

## Context

Errors were plain strings, so callers could not tell a missing dependency from a failed operation without comparing messages.

## Decision

- `errs` declares sentinel errors (`ErrInvalid`, `ErrNil`, `ErrFailedTo`, `ErrAlreadyExists`) and helpers that wrap them with context (`Invalid`, `Nil`, `FailedTo`, `AlreadyExists`).
- `FailedTo(action, cause)` wraps both the sentinel and the cause, so `errors.Is` works for either.
- Each operation has an unexported helper (`failedToOpenDatabase`, `failedToMigrate`…) that adds its action, keeping messages uniform: `failed to open database: database driver cannot be nil`.

## Consequences

- Callers can branch with `errors.Is(err, errs.ErrNil)` and still get readable messages.
- Messages are part of the tested behaviour (`AssertErrorMessage`); changing the wording breaks tests and possibly consumers that compare strings.
- Some code written before or alongside this change still uses `fmt.Errorf` without a sentinel (`schema/table.go`, `migrations/migrator.go`); it should be migrated when touched.
