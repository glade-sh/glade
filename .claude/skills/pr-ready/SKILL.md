---
name: pr-ready
description: Verify the applicable Glade pre-review checks and prepare the pull request evidence.
---

# Ready check

Apply the checks for the change class in
[WORKFLOW.md](../../../docs/WORKFLOW.md#4-change-classes). Reuse results for
the same commit, inputs and toolchain. Fix any blocking issue before asking
for review.

## 1. Fail-before proof

For a behavior change, verify that the test commit precedes the fix. Use the
recorded fail-before result if it identifies the test, commit and expected
behavior failure. If you need to reproduce it, run the focused check in
managed scratch.

    bash scripts/check-clean-tree.sh "$test_commit" -- env CGO_ENABLED=1 go test -count=1 "./internal/$pkg" -run '^TestName$'

Use `--worktree` before the commit when the test requires Git metadata.
The result must show the behavior under test. A setup or compile failure is
insufficient. If the test is unavailable at the test commit, apply only the
required test changes to a task-owned detached checkout of the fix's parent,
verify the expected failure, and remove the checkout.

## 2. Callers and route twins

For each function whose behavior changed:

    git grep -n "<funcName>(" -- '*.go' ':!*_test.go'

Check every caller and overload. Cover each applicable route in the tests,
including anonymous Apex, `@IsTest`, the runner, the server and the
Visualforce or LWC hosts.

## 3. Existing tests and assertions

    git diff origin/main...HEAD -- '*_test.go' 'internal/*/testdata' | grep -n '^-'

Every removed or changed assertion, fixture row or budget needs a native row
or a stated local contract in the PR. Otherwise restore it.

For regenerated data, use the `generated-files` skill and include the
relevant inventory checks in the validation results.

For `internal/sema` or `internal/typesys` changes:
`CGO_ENABLED=1 go test ./internal/apextest -run 'TestCorpusShape'`.

## 4. CI manifests

Needed when the diff adds a Go package, a goroutine, a `sync` primitive, a
worker pool or a `t.Parallel` test:

- `scripts/ci-package-lanes.json`: package lane and concurrent test count.
  Race coverage needs no manifest: the nightly race workflow runs every
  package outside the six big ones whole and derives its conformance sample
  at run time.
- Then: `go test -count=1 ./scripts -run 'Inventory|Concurrency|RaceSample|Lane'`.

A changed path outside every Go package (for example `lwcruntime/`,
`third_party/lwc/`, root `testdata/`) selects the full suite in CI. Say so in
the PR.

## 5. Shared state

New cache, memo, pooled or shared value: state its key and its invalidation in
the PR. Add a test that mutates a returned value and reads the source again. A
copied struct still shares its maps and slices.

## 6. Mechanical gate

For components and trains, run

    bash scripts/pr-check.sh --defer-abi

For a release, omit `--defer-abi` to verify the bumps. Supply `--body FILE`
when the PR description is ready to check its required declarations.
Add `--repoguard` and `--vet` for the applicable local checks if you have yet
to run them on this tree. A plain invocation already runs the formatting
check. Fix every blocking failure and explain warnings in the PR. Component
PRs name their ABI bump class using [WORKFLOW.md](../../../docs/WORKFLOW.md#4-change-classes).
The release PR applies the bump.

## 7. Public safety and names

The diff, commit messages and PR body hold no third-party project names, org
ids, usernames, personal or temp paths. New files and tests are named for the
behavior, not for a ticket, case number or review round. No editor backups.

## 8. Clean-tree rerun

For new regression tests, use the clean-tree run as the final focused pass.
A committed, clean checkout of the exact candidate with no extra inputs also
qualifies. Run only the uncovered checks in a fresh export.

    bash scripts/check-clean-tree.sh HEAD -- env CGO_ENABLED=1 go test -count=1 "./internal/$pkg" -run '^TestName$'

Use `--worktree` before the commit when Git metadata is required. For tests
with dependencies, follow the prepared toolchain instructions in
[AI_SETUP.md](../../../docs/AI_SETUP.md) and verify the test actually ran.

## 9. PR body

Fill `.github/PULL_REQUEST_TEMPLATE.md`. Every field has content or
`n/a: <reason>`. Include: change class; NATIVE lines or local contract;
fail-before output; callers and routes tested; commands and results; tests not
run and why; bump class; unproven cases left unchanged. A behavior change adds
its line under Unreleased in `docs/RELEASE_NOTES.md`.

After verification, close out task-owned temporary artifacts as described
in [WORKFLOW.md](../../../docs/WORKFLOW.md). Keep the evidence needed to review
the change. Add follow-up commits only for review findings or failing CI.
