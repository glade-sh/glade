---
pageType: guide
canonicalTask: /guide/plugins/lock-ci
---

# Plugin lock files and CI

`glade plugins lock` records exact plugin state for repeatable CI runs.

::: tip Default registry
The default public registry serves the three first-party packages. Its URL is
`https://plugins.glade.sh/index.json`; `glade plugins available` shows the
current published versions.
Direct archives and local links remain available for offline, private, and
development use.
:::

```bash
glade plugins install @glade/performance
glade plugins install @glade/orgpackage
glade plugins lock
glade plugins restore
```

## Before you start

Install the reviewed plugin set before writing a lock file. Commit that lock
file for CI, and restore on a compatible OS and architecture. Linked local
executables are not portable CI inputs.

## Lock file

`glade.plugins.lock.json` stores canonical package coordinates and exact asset
identity:

```json
{
  "version": 1,
  "plugins": [
    {
      "name": "@glade/performance",
      "version": "X.Y.Z",
      "registry": "https://plugins.glade.sh/index.json",
      "os": "darwin",
      "arch": "arm64",
      "sha256": "<archive-sha256>",
      "trust": "first-party",
      "publisher": "glade"
    }
  ]
}
```

`restore` never installs `latest`. It checks registry digests before download
and verifies the locked manifest version and archive digest.

## macOS development, Linux CI

A lock entry holds one archive digest, for one `os` and `arch`. `restore`
selects the registry asset for the machine it runs on and fails with
`registry asset checksum ... does not match lock` when that asset's digest
differs from the lock. A lock written on macOS arm64 therefore does not restore
on a Linux x86-64 runner.

Write the lock on the platform that restores it. For a Linux CI runner, run the
install and lock steps once in a Linux job or container, and commit the file it
produces:

```bash
glade plugins install @glade/performance
glade plugins lock
git add glade.plugins.lock.json
```

Developers on macOS install the same plugin with `glade plugins install` for
local use and do not run `restore` from that file. When the plugin version
changes, regenerate the lock on Linux again.

`glade plugins lock` and `glade plugins restore` use `glade.plugins.lock.json`
in the current directory. Run them from the repository root.

## CI

```bash
glade plugins restore
glade plugins doctor
glade test --project . --json
```

Community or unlisted installs in CI require `--yes` or a lock file. Linked
plugins are skipped by default because local paths are not portable.
