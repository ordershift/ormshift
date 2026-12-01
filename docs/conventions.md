# Conventions

Patterns the code already follows. New code follows the same patterns; whoever wants to change one records an ADR in [decisions/](decisions/).

## Language

Everything is in English: identifiers, godoc comments, error messages, test names, commit messages and these docs.

## Organization

- One file per main type, in lowercase (`table.go`, `column.go`, `migrator.go`), with its test next to it (`table_test.go`).
- Each dialect has the same three files: `driver.go`, `builder.go`, `schema.go`, plus their tests.
- Abbreviations in file names follow the type: `pk.go`, `fk.go`, `uc.go`.
- No Hungarian notation and no type prefixes in variable names (see CONTRIBUTING.md).

## Types and constructors

- Structs that describe something have **unexported fields and getter methods** (`Column.Name()`, `Table.PrimaryKey()`), without setters. Changes go through explicit methods that validate (`Table.AddColumns`, `SetPrimaryKey`, `AddForeignKey`, `AddUniqueConstraint`).
- Constructors are `NewX(...)`. When there are several fields, they come in a params struct (`schema.NewColumnParams`), never as a long positional list.
- Optional behaviour uses zero values: empty `Default`/`Check` means “none”, `Size: 0` means “no size”.
- Configuration with defaults uses a fluent builder: `migrations.NewMigratorConfig().WithTableName("x").WithColumnNames("n", "at")`.
- Dialect types are unexported (`sqliteBuilder`, `postgresqlDriver`) and exposed only through the interface returned by `Driver()`.
- Getters return internal slices directly today (`Table.Columns()`); callers must not modify them.

## SQL generation

- DDL keywords in uppercase (`CREATE TABLE`, `ALTER TABLE`), DML in lowercase (`insert into`, `select … from`). Tests pin the exact text, so keep the style of the method you change.
- Identifiers always through `QuoteIdentifier`, values always through named arguments (`@column`) and `InteroperateSQLCommandWithNamedArgs`. Never interpolate a value with `fmt.Sprintf`.
- New query code builds SQL with `ormshift.SQLWriter`: `WriteIdentifier` for names, `WriteValue` for values (placeholders `@p1, @p2…`), `WriteCondition` for conditions, and ends with `InteroperateSQLCommandWithNamedArgs(w.String(), w.Args()...)`. Only integers known to be safe (`Limit`, `Offset`) are written into the text.
- Conditions are a closed set: a new one is a type in `condition.go` with an unexported `writeSQL`, plus a constructor function.
- Output must be deterministic: sort anything that comes from a map (`ColumnsValues.ToColumns`, `ToNamedArgs`).
- A dialect method that is the same as the generic one only delegates: `return sb.generic.X(...)`.

## Errors

The `errs` package defines the categories, so callers can use `errors.Is` ([ADR 0005](decisions/0005-sentinel-errors.md)):

| Helper | Wraps | Message |
|---|---|---|
| `errs.FailedTo(action, err)` | `ErrFailedTo` (+ `err`, if not nil) | `failed to open database: <err>` |
| `errs.Nil(label)` | `ErrNil` | `database driver cannot be nil` |
| `errs.Invalid(label)` | `ErrInvalid` | `invalid <label>` |
| `errs.AlreadyExists(label)` | `ErrAlreadyExists` | `column already exists` |
| `errs.NotFound(label)` | `ErrNotFound` | `column "x" not found` |

- Each operation that can fail has a small unexported helper that adds the action, e.g. `failedToOpenDatabase(err)`, `failedToMigrate(err)`, `failedToGetDBSchema(err)`, `failedToAddColumnInTable(table, column, err)`, `Table.failedTo(action, err)`. Reuse it for every error path of that operation.
- Validate `nil` dependencies at the top of constructors with `errs.Nil` (`OpenDatabase`, `NewMigrator`, `NewDBSchema`).
- Outside `errs`, no code calls `errors.New` or `fmt.Errorf` (test fakes excepted): wrap causes with `errs.FailedTo`, and add a new category to `errs` (with a test and a row in this table) when none fits.
- A function that queries the database returns the error; it never turns a failure into a `false` or an empty result (`HasTable`, `HasColumn`).
- No `panic`, no logging.
- Closing resources in functions with named results keeps the first error:

