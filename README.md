<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="site/docs-src/public/logo-mark-topo.svg">
    <img src="site/docs-src/public/logo-mark-topo-light.svg" alt="Glade logo" width="96" height="96">
  </picture>
</p>

<h1 align="center">Glade</h1>

<p align="center">Test your Apex before you deploy it.</p>
<p align="center">
  <a href="https://glade.sh">Site</a> ·
  <a href="https://glade.sh/guide/quickstart">Quickstart</a> ·
  <a href="https://glade.sh/guide/support-map">What Glade runs locally</a> ·
  <a href="https://glade.sh/guide/security-trust">Security &amp; trust</a> ·
  <a href="https://github.com/glade-sh/glade/issues/new/choose">Feedback</a>
</p>
<p align="center">
  <a href="https://github.com/glade-sh/glade/actions/workflows/security.yml"><img alt="Security workflow" src="https://github.com/glade-sh/glade/actions/workflows/security.yml/badge.svg?branch=main"></a>
  <a href="https://scorecard.dev/viewer/?uri=github.com/glade-sh/glade"><img alt="OpenSSF Scorecard" src="https://api.scorecard.dev/projects/github.com/glade-sh/glade/badge"></a>
  <a href="https://www.bestpractices.dev/projects/17306"><img alt="OpenSSF Best Practices" src="https://www.bestpractices.dev/projects/17306/badge"></a>
</p>

Glade is an open-source, clean-room local Apex runtime and developer toolkit.
Run supported tests, inspect and debug code, and exercise local SOQL, DML, and
triggers without deploying to an org. Keep Salesforce for final validation
and hosted platform behavior.

Glade reads source and metadata from disk and executes supported behavior in
its own runtime. The CLI, VS Code extension, and local browser tools are
interfaces to that runtime—not a hidden Salesforce org.

Glade is an independent open-source project and is not affiliated with,
sponsored by, or endorsed by Salesforce. Salesforce and Apex are trademarks of
Salesforce, Inc.

## Run your first test

