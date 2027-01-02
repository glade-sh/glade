# Development workflow

How a change moves from a ticket to a release. This is the process document.
[AGENTS.md](../AGENTS.md) holds the rules, [AI_SETUP.md](AI_SETUP.md) the
validation ladder and per-surface commands, and
[RELEASE_POLICY.md](RELEASE_POLICY.md) with
[DISTRIBUTION_WORKFLOW.md](DISTRIBUTION_WORKFLOW.md) the release mechanics.

Three facts shape everything below:

- Every change reaches `main` as a pull request. The hosted `Required CI`
  check on the pull request is the merge gate.
- For Salesforce-observable compatibility changes, captured Salesforce
  behavior is the oracle; native rows come before the code changes. For
  Glade-specific behavior without a Salesforce counterpart, cite the local
  contract and add a regression test. Do not infer Salesforce behavior.
  See "Salesforce-behavior changes: first-draft rules" in `AGENTS.md`.
- Each stage is one command with one printed verdict. Where a step needs
  judgment, this document names the rule.

## 1. The flow

| # | Stage | Who | Output | Done when |
| --- | --- | --- | --- | --- |
| 1 | Ticket | coordinator | scope, acceptance criteria, owned files, change class | a coder can start without asking a question |
| 2 | Branch | coder | a branch from `main` in its own worktree | `git status` is clean and the base is current `main` |
| 3 | Evidence | coder | native rows or local contract, as applicable | compatibility changes have rows at the applicable current supported version and floor; Glade-specific changes cite their local contract |
| 4 | Test first | coder | a failing test committed before the fix | the test fails at the test commit and passes at HEAD |
| 5 | Local checks | coder | checks for this change class and branch | green, or each failure explained in the PR |
| 6 | Pull request | coder | the PR with the template filled in | every field has content or `n/a: <reason>` |
| 7 | CI | hosted | `Required CI` green | the check passes on the PR merge result for the current head and base |
| 8 | Review | reviewer | one PR review, after CI is green | no open blocking finding, threads resolved |
| 9 | Merge | coordinator | a squash commit on `main` | the PR check is green on the current head |
| 10 | Nightly | host cron | real-project suite diff against goldens | `NEW = 0`, or one ticket per NEW |
| 11 | Release | maintainer | tag, archives, notes | the release checklist is green |

Cadence: merges are continuous. The real-project suite runs nightly on `main`
and once on each release candidate. A release is cut when the Unreleased notes
justify it, normally every two to three weeks. The maintainer decides.

## 2. Roles

- Maintainer: scope, release word, and authorizations (orgs, accounts, hosts).
- Coordinator (one at a time): writes tickets, starts coders, assigns
  reviews, reads the nightly result, cuts releases. Does not code on coder
  branches.
- Coder (one ticket, one branch, one PR): does stages 2 to 6, answers review
  findings, never merges.
- Reviewer (one per PR): reads the diff and the evidence, runs focused tests,
  posts one review.

## 3. Stages in detail

### 3.1 Ticket

A ticket or assigned task brief states the user-visible problem, the acceptance criteria as
observable outcomes, the files or packages the coder owns, what is out of
scope, and the change class (section 4). A ticket that needs native evidence
says so and names the cases to capture. Link the ticket in the PR when one exists.

### 3.2 Branch and worktree

Reuse an assigned checkout when it already holds the task branch. For a new
coding branch, use an isolated worktree. Read-only investigation can usually
use `git show` and `git diff` without checking out another tree.

```bash
git fetch origin
git worktree add "$worktree_path" -b "$branch" origin/main
```

Set `branch` to the ticket branch, for example `docs/123-cli-examples`. Its
prefix is one of `fix`, `feat`, `test`, `docs`, `perf`, or `ci`. Set
`worktree_path` to a directory outside the checkout, such as a sibling directory. One worktree per
coder. Never two live coders on one file. Do not rebase a branch while a
review or a check is running on it; add commits instead.

### 3.3 Evidence (behavior changes only)

Identify each changed behavior as Salesforce-observable compatibility behavior
or Glade-specific behavior without a Salesforce counterpart. A change spanning
both needs both forms of evidence. For Glade-specific behavior, cite the
applicable documented or intended local contract in the PR and commit, and add
a regression test that exercises it, including relevant acceptance, rejection
and boundary cases. Follow the test-first process in section 3.4. Do not use a
local contract to assert Salesforce compatibility.

