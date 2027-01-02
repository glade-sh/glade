---
name: review-pr
description: Review a Glade pull request or branch against evidence, regression and CI requirements and return a verdict.
---

# Review a pull request

This is a read-only review. Leave the branch, PR, tracked files and remote
state unchanged. Report all findings from the diff and evidence in one pass.

## Setup

Identify the base and head SHAs. Read the proposed change and its recorded
checks. Run the mechanical check on the proposed head if it covers evidence
you still need.

    git diff "$base...$head"
    bash scripts/pr-check.sh --base "$base" --head "$head" --defer-abi

Omit `--defer-abi` for a release PR. Inspect any reported ABI names in the
PR description. An explicit head SHA skips working-tree checks such as
formatting. Use CI evidence or omit `--head` in a clean checkout verified
at that SHA when those checks are needed.

## Check in this order

1. Evidence. Each Salesforce-observable change has a `NATIVE` line citing
   `org.tsv:<line>` at a matching route and API. Open the row and read it.
   Each Glade-only change cites a local contract and a regression test.
2. Scope. For each rule in the diff, name the rows that prove it. A rule that
   admits or rejects a shape with no row, or that keys on an identifier or
   literal, is blocking. Try one input the rows do not cover.
3. Fail-before. Verify the recorded test commit, command and expected
   behavior failure. Reproduce the focused test when proof is incomplete or
   the result is in dispute. Use the managed scratch procedure in `pr-ready`.
4. Route twins. List callers and overloads of each changed function. Each
   reachable route has a test.
5. Existing tests. Each deleted, loosened or skipped assertion, fixture or
   budget needs a row or contract. Confirm the focused pass at the reviewed
   head. For sema or typesys, check the `TestCorpusShape` result. Rerun focused
   checks for missing evidence or a suspected regression.
6. Correctness. Wrong results, races, values shared with a cache, stale cache
   keys, unbounded memory.
7. CI manifests. New packages, goroutines, `sync` use or `t.Parallel` tests
   have entries in `scripts/ci-package-lanes.json`; race coverage needs no
   manifest, the nightly race workflow runs every package outside the six
   big ones whole.
8. Public safety. No third-party names or content, org ids, usernames,
   personal paths or credentials, in the diff or in any commit of the branch.
   No file named for a ticket or review round.
9. CI. Verify the hosted `Required CI` result belongs to the reviewed PR head.
   A red gate is a finding. Name the failing checks. Component PRs use the
   applicable PR lane and train and release PRs automatically run the full
   lane. For a local branch without a PR, state which hosted checks remain
   pending.

## Verdict

First line exactly one of:

    APPROVE <head sha>
    CHANGES <head sha>: <one line>

Then findings as `file:line`, each marked:

- `[P1]` blocks: correctness defect, regression, behavior without a row, a
  rule broader than its rows, private material, a failing check.
- `[P2]` fix in this PR: missing fail-before, missing route twin, loosened
  assertion, missing manifest entry.
- `[note]` everything else. Notes do not affect the verdict.

Do not request changes for style, naming taste, extra tests beyond the above,
or work outside the PR's scope. ABI constants are bumped at the release cut; a
PR that names its bump class is correct.

State which results you reviewed, which checks you reran, and which
remain pending. Remove any disposable resources created for the review.