```go
defer func() {
    if closeErr := rows.Close(); closeErr != nil && err == nil {
        err = closeErr
    }
}()
```

## Migrations

- A migration is a `struct{}` with `Up` and `Down` on a **value receiver**, so both `M{}` and `&M{}` satisfy `Migration`. Its name is the name of the type, the same for the value and the pointer ([ADR 0003](decisions/0003-migration-identity-by-type-name.md)).
- Name them so they sort and read well: `M001_Create_Table_User` (as in `internal/testutils/migrations.go`).
- Never rename a migration already applied somewhere: the new name would run again.
- Use only `migrator.Database().SQLExecutor()` and `.DBSchema()` inside `Up`/`Down`: they go through the migration transaction and the checksum dry run. `Database().DB()` bypasses both.
- `Up` is deterministic: it runs twice (dry run for the checksum, then for real), so no `time.Now()` or random values as arguments and no side effects outside `migrator.Database()`. Never edit an applied migration; `ValidateAppliedMigrations` reports it ([ADR 0009](decisions/0009-migration-transactions-and-checksums.md)).
- `Up` and `Down` are idempotent: check `migrator.Database().DBSchema().HasTable` / `HasColumn` before changing the schema, and return their error:

```go
hasTable, err := migrator.Database().DBSchema().HasTable("user")
if err != nil || hasTable {
    return err
}
```

## Tests

- External test packages (`package schema_test`, `package sqlite_test`): test only the public API. The generic builder is tested through `internal_test`.
- Assertions come from `internal/testutils` (`AssertEqualWithLabel`, `AssertNilError`, `AssertErrorMessage`, `AssertNotNilResultAndNilError`…). They return `bool` so the test can stop: `if !testutils.AssertNilError(t, err, "DB.Exec") { return }`.
- Fixtures and fakes also live in `internal/testutils`: tables (`FakeUserTable`, `FakeProductAttributeTable`, `FakeTableWithCompositeFKAndUC`), columns, migrations (`M001_…`) and drivers that fail on purpose (`NewFakeDriverInvalidConnectionString`, `NewFakeDriverBadSchema`, `NewFakeDriverBadName`).
- Builders are tested by comparing the **exact** SQL string per dialect. Behaviour that needs a database runs against SQLite in memory (`ConnectionParams{InMemory: true}`), and `integration_test.go` runs every dialect on a real database through `testutils.ForEachDatabase` (PostgreSQL and SQL Server only when the `ORMSHIFT_TEST_*` variables are set, as in CI). A change in generated SQL gets an integration case there, not only an expected string.
- Close databases in tests with `defer func() { _ = db.Close() }()`.
- Cover the error paths. Current coverage per package is in [architecture.md](architecture.md#packages) and must not drop.

## Quality gates

- `golangci-lint` (v2.9, default linters) runs in CI on every push and PR; there is no `.golangci.yml`.
- SonarCloud analyses every push (`sonar-project.properties`); test files (`*_test.go`), `internal/testutils/**` and `tools/**` are not analysed; coverage comes from `cov.out`. An accepted Sonar issue is silenced on the line with `// NOSONAR <rule> - <reason>`.
- Before opening a PR:

```sh
go vet ./...
go test ./...
golangci-lint run
go run ./tools/docgen
```

## Commits and pull requests

From [CONTRIBUTING.md](../CONTRIBUTING.md):

- The **PR title** must follow [Conventional Commits](https://www.conventionalcommits.org/): `type(scope): subject`, imperative, lowercase, no final period. Individual commits inside the PR can use any format.
- PRs are **squash-merged**: the PR title becomes the only commit on `main`, so one PR = one logical change.
- Types: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `perf`.
- Scopes: `migrations`, `schema`, `builder`, `executor`, `dialects/postgresql`, `dialects/sqlite`, `dialects/sqlserver`; `docgen` for the documentation tool.
- Breaking change of the public API: `!` after the type and a `BREAKING CHANGE:` footer.

Examples (from history):

```
feat(schema): improve constraints support
feat(builder): include NewColumnsValues func
fix(migrations): should add same migration just once
refactor: replace table column name limitations by quoting
```
