# AGENTS.md

Guide for AI agents (and people) working in this repository. Read all of it before starting a task.

## The project

**ormshift** is a small, explicit Go library for database-agnostic SQL generation, schema migrations and schema introspection on top of `database/sql`. It supports SQLite, PostgreSQL and SQL Server. User-facing docs and examples are in the [README](README.md); the contribution rules are in [CONTRIBUTING.md](CONTRIBUTING.md).

**Current state:** `main` is the module `github.com/ordershift/ormshift/v2`, being built in thematic PRs ([ADR 0008](docs/decisions/0008-module-v2.md)); `v2.0.0` is not tagged yet. The last release is `v1.0.1`, consumed by other modules that still write by hand the SQL ormshift does not generate (see the roadmap). Builders are tested by comparing SQL strings per dialect, and `integration_test.go` runs the SQL on SQLite (always) and on PostgreSQL and SQL Server (in CI, or locally when the `ORMSHIFT_TEST_*` variables are set). Before assuming a feature exists, check [docs/status.md](docs/status.md).

## Commands

```sh
go test ./...                  # all tests (SQLite in memory, no external database needed)
go test ./... -cover           # with per-package coverage
go vet ./...
golangci-lint run              # the same linter the CI runs (v2.9)
go run ./tools/docgen          # regenerates the generated sections of docs/ (runs the tests)
```

Go 1.26 (see `go.mod`). Runtime dependencies are only the three `database/sql` drivers: `modernc.org/sqlite` (pure Go, no CGO), `github.com/lib/pq` and `github.com/microsoft/go-mssqldb`. Each one is imported only by its dialect package.

The integration tests use PostgreSQL and SQL Server only when `ORMSHIFT_TEST_POSTGRES_HOST` / `ORMSHIFT_TEST_SQLSERVER_HOST` (with `_PORT`, `_USER`, `_PASSWORD`, `_DATABASE`) are set; point them at databases that only serve tests, since the tests create and drop tables. The CI sets them for PostgreSQL 17 and SQL Server 2022 containers (`.github/workflows/ci.yml`).

`.gitattributes` keeps Go files in LF. A clone made before that may still have CRLF files: rewrite them once, with a clean tree, with `git rm --cached -r . -q; git reset --hard`.

## Documentation map

| I need… | Read |
|---|---|
| Layers, import rules, how a call flows, where to put new code, package graph | [docs/architecture.md](docs/architecture.md) |
| How each dialect differs: types, DDL, parameters, pagination, connection strings | [docs/dialects.md](docs/dialects.md) |
| Code patterns, errors, tests, commits | [docs/conventions.md](docs/conventions.md) |
| What is done, the roadmap and known issues | [docs/status.md](docs/status.md) |
| Why something was decided | [docs/decisions/](docs/decisions/README.md) |
| Every breaking change from v1 to v2 | [docs/upgrading-to-v2.md](docs/upgrading-to-v2.md) |

## Non-negotiable rules

