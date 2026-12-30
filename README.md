<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="site/docs-src/public/logo-mark-topo.svg">
    <img src="site/docs-src/public/logo-mark-topo-light.svg" alt="Glade logo" width="96" height="96">
  </picture>
</p>

<h1 align="center">Glade</h1>

<p align="center">Run Apex, LWC and Visualforce without an org.</p>
<p align="center">
  <a href="https://glade.sh/get-started">Get started</a> ·
  <a href="https://glade.sh/guide/">Guides</a> ·
  <a href="https://glade.sh/what-works">What works</a> ·
  <a href="https://glade.sh/reference/">Reference</a> ·
  <a href="https://glade.sh/help/">Help</a>
</p>
<p align="center">
  <a href="https://github.com/glade-sh/glade/actions/workflows/security.yml"><img alt="Security workflow" src="https://github.com/glade-sh/glade/actions/workflows/security.yml/badge.svg?branch=main"></a>
  <a href="https://scorecard.dev/viewer/?uri=github.com/glade-sh/glade"><img alt="OpenSSF Scorecard" src="https://api.scorecard.dev/projects/github.com/glade-sh/glade/badge"></a>
  <a href="https://www.bestpractices.dev/projects/17306"><img alt="OpenSSF Best Practices" src="https://www.bestpractices.dev/projects/17306/badge"></a>
</p>

Run tests, try anonymous Apex, and preview components and pages on your own
computer. No org login. No deploy. Free and open source, for macOS and Linux,
and for Windows in [releases with Windows archives](docs/INSTALL.md#windows-install).
Some features still need an org: [see which](https://glade.sh/what-works).

```console
$ glade test
1 selected, 1 passed, 0 failed

$ glade exec "System.debug('Hi');"
✓ Anonymous Apex executed
```

## What you can do

- [Run Apex tests](https://glade.sh/guide/workflows/apex-tests). All of them, or just what you changed.
- [Try anonymous Apex](https://glade.sh/guide/playground). Run a snippet from your terminal.
- [Preview LWC](https://glade.sh/guide/workflows/lwc-preview). Use a component in your browser.
- [Preview Visualforce](https://glade.sh/guide/workflows/visualforce-preview). Open a page with its controller running.
- [Debug in VS Code](https://glade.sh/guide/editor). Set a breakpoint and step through a test.
- [Run tests in CI](https://glade.sh/guide/workflows/ci). No org credentials needed.

LWC/Visualforce previews run with limits. LWC previews need Node.js 22 or 24.
Tests and Visualforce previews do not. All guides are at
[glade.sh/guide](https://glade.sh/guide/).

## Start with one test

You need macOS, Linux or Windows. On macOS and Linux you also need `curl` and
Python 3; on a Mac, `xcode-select --install` adds Python 3. On Windows, install
with `irm https://glade.sh/install.ps1 | iex` in PowerShell instead of step 1.

1. Install Glade. Add the second line to your shell profile to keep it.

   ```bash
   curl -fsSL https://glade.sh/install.sh | sh
   export PATH="$HOME/.local/bin:$PATH"
   ```

2. Open your project, the folder with `sfdx-project.json` in it.

   ```bash
   cd my-salesforce-project
   ```

3. Run a test class that already passes in your org.

   ```bash
   glade test --class MyTest
   ```

No setup file is needed. For pinned versions, release verification, manual
downloads and source builds, see
[Install options](https://glade.sh/guide/installation).

### No project handy?

```bash
curl -fsSLO https://glade.sh/case-status.zip
unzip case-status.zip
cd case-status
glade test
```

You should see `1 selected, 1 passed, 0 failed`. The sample also has one
Lightning web component and one Visualforce page.

## Will it work with my project?

Glade is not a full copy of Salesforce. Run your final tests in an org before
you release.

- **Runs in Glade:** classes, triggers, SOQL, DML, Apex tests and anonymous Apex.
- **Runs with limits:** LWC and Visualforce previews, permissions and sharing,
  Flow, managed packages, DataWeave and Slack previews.
- **Needs an org:** live logins, deploy and retrieve, email and event delivery,
  exact CPU limits.

Glade supports Salesforce API 50.0-68.0 for Apex, LWC and Visualforce. LWC
bundles at 50.0-57.0 are compiled with 58.0 rules. Apex below 50.0 runs as 50.0,
with a notice.

Read [What works](https://glade.sh/what-works),
[Known limits](https://glade.sh/guide/known-limitations),
[known issues](docs/KNOWN-ISSUES.md),
[compatibility policy](docs/COMPATIBILITY.md),
[stdlib ledger](docs/STDLIB_COVERAGE.md) and the
[Apex language contract](docs/APEX_LANGUAGE_COMPATIBILITY.md) for detail.
Local test isolation is not an OS sandbox, and plugins run as your user.

Glade is an independent open-source project and is not affiliated with,
sponsored by, or endorsed by Salesforce. Salesforce and Apex are trademarks of
Salesforce, Inc.

## Optional first-party plugins

[Glade Tools](https://github.com/glade-sh/glade-tools) contains maintenance and
extension workflows. `@glade/performance` provides advisory scans;
`@glade/orgpackage` supports package contracts; `@glade/compat` is
maintainer-facing compatibility tooling. Product and plugin versions are
independent—verify the pairing your team uses.

See [plugin installation and trust](docs/PLUGINS.md). Glade Tools source and
first-party plugin archives are licensed under Apache-2.0 and carry project and
bundled dependency notices. Base Glade does not depend on Tools internals.

## Help, bugs and contributions

Start with [Help](https://glade.sh/help/). [Report a bug](https://github.com/glade-sh/glade/issues/new/choose)
with the command, `glade version` and a small example. Leave out private code
and customer data.

Use [private vulnerability reporting](https://github.com/glade-sh/glade/security/advisories/new)
for security issues. See [SECURITY.md](SECURITY.md),
[Security](https://glade.sh/guide/security-trust) and
[Releases](https://github.com/glade-sh/glade/releases).

To contribute, read [CONTRIBUTING.md](CONTRIBUTING.md). Building from source
requires the Go version in `go.mod` and a C compiler with CGO enabled. For the
repository workflow, read [AGENTS.md](AGENTS.md) and
[AI contributor setup](docs/AI_SETUP.md). The
[CLI reference](docs/CLI_REFERENCE.md) lists built-in commands.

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