For Salesforce-observable compatibility changes, fixtures live at
`internal/<pkg>/testdata/<family>/`, where `<pkg>` is the package whose test
reads them: `apextest` (under `testdata/conformance/`) for
runtime behavior, `sema` for compile-time diagnostics, `visualforce`, `lwc`
and `dml` for their surfaces. A family directory holds `cases.tsv` (or
`cases.json`), the synthetic Apex sources and `org.tsv`. Keep the public
provenance in the format its consumer expects.

1. Write `cases.tsv`: one row per case with `id`, `api`, `route`, the source,
   and the expected result once captured. Routes are anonymous Apex, an
   `@IsTest` class, the project test runner, the server, and the hosts
   (Visualforce, LWC) that reach the code. Capture at the applicable current
   supported version (68.0) and the floor (50.0) for Apex, LWC and Visualforce.
   Include 67.0 for Apex when relevant to the change. Give each "accepts" case a "rejects" twin
   and a boundary row. Example for a rule that rejects a negative scale: one
   row that accepts scale 2, one that rejects scale -1 with the exception type
   and message, and one boundary row at scale 0.
2. Capture against a fresh scratch org. The ticket names the org
   authorization; the private operations guide carries the setup for internal
   agents. With no org access, go to section 5 item 1 before writing any
   code. Write `org.tsv` into the family directory and record the public
   provenance as described below. Scrub org ids, aliases and personal paths.
   Delete the org afterwards.
3. Encode the rows in one data-driven Go test in that package, copying the
   pattern of an existing `*_conformance_test.go` there. The fixture,
   `org.tsv`, public provenance and the test go into the test commit of
   section 3.4. The test is the oracle from then on, and CI runs it without
   credentials.
4. Fix only rows the test proves wrong. Cite every row you rely on, one line
   per row, in the commit message and in the PR:
   `NATIVE <behavior> <path>/org.tsv:<line> <route> <api>`. A behavior
   captured at two APIs cites both rows.

Choose the public provenance file that the consumer reads.

- The standard-field policy generator requires
  `docs/native-captures/<family>/native-run.md` for its mandatory captures.
  Mirror any fixture subdirectories in that path.
- The Tooling anonymous system-fault conformance test reads the captured
  Apex helper from `native-run.md` beside its TSV files. Preserve the fenced
  Apex source verbatim so the replay retains the captured line numbers.
- Preserve structured `RUN-FACTS.txt` formats, including the JSON read by
  custom-metadata owner namespace conformance and the `key=value` records
  read by Event relationship conformance. Retain all fields the consumer
  checks and refresh the fixture manifest hashes for files that changed.
- For a fixture that uses prose in `RUN-FACTS.txt`, run
  `python3 scripts/write-native-run.py <family-dir> --api <version> --captured-at <date-or-UTC-timestamp>`.
  Repeat the options for all observed values. For a follow-up to handwritten
  prose, pass `--append-to-prose`. Add the public route, setup, row mapping
  and cleanup details needed to replay the capture.

Keep raw capture logs such as `ORG-RUN.txt` outside the checkout. Scrub
identifiers, usernames, aliases and personal paths from the public files, then
run `CGO_ENABLED=1 go test ./internal/repoguard` before the first commit.

A row already in the repository backs a fix without a new capture when its
route and API match the test. If the required native row is missing and cannot
be captured, stop and ask (section 5).

### 3.4 Test first, then fix

Set `fixture_dir`, `test_file`, and `changed_file` to the files or directory
for the change. Set `pkg` to the package name under `internal/` and replace
`TestName` with the new test name.

```bash
# 1. Commit the applicable evidence and the test, without the fix.
git add -- "$fixture_dir" "$test_file"
git commit -m "test: <behavior> (<native row or local contract>)"
# 2. Show the test fails at that commit (the fix is absent, so this is the
#    "fails on its parent" proof AGENTS.md asks for).
CGO_ENABLED=1 go test "./internal/$pkg" -run '^TestName$'   # expect FAIL
# 3. Commit the fix and show the test passes.
git add -- "$changed_file"
git commit -m "fix: <behavior> (<native row or local contract>)"
CGO_ENABLED=1 go test "./internal/$pkg" -run '^TestName$'   # expect ok
```

For new tooling or a new feature, a test that fails because the code does not
exist yet is valid fail-before evidence. When history cannot be reordered,
prove fail-before in a detached worktree at the fix's parent with only the
test file applied, and record the output in the PR.

### 3.5 Local checks