1. **Respect the layers.** `errs` ← `schema` ← `ormshift` (root) ← `internal` / `migrations` ← `dialects/*`. A package only imports lower layers: the core never imports a dialect, dialects never import each other, and `migrations` stays dialect-agnostic. `go run ./tools/docgen` checks this.
2. **Builders only build strings.** `SQLBuilder` methods are pure and deterministic (columns and arguments are sorted by name); executing SQL is the job of `SQLExecutor`.
3. **Never concatenate values into SQL.** Every identifier goes through `QuoteIdentifier`; every value is a named argument (`@name`) translated by `InteroperateSQLCommandWithNamedArgs`. New query code writes through `ormshift.SQLWriter`, which does both.
4. **A SQL change is a change in every dialect.** Anything that changes generated SQL is implemented (or consciously delegated to the generic builder) for SQLite, PostgreSQL and SQL Server, with an expected-SQL test in each `dialects/<name>/builder_test.go` and the matrix in [docs/dialects.md](docs/dialects.md) updated.
5. **The public API is a contract.** Exported types and interfaces (`SQLBuilder`, `DatabaseDriver`, `SQLExecutor`, `Migration`…) are used by other modules. Adding a method to an interface, renaming or changing a signature is a breaking change: `type!:` in the PR title, a `BREAKING CHANGE:` footer and an entry in [docs/upgrading-to-v2.md](docs/upgrading-to-v2.md). After `v2.0.0` is tagged, breaking changes wait for the next major version.
6. **Migrations are identified by their Go type name.** Never change how the name is computed or stored without a migration path ([ADR 0003](docs/decisions/0003-migration-identity-by-type-name.md)).
7. **Errors through `errs`.** Build errors with the `errs` helpers (`FailedTo`, `Nil`, `Invalid`, `AlreadyExists`, `NotFound`) so callers can use `errors.Is`; no `errors.New`/`fmt.Errorf` outside `errs` and test fakes, and a new category is added to `errs` ([ADR 0005](docs/decisions/0005-sentinel-errors.md)).
8. **Identifiers, comments, error messages and docs in English.**
9. **Do not lower coverage.** Each tested package is between 95% and 100%; new code comes with tests for the success and the error paths.
10. **Do not edit by hand** the content between `docgen:…:start` and `docgen:…:end` markers. Run `tools/docgen`.

## Commits and pull requests

Details in [CONTRIBUTING.md](CONTRIBUTING.md) and [docs/conventions.md](docs/conventions.md#commits-and-pull-requests).

- **PR titles follow Conventional Commits** (`type(scope): description`, imperative, lowercase). PRs are **squash-merged**, so the PR title becomes the commit on `main`.
- Types: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `perf`. Scopes: `migrations`, `schema`, `builder`, `executor`, `dialects/postgresql`, `dialects/sqlite`, `dialects/sqlserver` (and `docgen` for the tool).
- One PR = one logical change. Refactoring, fixes and features go in separate PRs; tests and docs go in the same PR as the code they cover.
- Breaking change of the public API: `type!:` + `BREAKING CHANGE:` footer.
- Never commit directly to `main`: branch (`<name>/<topic>`, e.g. `jhoni/fix-add-migration`) and open a PR.

## Definition of done

A task is done only when:

- [ ] `go vet ./...`, `go test ./...` and `golangci-lint run` pass;
- [ ] new tests cover the success and the error paths, and SQL changes have an expected-SQL test per dialect;
- [ ] `go run ./tools/docgen` was run and the generated changes are committed;
- [ ] the handwritten documentation was updated as in the table below, in the same PR;
- [ ] the README examples still compile against the changed API;
- [ ] the PR title follows the rules above.

### Changed X → update Y

| If you… | Update |
|---|---|
| created, removed or renamed a package | `layer()` in `tools/docgen/packages.go` and the layers in `docs/architecture.md` (the table and graph are generated) |
| changed generated SQL, a column type or a dialect hook | `docs/dialects.md` (matrix and differences) |
| added a dialect | `docs/dialects.md`, `docs/architecture.md`, the README “Supported dialects” table and an ADR |
| added or changed a public API | the README examples and, if it changes a pattern, `docs/conventions.md` |
| made a breaking change | `docs/upgrading-to-v2.md` (what changed and how to adapt) |
| created or changed a code pattern | `docs/conventions.md` + an ADR in `docs/decisions/` |
| finished a roadmap item or fixed a known issue | `docs/status.md` (tick the item or delete the issue row) |
| found a problem you will not fix now | a row in “Attention points” of `docs/status.md` |
| made an architecture decision or added a dependency | a new ADR in `docs/decisions/` |
| changed commands, rules or the workflow | this `AGENTS.md` |

In Claude Code, the `/update-docs` command (skill in `.claude/skills/update-docs/`) does this review from the branch diff; `/update-docs full` reviews the whole documentation.

When you review the whole documentation, also update the “Last manual review” line of `docs/status.md`.
