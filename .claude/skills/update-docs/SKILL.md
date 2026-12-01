---
name: update-docs
description: Reviews the code changes of the branch (or since a given commit) and updates the repository documentation (AGENTS.md and docs/) to match the code. Use when the user asks to update or review the documentation, at the end of a task that changed generated SQL, the public API or the project status, or with "full" to review the whole documentation.
---

# Update the documentation

Goal: keep `AGENTS.md` and `docs/` faithful to the current code, without inventing anything.

## Arguments

- No argument: reviews the changes of the current branch against `main` (`git merge-base HEAD main`) plus what is not committed yet.
- A commit or ref (e.g. `03e7368`): reviews the changes since that point.
- `full`: reviews the whole documentation against the code and updates the “Last manual review” line of `docs/status.md`.

## Steps

1. **Find what changed.**
   - `git diff --stat <base>...HEAD` and `git status --short`.
   - `git log --oneline <base>..HEAD` to understand the intent of each commit.
   - In `full` mode, the base is the commit named in “Last manual review” of `docs/status.md`.

2. **Regenerate the generated parts.** Run `go run ./tools/docgen`. If it reports a layer violation, **stop and report it to the user**: it is a code problem, not a documentation one.

3. **Apply the “Changed X → update Y” table of `AGENTS.md`** to each change. For each affected document:
   - read the relevant section;
   - read the current code it describes;
   - fix only what diverged. Keep the tone, the language (English) and the structure of the document.

4. **Check the claims.** Every type, function, file, column type or command cited must exist; confirm with Grep. Every SQL example and every cell of the matrices in `docs/dialects.md` must match the dialect code and an expected-SQL test. What cannot be confirmed in the code becomes a question to the user, not text.

5. **Update `docs/status.md`:**
   - tick finished roadmap items;
   - delete the “Attention points” rows that were fixed;
   - add new problems you noticed and will not fix now.

6. **Validate.** Run `go run ./tools/docgen` again; the second run must not change anything. Then run `go test ./...`.

7. **Report, and commit only if the user asks.** List what changed in each file and what is still open. PR titles follow Conventional Commits and PRs are squash-merged:
   - if the docs belong to a code change that is not merged yet, suggest including them in the same PR;
   - otherwise use `docs: <what was updated>` (or `docs(adr): …` for a new ADR).

## Do not

- Do not edit the content between `docgen:…:start` and `docgen:…:end` markers.
- Do not rewrite whole documents when only a part changed.
- Do not edit accepted ADRs. A new decision becomes a new ADR (see `docs/decisions/README.md`).
- Do not document plans as if they were implemented.
