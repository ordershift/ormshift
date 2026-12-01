# 0004. Keep agent documentation in the repository, with generated sections

- Status: Accepted
- Date: 2026-12-01

## Context

Part of the development is done with AI agents (Claude Code and others). In each session they have to rediscover the architecture, the conventions, the dialect differences and the project status by reading the whole code. That is slow and leads to inconsistent changes, especially across the three dialects.

## Decision

- `AGENTS.md` at the root is the entry point for any agent. `CLAUDE.md` only imports `AGENTS.md`.
- Detailed knowledge lives in `docs/`, in English, like the rest of the repository.
- Numbers and topology (packages, lines, coverage, dependency graph) are **generated** by `go run ./tools/docgen` between `docgen:NAME:start` and `docgen:NAME:end` markers. The tool also checks the layer rules of [architecture.md](../architecture.md).
- Handwritten text is updated in the same PR as the change, following the “Changed X → update Y” table of `AGENTS.md`. The `/update-docs` skill helps with the review.
- CI runs docgen and **warns, without failing**, when the generated docs are outdated or a layer rule is broken.

## Consequences

- Agents start with short, reliable context, and the dialect matrix makes cross-dialect changes explicit.
- There is a maintenance cost. Documentation that lies hurts more than none; hence the same-PR rule.
- `tools/docgen` is part of the module but excluded from the documented packages and from SonarCloud.
- If the CI warnings are ignored often, revisit this decision and make the check blocking.