Packaged releases support macOS and Linux on `amd64` and `arm64`. You need
`curl`, a working Python 3, `mkfifo`, and either `shasum` or `sha256sum`. The
GitHub CLI (`gh`) is optional; with it, the installer also verifies release
attestations. See [Installation](https://glade.sh/guide/installation) for details, pinning, and
verification. Both routes below run without a Salesforce login.

```bash
curl -fsSL https://glade.sh/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
glade version
```

**Try the sample.** Run `RefinementServiceTest.createsAndLabelsFileRow` from the
bundled `refinement-service` example. No project is needed. Start in an empty
directory.

```bash
glade playground --example refinement-service --once --data-root glade-sample
cd glade-sample/workspaces/default
glade init --project . --yes
glade check --project .
glade test --project . --class RefinementServiceTest --method createsAndLabelsFileRow --no-progress
```

Expected: `1 selected, 1 passed, 0 failed`.

**Use my project.** Run these from the folder that holds `sfdx-project.json`.
Set `test_class` to an `@IsTest` class in your project.

```bash
test_class=RefinementServiceTest
test -f glade.yml || glade init --project . --yes
glade config validate --project .
glade doctor --project .
glade check --project .
glade test --project . --class "$test_class" --json --no-progress
```

A first result must name at least one executed test. The
[Quickstart](https://glade.sh/guide/quickstart) continues with a failing
assertion, VS Code, a breakpoint, and CI, and covers recovery. The
[installation guide](docs/INSTALL.md) covers macOS/Linux archives, pinning, and
verification. To build Glade yourself, see
[Build Glade from source](https://glade.sh/guide/build-from-source).
Building requires the Go version in `go.mod` and a C compiler with CGO enabled.
Contributors: read [AGENTS.md](AGENTS.md) and
[AI contributor setup](docs/AI_SETUP.md) for the repository workflow and
validation commands. The [CLI reference](docs/CLI_REFERENCE.md) lists built-in
commands, options, and usage examples.

## Three useful loops

| Job | Local result | Next step |
| --- | --- | --- |
| Develop and debug | Run one test, inspect a failure, set a breakpoint, fix and rerun | [Use Glade in VS Code](https://glade.sh/guide/editor) |
| Work with data | Seed isolated local state and exercise SOQL, DML, and triggers | [Work with local data](https://glade.sh/guide/workflows/local-data) |
| Automate feedback | Use the same CLI in an editor, advisory CI, or an AI-assisted workflow | [CI reports and artifacts](https://glade.sh/guide/ci-artifacts), [AI-assisted Apex with Glade](https://glade.sh/guide/ai-assisted-apex) |

LWC/Visualforce previews, local HTTP APIs, package contracts, and report tools
are deeper workflows. Start with [How Glade works](https://glade.sh/guide/modules)
or [Choose a Glade workflow](https://glade.sh/guide/workflows).

## Know the boundary

- Supported local behavior is not blanket Salesforce parity. Hosted services,
  live auth, deployment, exact Lightning Experience behavior, and final
  production validation remain with Salesforce.
- The supported window is Salesforce API 50.0-68.0 for Apex, LWC and
  Visualforce. LWC bundles below 58.0 are compiled with 58.0 semantics, and
  `glade doctor` still warns for an Apex default below 62.0. Apex source API
  below 50.0 is unsupported, even when a project loads.
  Execute Anonymous admits Tooling GET at API 38.0–68.0, Tooling POST at 65.0–68.0,
  and native Apex SOAP at 38.0–68.0 (legacy SOAP has its own routing rules). Checked HTTP endpoints are 60.0 and 65.0–68.0 (default 65.0).
  CLI `glade exec` preserves project source versions without the HTTP gate.
- The opt-in DataWeave toolchain runs CSV-to-typed-Apex scripts in local tests.
  ConnectApi supports a local plain-text Account record feed, type shapes, and
  selected test behavior. Hosted ConnectApi services require Salesforce.
- Glade runs [local Apex Slack app tests and previews](https://glade.sh/guide/local-api-server#preview-an-apex-slack-app).
  Slack app installation, OAuth, and hosted delivery require Salesforce and Slack.
- Local test isolation is not an OS sandbox. Plugins run as your user.
  Review network use by custom code and external AI providers.
- Preview and deterministic harness behavior have named limits. A supported
  harness row does not implement the corresponding live hosted service.

Use [What Glade runs locally](https://glade.sh/guide/support-map),
[v0.4.3 known issues](docs/KNOWN-ISSUES.md),
[Known limitations](https://glade.sh/guide/known-limitations), [stdlib ledger](docs/STDLIB_COVERAGE.md),
[compatibility policy](docs/COMPATIBILITY.md), and
[Apex language contract](docs/APEX_LANGUAGE_COMPATIBILITY.md) for detail.
Counts apply to their named catalogs, not all Salesforce behavior.

## Optional first-party plugins

[Glade Tools](https://github.com/glade-sh/glade-tools) contains maintenance and
extension workflows. `@glade/performance` provides advisory scans;
`@glade/orgpackage` supports package contracts; `@glade/compat` is
maintainer-facing compatibility tooling. Product and plugin versions are
independent—verify the pairing your team uses.

See [plugin installation and trust](docs/PLUGINS.md). Glade Tools source and
first-party plugin archives are licensed under Apache-2.0 and carry project and
bundled dependency notices. Base Glade does not depend on Tools internals.

## Feedback and contributions

[Report a bug or tell us about your workflow](https://github.com/glade-sh/glade/issues/new/choose).
Include version, OS/architecture, command, expected/actual result, test count,
and a minimal public reproduction. Do not share proprietary source, private
package names, credentials, or customer records.

Use [private vulnerability reporting](https://github.com/glade-sh/glade/security/advisories/new)
for security issues. See [SECURITY.md](SECURITY.md) and
[CONTRIBUTING.md](CONTRIBUTING.md). To evaluate one representative path before
making Glade a merge gate, see
[Pilot Glade on a real project](https://glade.sh/guide/tester-field-guide).

Glade-authored source, documentation, examples, site source, and the VS Code extension
are licensed under the [Apache License 2.0](LICENSE). Copyright 2026 Matt Simonis.
The [code of conduct](CODE_OF_CONDUCT.md) uses the Contributor Covenant 2.1.

## References

- [CLI reference](https://glade.sh/reference/cli)
- [Project configuration](docs/CONFIG.md)
- [Local Apex testing](docs/LOCAL_TESTING.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Editor and debug setup](docs/EDITOR.md)
- [Local LWC shell](docs/LWC_LOCAL_SHELL.md)
- [Security and release trust](docs/SECURITY_TRUST.md)
- [Release policy](docs/RELEASE_POLICY.md)
- [Release notes](docs/RELEASE_NOTES.md)
