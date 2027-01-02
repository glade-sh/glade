## Ticket and change class

Write `n/a: <reason>` in any field that does not apply.

Ticket: <issue number or id>. Change class (one): docs | tests | tooling | behavior | performance | generated.
See [docs/WORKFLOW.md](../docs/WORKFLOW.md) section 4 for what each class needs.

## What changes for a user

<one to three sentences, or "none" for an internal change>

## Evidence (behavior changes)

```
NATIVE <behavior> <path>/org.tsv:<line> <route> <api>
```

One line per Salesforce-observable compatibility change. For Glade-specific
behavior without a Salesforce counterpart, cite the local contract and regression
test instead. If both apply, provide both forms of evidence.
Fail-before: test commit `<sha>` fails on its own; fix commit `<sha>`.
Route twins (the same case on each route that reaches the change, such as anonymous Apex and a test method): <routes covered, or `n/a: <reason>`>.

## Checks run

| Check | Command | Result |
| --- | --- | --- |
| Focused tests | `CGO_ENABLED=1 go test ./internal/<pkg> -run '...'` | |
| Package tests, once (apextest: focused `-run` tests; CI runs 24 shards) | `CGO_ENABLED=1 go test ./internal/<pkg>` | |
| Repository guard | `CGO_ENABLED=1 go test ./internal/repoguard` | |
| Format and vet | `bash scripts/pr-check.sh --defer-abi --vet` (omit `--defer-abi` at release) | |

List every check not run and why. Zero selected tests are not a pass. For a
visible UI change, add sanitized desktop and mobile screenshots.

## Risk and revert

<what could break; how to revert, normally by reverting the squash commit>

## Checklist

- [ ] No third-party project names, paths or source; no credentials, org ids, aliases or personal paths.
- [ ] Generated files changed through their generator or input, and both committed.
- [ ] Every edit or deletion of an existing test cites the applicable native row or local contract.
- [ ] Named the required ABI bumps here, or applied them in the release PR ([workflow section 4](../docs/WORKFLOW.md#4-change-classes)).
- [ ] New package or new `t.Parallel` test: `scripts/ci-package-lanes.json` and the inventory tests updated.
- [ ] User-visible change recorded in `docs/RELEASE_NOTES.md` under Unreleased.
- [ ] The diff touches only the owned files; unrelated work is preserved.

Security-sensitive details belong in the project's private reporting channel, not in this public pull request.