Use the [validation ladder](AI_SETUP.md#validation-ladder). Run focused
checks after edits. For a component going into a train, follow section 3.12.
For an ordinary standalone PR, run the affected package checks once after
the last relevant change. Skip unrelated builds for documentation-only work.

For a regression test, verify its pass on the clean candidate. Reuse a clean
run on the same inputs, tree and toolchain. Otherwise run the focused check
in managed scratch, for example

```bash
bash scripts/check-clean-tree.sh HEAD -- env CGO_ENABLED=1 go test -count=1 "./internal/$pkg" -run '^TestName$'
```

Use `--worktree` before the commit only for checks that require Git metadata.
The helper removes its temporary export or clean detached worktree on exit.
If the check modifies tracked files, leaves untracked or ignored files or moves HEAD in
a detached checkout, inspect the reported path before removing it.

When a test fails at HEAD, run the same test on `origin/main`: the same
failure there is pre-existing (say so in the PR and link or open its ticket);
a pass there means the failure is yours.

### 3.6 Pull request

Open the PR against `main` with the template filled in. The PR body is the
report. Title: `<area>: <what changes>`, for example `vm: reject a negative
Decimal scale`. A reviewer must be able to judge the change from the body and
the diff alone. A behavior change is always user-visible: add its line to
`docs/RELEASE_NOTES.md` under Unreleased in the same PR.

Before review, run `bash scripts/pr-check.sh --defer-abi` for a component
or train. This rejects early ABI bumps and lists the names to declare in
the PR. Supply `--body FILE` to check the declaration and template. For a
release PR, omit `--defer-abi` to check the actual bumps. Add `--repoguard`
and `--vet` for applicable checks that have yet to pass on this tree.
The script also checks formatting, test-first order, leaks, org ids,
personal paths and the lane manifest. Fix every FAIL before asking for
review and explain each WARN in the PR.

### 3.7 CI

Train and release PRs run full `Required CI` automatically (section 3.12).
Other PRs, including drafts, run the fast lane. It builds with CGO and
checks formatting, vet, workflow lint, leaks and affected packages. A separate
`pr-guards` worker runs repository guards, scripts tests, the CLI build and the
vendored parser check. It starts without waiting for other jobs.

For each changed Go source file on the merge commit, the selector follows
production imports in reverse to a fixed point. For example, an
`internal/apexversion` change reaches `internal/vm` and the Apex runner.
Packages that import any of these packages in their tests also run. That
test import affects only the importing package’s test binary. A change to
`*_test.go` directly in a package selects only its own package. Fixtures and
nested parser changes retain the conservative walk through test imports.

The Apex, VM, CLI, sema, LWC
compile and Visualforce shards of the fast lane plan from the same shared
duration-history artifacts the full suite uses, and workers 12-23 split the
remaining packages longest-first onto the least total load, where each
worker's load starts from the measured seconds of the dedicated route it also
runs when that route's package is selected (VM shard, CLI shard, sema shard or
worker 22's CLI doctor authority), recorded beside the measured per-package
durations in `scripts/ci-package-lanes.json` (`scripts/ci-pr-assign.py` derives
the same deterministic assignment on every worker). The Apex, sema, LWC compile and
Visualforce shards also run the test binaries that the full suite's producer
jobs build once, for the packages the pull request selects, and every worker
restores the Go caches read-only. Each dedicated PR shard uses the same
process count as its full-suite counterpart. The pool on that worker keeps
its ordinary Go test settings. Worker 44 runs playground tests in a single
process to protect their request deadlines. It splits server tests across
four processes with up to 40 tests each, including the browser and host
tests that have separate jobs in the full suite.

The selector maps extension and hosting files to CLI and playground tests.
It routes runtime Node tests and manifests to their test consumers and the
two security workflow files to the workflow checks. The guard worker covers
skill metadata and the Dockerfile. Independent path checks still select
browser and packaging smoke tests. Unknown paths outside packages, removed
packages, `go.mod` and `go.sum` select the full package set. Docs and site
files keep their own checks.

Pushes to `main`, scheduled and manually dispatched runs use the
full suite. So does a pull request from a `train/*` or `release/*` branch
(section 3.12): it runs the full suite as its `Required CI` run and skips the
fast lane. Any other pull request runs only the fast lane over the union of
its changed packages, and Required CI requires both the `pr-tests` matrix and
the `pr-guards` worker, so a missing or skipped worker fails the check.
The Apex shards of the fast lane get 120 minutes and four CPUs.
Superseded PR runs are cancelled, so push once and let the run finish; do not close and reopen a
PR to retrigger CI, which cancels the run in flight. For a
`pull_request` run, checkout and tests use GitHub's merge result for the PR
head and base, not the head tree alone. The merge commit has the PR head as its
second parent; identify both the head and tested merge tree when reporting it.
This PR check is distinct from the release authority in section 3.11. When it
is red, read the failing job's log, fix on the branch, and push. Do not re-run a red job hoping for green. When the failing
test is unrelated to your change and passes on `main`, say so in the PR and
open a ticket for it; the coordinator decides on a rerun. The runners carry
Node, Playwright and a browser, so an "environmental" result does not exist
in CI. Locally such a test is "not run", never "passed". `scripts/ci-local-all`
mirrors the full suite when hosted CI is unavailable.

CI artifacts support partial reruns for seven days from each artifact's upload:
shared binaries, frozen history inputs, shard plans and results, browser evidence,
and other run diagnostics all retain for seven days. Duration-history outputs and
tree receipts retain for 90 days for predecessor selection and tree attestation.
After the seven-day window, start a new full run rather than relying on expired
producer artifacts. Repository retention limits may shorten these periods.

### 3.8 Review

One reviewer per PR, assigned by the coordinator, following appendix B.
Blocking findings: a correctness defect; a regression; a Salesforce-compatible
behavior change without a matching `NATIVE` line; a Glade-specific behavior
change without a cited local contract and regression test; a missing applicable
route twin; a deleted or loosened assertion without appropriate evidence;
third-party names or content; credentials, org ids or personal paths.
Everything else is a comment. The reviewer leaves the branch unchanged and
returns findings to the author. After changes are requested, the coder fixes
on the branch without rebasing. Review the new commits and their interaction
with earlier changes on the updated head.

Docs-only PRs, and test or fixture PRs that only add, need no review. CI still
gates them.

### 3.9 Merge

The coordinator squash merges after `Required CI` passes on the PR and review
is done. `main` does not require a branch to be up to date and there is no
merge queue: a PR with a green `Required CI` on its current head merges even
when `main` has moved, and the push run on `main` is the backstop. For a train
PR the required run is the full suite, on the exact head (section 3.12). Prefer an integration train (section 3.12) when several PRs
are ready together. The squash
message is the PR title plus applicable `NATIVE` lines or local contract
citations. The branch is deleted on merge.
The coordinator closes the ticket with the PR link.
If the branch conflicts with `main`, resolve the conflict, rerun the focused
tests and push; do not rewrite history under a running check. Do not merge a
train or `main` into a component PR branch to refresh it; that discards its
green CI result.

#### Artifact and worktree closeout

The job that creates a temporary file, process or checkout owns its cleanup.
Use a fresh private directory for each job. Register `trap`, `finally`,
`t.Cleanup` or `t.after` immediately after acquisition. Stop children before
removing files. Keep summaries and required evidence separate from disposable
compiler outputs, extra checkouts, databases, traces and intermediate logs.
Report the location of recoverable scratch if cleanup fails.

On success, remove disposable output. For a failure, retain a short diagnosis
and only the extra evidence needed to reproduce it. Preserve required release
events and summaries, native evidence and current and rollback builds. Avoid
copying verbose logs into multiple reports. Never use a repository-wide clean
command as an agent exit hook.

After merge, the worktree owner checks that the exact change landed (including
squash merges), the checkout has no active job, lock, unique work or needed
ignored files, and the task no longer needs the branch. Inspect
`git worktree list --porcelain` and `git status --short --ignored` in the
relevant checkout. From outside it, use `git worktree remove "$worktree_path"`
only on the temporary worktree created for this job. Leave managed worktrees to
their client. If ownership or state is uncertain, leave the worktree in place
and report why. Never use age alone or force removal.

### 3.10 Nightly real-project suite

Each night `main` is built and run against pinned real projects: the
synthetic shape projects in this tree and external projects configured
outside this repository. Each project has a golden result file, and the run
prints the diff. A NEW failing test or diagnostic is red: the coordinator
bisects the day's merges along the first-parent chain, reverts or fixes
forward, and opens a ticket with a synthetic repro either way. A golden
changes only in a PR that cites the native row or states the intended
change.

### 3.11 Release

1. Run the nightly and full real-project tier on the exact candidate. The
   release notes record the checks passed; failures are limited to known issues
   listed there, per [RELEASE_POLICY.md](RELEASE_POLICY.md#release-gate).
2. Measure the performance aggregate with matched outcomes and report the scope;
   the notes carry only measured numbers.
3. Write and review the release notes. Run the first project check from
   [INSTALL.md](INSTALL.md) on a real Salesforce DX project before tagging.
4. Before opening or updating the release PR, run `scripts/ci-local-all` on
   the clean candidate tree. On the exact release tree, pass
   `scripts/release-check.sh`, `gofmt -l .`, `go vet -trimpath ./...`,
   `go test -count=1 ./scripts` (in a real checkout with `jq` and Node), and
   `go test ./internal/repoguard`.
5. Check the diff since the last tag for third-party names, personal paths,
   org ids and credentials: `scripts/leak-scan.sh` over the whole range, and
   `scripts/leak-scan-commits.sh <last-tag>..<candidate>` for the commit that
   introduced each finding. Both fail when `LEAK_SCAN_DENYLIST` is empty;
   `LEAK_SCAN_ALLOW_EMPTY_DENYLIST=1` skips the denylist entries with a
   warning, never the path checks.
6. After merge and before tagging, verify the exact candidate's main-push
   `Required CI` and trusted `Salesforce Correctness` authorities as specified
   in the release policy, including its limited tree-attestation alternative
   and the bound tools commit. Check the separate
   `Browser`, `Race` and `Security` workflows as required operator checks.
7. Tag and publish per [DISTRIBUTION_WORKFLOW.md](DISTRIBUTION_WORKFLOW.md).
8. Install and run `glade doctor` on one machine from the published archive.

No step repeats on an unchanged tree. A gap found while qualifying a release
is fixed before the tag unless the maintainer decides otherwise.

### 3.12 Integration trains and component branches

Component branches are small, one ticket each. The coder validates a component
branch with build, vet and the focused tests for the change, then pushes it.
The full suite is not run per component. A train's pull request, from a
`train/*` or `release/*` branch, runs the full suite once as its `Required CI`
check; there is no separate fast lane and no dispatch. The train merges when
that run is green on the exact head and the train review approves. The full
run on the push to `main` is then confirmation, not the first full test.
New commits on the train restart the run.

- Train: the coordinator combines several approved PRs into one branch built
  from their heads and opens one PR. It gets one `Required CI` run and one
  review of the merge resolutions only; the component diffs were already
  reviewed.
- CI before review: a reviewer starts on a head only after `Required CI` is
  green on that exact head. A PR enters a train on its own green head. New
  commits restart both.
- Version constants: `SemanticABI`, `PlatformABI` and `testRuntimeCacheABI` are
  not bumped on component branches or in trains. One bump per release is made
  at the cut, in the release PR. Component PRs state which bump class they need.
- Corpus and real-project runs from section 3.10 and 3.11 are reused when the
  product tree is identical to the one already measured.

The fast PR lane (section 3.7) is the only CI a component PR needs before
review.

## 4. Change classes

Every ticket and PR names one class: `docs`, `tests`, `tooling`, `behavior`,
`performance` or `generated`.

| Class | Covers | Needs | Does not need |
| --- | --- | --- | --- |
| `docs` | documentation only | PR, CI | review, rows |
| `tests` | tests or fixtures only | PR, CI; when an existing assertion is deleted or changed: applicable native row or local contract per change and a review | review for pure additions |
| `tooling` | CI, scripts, build, release tooling | PR, CI; the lane and inventory tests when lanes change | rows |
| `behavior` | parser, sema, vm, soql, dml, storage, Visualforce, LWC, server behavior | native rows for compatibility or a local contract for Glade-specific behavior, test first, applicable route twins, review, the ABI bump below | |
| `performance` | speed or memory with identical outcomes | a matched before/after outcome comparison with its scope and the targeted benchmark in the PR; the release measures the aggregate | per-PR project measurement |
| `generated` | generated files, including the standard-object schema ([STANDARD_OBJECT_SCHEMA.md](STANDARD_OBJECT_SCHEMA.md)) | change the input or the generator, regenerate, commit both | hand edits |

ABI bumps, once per release at the cut (section 3.12); a component PR names
the bump class it needs instead of changing the constant:

- `SemanticABI` in `internal/sema/sema.go`: any non-test change under
  `internal/sema`, `typesys`, `apexast`, `apexlang`, `ir`, `project`, `schema`,
  `sobject`, `semanticcache`, `frontendcache` or `codeintel`.
- `PlatformABI` in the same file: any change to a file under `internal/vm` or
  `internal/sema` whose name starts with `platform_`, `builtin_` or
  `generated_platform_`, or ends in `_overlay.go`.
- `testRuntimeCacheABI` in `internal/apextest/startup_cache.go`: any non-test
  change under `internal/vm`, `apextest`, `dml`, `soql`, `sosl`, `storage`,
  `automation`, `startupcache`, `trace` or `apexlog`, and every `SemanticABI`
  bump.
- `DAPCacheVersion` in `internal/startupcache/cache.go`: only when the debug
  adapter cache layout changes.

Raise the number by one at the cut. Tests that pin a version or a
per-version counter change in the same release PR, with the reason in the
message.

## 5. Stop and ask

Stop and ask the coordinator, in the PR or the ticket, when:

1. a Salesforce-observable compatibility change has no native row and you
   cannot capture one;
2. the fix needs files outside your owned set, a generated output, or an ABI
   constant that another open PR also changes (look at the open PRs);
3. a test that passes on `main` fails on your branch and an hour of work has
   not explained it;
4. the change would alter a public support claim, a hosted boundary, or an
   excluded area (Slack, DataWeave, or hosted ConnectApi services). ConnectApi
   passive shapes and documented test behavior are supported; see
   [RELEASE_POLICY.md](RELEASE_POLICY.md#salesforce-api-versions).

Everything else: decide from this document and state the decision in the PR.

## 6. For agents

Work from the task's goal, owned files, evidence and completion checks. Use
the PR as the durable report when one is requested. Give the user a concise
result, including failed or skipped checks and any substantial retained files.
Close out scratch on every exit. Add commits during review only for findings
or red CI. Never rewrite history under a running check.

## Appendix A: coder brief

```text
Ticket: <id> <title>
Base: origin/main at <sha>. Branch: <prefix>/<ticket>-<slug>. Worktree: <path>.
Owned files or packages: <list>. Do not touch: <list>.
Change class: <docs | tests | tooling | behavior | performance | generated>.
Acceptance: <observable outcomes, one per line>.
Evidence: <native rows or "capture needed: <cases>" for compatibility; local contract for Glade-specific behavior>.
Done: <checks and authorized delivery steps>. Temporary output removed.
Retained artifacts: <path, size and reason, if any, in the private handoff>.
Rules: docs/WORKFLOW.md sections 3 to 5, and AGENTS.md.
```

## Appendix B: review instructions

```text
Review pull request <url> for glade (an offline Salesforce Apex runtime in Go).
Read-only. Report every finding in one pass. Leave fixes to the author.
Check in this order:
1. Each Salesforce-observable compatibility change has a NATIVE line citing org.tsv:<line> at a
   matching route and API. Each Glade-specific change cites its local contract and regression test.
2. Verify the test commit precedes the fix and fails for the expected reason.
   Replay the focused test when the proof is incomplete or disputed.
3. Route twins: a test for each route that reaches the changed code (anonymous, @IsTest, runner,
   server, hosts; use the applicable current supported version, floor, and 67.0 for Apex where
   relevant to Salesforce compatibility).
4. Check the results for this head. Rerun focused tests for uncovered risks
   or disputed results. Compare failures with the merge base. Regressions block.
   Only run focused apextest selections locally.
5. No deleted or loosened assertion without a matching native row or local contract.
   No third-party project names or content.
   No org ids, aliases, personal paths or credentials.
6. For sema or typesys changes, verify the TestCorpusShape result at HEAD.
   Reproduce it if missing.
First line: `APPROVE <head sha>` or `CHANGES <head sha>: <one line>`. Then list only blocking
findings as file:line with the rule broken. Everything else is a comment.
```

## Appendix C: capture request

```text
Behavior: <one sentence>
Apex and metadata: <complete synthetic source>
APIs: <applicable current supported version> and <floor>; 67.0 for Apex where relevant
Routes: <anonymous | @IsTest | runner | server | Visualforce | LWC>
Org shape: <features, settings, permission sets>
Output: org.tsv with id, api, route, compiled, success, outcome; public provenance with
API versions, timestamps and replay details in the file and format required by its
consumer (see section 3.3). Scrub org ids, aliases, usernames and personal paths.
```

## Appendix D: glossary

- Native row: one observed Salesforce result (a line of `org.tsv`) with
  public provenance in the file and format its consumer requires (section 3.3).
- Route: the path by which code reaches the runtime: anonymous Apex, an
  `@IsTest` class, the project test runner, the server API, a Visualforce or
  LWC host.
- Route twin: the same case on another route.
- Floor: the lowest supported API version, 50.0 for Apex, LWC and
  Visualforce.
- Golden: the committed expected result of a real-project run.
- Change class: section 4.
