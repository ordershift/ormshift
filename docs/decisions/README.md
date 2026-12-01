# Architecture decision records (ADRs)

Architecture decisions that cannot be inferred by reading the code. Each one explains the context, what was decided and the consequences.

## When to write an ADR

- A new structural dependency (a database driver, a new dialect).
- A change to a pattern in [conventions.md](../conventions.md) or a rule in [architecture.md](../architecture.md).
- A choice between alternatives that someone could question later (e.g. how migrations are identified).

Do not write an ADR for implementation details that the code and tests already explain.

## How to write one

1. Copy the template below to `NNNN-short-title.md`, with the next number.
2. Include it in the PR of the change; a standalone ADR PR is titled `docs(adr): add NNNN short title`.
3. An accepted ADR is not edited. To change a decision, write a new ADR and mark the old one as “Superseded by NNNN”.

```markdown
# NNNN. Title in the imperative

- Status: Proposed | Accepted | Superseded by NNNN
- Date: YYYY-MM-DD

## Context
The problem and the constraints.

## Decision
What was decided.

## Consequences
What becomes easier, what becomes harder and what needs to be done.
```

## Index

| # | Decision | Status |
|---|---|---|
| [0001](0001-generic-builder-with-dialect-delegation.md) | Generate SQL with a generic builder that dialects wrap and override | Accepted (reconstructed) |
| [0002](0002-named-parameters-as-portable-placeholders.md) | Use `@name` named parameters as the portable placeholder format | Accepted (reconstructed) |
| [0003](0003-migration-identity-by-type-name.md) | Identify migrations by their Go type name | Accepted (reconstructed) |
| [0004](0004-agent-documentation.md) | Keep agent documentation in the repository, with generated sections | Accepted |
| [0005](0005-sentinel-errors.md) | Build errors from sentinel categories in the `errs` package | Accepted (reconstructed) |
| [0006](0006-quote-identifiers.md) | Quote every identifier instead of restricting names | Accepted (reconstructed) |
| [0007](0007-pure-go-sqlite-driver.md) | Use the pure Go SQLite driver (`modernc.org/sqlite`) | Accepted (reconstructed) |
| [0008](0008-module-v2.md) | Release the API changes as module v2 | Accepted |
| [0009](0009-migration-transactions-and-checksums.md) | Run each migration in a transaction and checksum it with a dry run | Accepted |

“Reconstructed” means the ADR was written afterwards, from the code and the commit history; its reasoning must be confirmed by the people who made the decision.
