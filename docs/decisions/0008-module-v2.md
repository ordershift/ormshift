# 0008. Release the API changes as module v2

- Status: Accepted
- Date: 2026-12-01

## Context

Consumers of v1.0.0 write by hand the SQL that ormshift does not generate (conditions besides `=`, `order by`, offset, `returning`, upsert) and work around API problems (`HasTable` hides errors). Fixing this needs methods on public interfaces (`SQLBuilder`, `SQLExecutor`) and new signatures. In Go, adding a method to an exported interface breaks every type that implements it outside the module, and changing a signature breaks every caller. Three options were considered:

1. add the methods in a v1 minor release, accepting the break for external implementers;
2. add a separate query type and leave the interfaces alone, keeping two ways to build SQL;
3. release a new major version.

## Decision

- The module becomes `github.com/ordershift/ormshift/v2`. All breaking changes go into v2 until `v2.0.0` is tagged; after that, v2 follows semantic versioning again.
- v1 keeps receiving only bug fixes that do not change its API (e.g. `v1.0.1`), from a `v1` branch if needed.
- Each breaking change is listed in [upgrading-to-v2.md](../upgrading-to-v2.md) in the same PR that makes it.
- The work is split into thematic PRs (module path and errors, column types, indexes and constraint names, query building, migrations and connections, integration tests), tracked in [status.md](../status.md).

## Consequences

- The interfaces can grow and signatures can change without surprising v1 users, who must opt in by changing the import path.
- Consumers have to update imports and adapt to the listed changes. v1 and v2 can coexist in one build during the migration.
- `main` holds v2 from now on. Until `v2.0.0` is tagged, `go get …/v2@main` (or a pseudo-version) is the way to try it.
