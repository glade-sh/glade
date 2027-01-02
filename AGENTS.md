# AI Contributor Guide

Start with the user's brief, the checkout and the expected result. Load only
the procedure for the work at hand. Claude Code and Codex share the skills
under `.claude/skills/<name>/SKILL.md`. Open the relevant file directly if
your client does not discover it. Use `integration-train` and `release-cut`
only for explicitly requested operations.

- Process, ticket to release: [docs/WORKFLOW.md](docs/WORKFLOW.md)
- Packages and runtime path: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
- Checks per changed surface: [docs/AI_SETUP.md](docs/AI_SETUP.md#validation-by-surface)
- Allowed inputs: [docs/CLEAN_ROOM.md](docs/CLEAN_ROOM.md)

## Voice

Write plainly. Keep observations concrete. Name the file, command, and result.
Use short sentences.

## Working agreement

- Inspect the branch, commit and `git status --short` before editing. Preserve
  unrelated changes. Stage only files this task owns.
- For a change, work on one branch from `origin/main` with one writer per
  worktree. Reuse the assigned checkout. A read-only question needs no new
  branch, worktree, build or report file.
- Delegate independent work when useful. Give each writer a scope and an
  observable outcome. Coordinate expensive checks and reuse matching results.
- Reviews are read-only. Report findings to the author. A request to inspect
  a branch does not authorize a push, merge or publication.
- Every change reaches `main` as a pull request. The hosted `Required CI`
  check is the merge gate. The pull request body is the report.
- Carry the work through implementation, checks and the self-check. Decide
  routine choices from existing patterns. Stop only for the conditions in
  WORKFLOW.md section 5.
- Once a commit is under review, add commits only for review findings or red
  CI. Never rewrite history under a running check.

## Project boundary

This repository is the `glade` product: Apex parsing and semantic checks; the
VM, test runner, SOQL, DML, storage, schema and server runtime; the product
CLI; product docs and release scripts.

Maintenance tooling lives in the sibling `glade-tools` repository: compatibility
fixtures and runners, capability catalogs, generated ledgers and reports,
project-readiness scans. Tools may depend on this repository. This repository
must not depend on `glade-tools`. Do not add a maintenance command to base
`glade`.

## Rules for behavior changes

- Salesforce-observable behavior comes only from captured native rows
  (`org.tsv` plus the provenance required by its consumer in WORKFLOW.md
  section 3.3) or a written public specification. Never
  infer it. Never infer field behavior from field names.
- Implement the narrowest rule the rows prove. Key it on captured facts, not on
  identifiers or literal tokens. Leave unproven cases at current behavior and
  list them in the pull request.
- Test first: commit a test that fails on its parent, then the fix.
- Never loosen, delete or skip an existing assertion, fixture or budget without
  a native row or a stated local contract.
- Trace every caller of a function you change. Test each route that reaches it:
  anonymous Apex, `@IsTest`, the test runner, the server, and the Visualforce
  and LWC hosts where they apply.
- Reuse `storage`, `dml`, `soql`, `vm`, `apextest`, `server` and `testreport`.
  Do not add a parallel implementation for one CLI or server path.
- Never add project-specific exceptions to product code.
- Do not change `SemanticABI`, `PlatformABI` or `testRuntimeCacheABI`. Name the
  bump class your change needs in the pull request; the release cut bumps once.
- Read a generated file's header before editing. Change the input or the
  generator and regenerate.
- Use the `capture-conformance` skill for the capture and fixture procedure.

## Salesforce-behavior changes: first-draft rules

Reviews of Salesforce-observable changes block on these seven rules. Meet them
in the first draft.

- R1. Before coding, replay every native row the branch cites, plus existing
  rows for the same object or field, at every listed API. Any disagreement with
  HEAD is a bug to fix first.
- R2. State each rule as a conjunction of conditions, with one test per
  condition. Anything the rows do not show (API, route, sharing, origin, row
  count, null versus omitted, typed versus dynamic) stays merge-base behavior,
  pinned by a test.
- R3. Cover the axis matrix in tests: relay call chain, with sharing, runAs,
  trigger or flow origin, 1/2/N rows, null versus omitted, typed versus
  dynamic, anonymous versus @IsTest, and adjacent API versions. Each cell is a
  native row or a pinned merge-base result.
- R4. Key the rule on exactly the captured shapes and values, never on loose
  predicates such as "any write happened" or "count > 0".
- R5. After every fix, rerun all of the branch's boundary and matrix tests, and
  report before and after pass counts.
- R6. `go build`, `go vet`, `TestValueSizeGuard`, and the cache-identity tests
  pass. Add no fields to hot types such as `vm.Value`, and make no
  exported-field gob changes.
- R7. When a widening question has no capture row, narrow the code to
  merge-base behavior instead of guessing.

## Validation

Use the [validation map](docs/AI_SETUP.md#validation-by-surface) for the
changed surface. For Go, use the version in `go.mod`, a C compiler and
`CGO_ENABLED=1`. A no-CGO build is not a working parser.

```bash
CGO_ENABLED=1 go test ./internal/<package> -run '^(TestName|TestOther)$'
bash scripts/pr-check.sh --defer-abi --repoguard --vet  # component, when applicable
```

- Run focused tests while iterating. Ordinary PRs use affected-package CI.
  Train and release PRs run full CI automatically.
- Never run the whole `internal/apextest` package locally; CI runs it in 24
  shards (`GLADE_APEXTEST_SHARD=i/n` reproduces one).
- Use `-timeout=0` for `internal/vm`, `internal/gladecli` and
  `internal/visualforce`.
- A failing test: rerun it alone, then on `origin/main`. The same failure there
  is pre-existing; say so in the pull request.
- A test that needs Node, Playwright or Chromium and did not run is "not run",
  never "passed".
- A new Go package, goroutine, `sync` primitive or `t.Parallel` test needs its
  entry in `scripts/ci-package-lanes.json`. Race coverage needs no manifest:
  the nightly race workflow runs every package outside the six big ones whole
  and derives its conformance sample at run time. `go test ./scripts` checks
  the lanes.
- Before asking for review, run the `pr-ready` skill. For other surfaces (site,
  playground, LWC, VS Code extension, release), use the `validate` skill.

## Artifact management

- Each task owns its scratch directory and child processes. Register cleanup
  when creating them. Stop owned processes and remove disposable builds, data,
  logs, profiles and exports on success, failure and interruption.
- Check free space before large operations. Preserve at least 50 GiB on
  development hosts. Share compiler and package caches across jobs.
- Keep deliverables, required native and release evidence, the current and
  rollback builds, and diagnostics needed for unresolved failures. Leave
  existing files, shared caches and other worktrees alone.
- Before finishing, review the diff and check for leftovers. Report the path,
  size and reason for substantial retained output. Follow the
  [closeout procedure](docs/WORKFLOW.md#artifact-and-worktree-closeout).

## Public repository hygiene

- No third-party project names, paths or source. No org ids, usernames or
  aliases. No personal absolute paths. No credentials.
- Name files and tests for the behavior, not for a ticket, review round or case
  number.
- Do not commit built binaries, `/bin/`, `/dist/`, `coverage.out`, compiled
  test binaries, editor backups (`*.bak`, `*.orig`, `*-E`, `*~`) or run dumps.
- A user-visible change adds its line under Unreleased in
  `docs/RELEASE_NOTES.md`.

## Reporting

Report commands and outcomes. Name skipped tests, empty selections,
environmental limits and remaining uncertainty. A local green gate does not
establish live parity or release readiness.
