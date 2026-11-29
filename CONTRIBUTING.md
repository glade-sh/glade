# Contributing to Glade

Start with a [workflow question or bug report](https://github.com/glade-sh/glade/issues/new/choose).
For security reports use [private reporting](https://github.com/glade-sh/glade/security/advisories/new),
not a public issue. If GitHub reporting is unavailable, use
[security@glade.sh](mailto:security@glade.sh). Be specific and respectful;
discuss behavior and evidence, not the person reporting it. Read the
[code of conduct](CODE_OF_CONDUCT.md) and send private concerns to [conduct@glade.sh](mailto:conduct@glade.sh).

## Share a useful reproduction

Include `glade version`, OS/architecture, source API version, the exact command,
expected/actual result, selected/executed test counts, and a minimal public
project or fixture. Remove credentials, private paths, private package names,
proprietary source, customer records, and unredacted support bundles.
Do not assume a closed issue is private.

Use owned fixtures, public Salesforce behavior/docs, public grammars, or
authorized black-box comparisons. Never copy Salesforce implementation code
or private customer code into a fix. Label compile-only, local runtime,
deterministic harness, and Salesforce comparison evidence separately.

## Put the change in the right repository

- **Glade:** parser/checker, runtime, CLI, test runner, schema/storage, servers,
  editor/browser interfaces, user docs, and release distribution.
- **[Glade Tools](https://github.com/glade-sh/glade-tools):** maintenance
  fixtures/scanners, capability catalogs, generated ledgers, compatibility
  reports, and first-party plugin sources.

Tools may depend on Glade; Glade must not depend on Tools internals. Regenerate
maintenance-owned reports through Tools rather than editing their output alone.
Read [AGENTS.md](AGENTS.md), [contributor setup](docs/AI_SETUP.md), and the
surrounding code before changing behavior.

## Keep the fix focused

Preserve unrelated work. For a bug fix, add a regression that fails on the
original behavior, make the smallest shared-root-cause fix, then rerun the same
test. For a behavior-preserving refactor, use a passing baseline and rerun the
same checks afterward. Match documentation checks to the content changed. Do
not change valid Salesforce source merely to accommodate a Glade limitation.

Use the Go version in `go.mod` and a C compiler with CGO enabled. Run the
affected package first, then the boundary checks:

```bash
CGO_ENABLED=1 go test ./internal/playground -count=1
CGO_ENABLED=1 go test ./internal/gladecli -count=1
CGO_ENABLED=1 go test ./internal/repoguard -count=1
```

Use the package you actually changed in place of `internal/playground`. For
site changes, run `npm --prefix site test`, `npm --prefix site run build`, and
the affected Playwright checks. Use the existing parser-enabled source build
and [release policy](docs/RELEASE_POLICY.md) for integrated validation; a raw
build or a small local test gate is not release/Salesforce parity proof.

## Add tests with new functionality

Every pull request that adds major new functionality must add tests for it to
the automated suite in the same pull request. Bug fixes add a regression test
as described above. A pull request without the tests it needs does not merge.

## Follow the coding standards

- **Go:** format with `gofmt` and follow [Effective Go](https://go.dev/doc/effective_go)
  and [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments).
  CI fails on unformatted files (`scripts/ci-gofmt.sh`) and on `go vet`
  findings.
- **C:** do not hand-edit the generated parser in
  `third_party/glade-apex-parser`. Grammar changes follow its
  [upstream grammar](third_party/glade-apex-parser/README.md#upstream-grammar)
  process.
- **JavaScript (site and LWC toolchain):** match the surrounding code and
  keep `npm --prefix site test` passing.

## Sign off your commits

Glade uses the [Developer Certificate of Origin](https://developercertificate.org/)
(DCO). By signing off, you certify that you wrote the change or otherwise have
the right to submit it under the project license. Add a `Signed-off-by` line
to every commit with `git commit -s`:

```text
Signed-off-by: Your Name <you@example.com>
```

Use a name and email you control. A GitHub noreply address is fine.

## Open the pull request

Describe the change, validation commands and results, compatibility impact, and
any unverified behavior in the PR. Keep generated binaries, local evidence dumps,
private logs, and screenshots with private identifiers out of commits.

## How changes are reviewed

Every change to `main` goes through a pull request. A maintainer reviews it in
GitHub, leaving comments in the diff and approving or requesting changes. The
review checks:

- **Purpose.** The change is worth having and is scoped to one problem.
- **Salesforce alignment.** New or changed behavior matches native Salesforce
  behavior, with evidence (public docs, captured native results, or an
  authorized comparison). A change that is faster but less faithful is not
  accepted.
- **Tests.** Bug fixes include a regression test that fails without the fix.
  New functionality includes tests. Existing tests still pass.
- **Correctness and safety.** Error paths, untrusted input, file paths, and
  network or process calls are handled as the
  [assurance case](docs/ASSURANCE_CASE.md) describes. No secrets, private
  identifiers, or copied proprietary code.
- **Compatibility.** CLI output, config, storage, and plugin interfaces stay
  compatible, or the break is called out in the PR and the
  [release notes](docs/RELEASE_NOTES.md).
- **Docs.** User-visible changes update the matching docs.
- **Style.** The coding standards above, with `gofmt` and `go vet` clean.

A pull request is acceptable to merge when:

1. Required CI passes on the final commit.
2. Every commit has a DCO sign-off.
3. A maintainer has approved it and all review comments are resolved. While
   Glade has a single maintainer, the maintainer's own pull requests get the
   same checklist review, often with an automated review pass, before merge.

Unless explicitly stated otherwise, contributions intentionally submitted for
inclusion in Glade are licensed under the [Apache License 2.0](LICENSE).
