---
pageType: guide
canonicalTask: /guide/plugins/first-party
---

# First-party plugins

First-party plugins ship heavier Glade workflows without adding them to the
default install. They use the same executable runtime as third-party plugins.

Install these only when the base local runtime is not enough for the job.

| Job | Plugin |
| --- | --- |
| Advisory project performance scan | `@glade/performance` |
| Capture a package contract from an authorized org | `@glade/orgpackage` |
| Extend and check Glade itself (maintainers) | `@glade/compat`, covered at the end of this page |

`@glade/compat` is not part of first-run setup.

::: tip Default registry
The default public registry is `https://plugins.glade.sh/index.json`. It serves `@glade/compat`,
`@glade/orgpackage`, and `@glade/performance`. Run
`glade plugins available` for the current published versions. Direct archives
and local links remain available for offline, private, and development use.
:::

## Before you start

Confirm `glade version` works. Choose the plugin for the task: advisory scans,
org-backed package capture, or contributor compatibility work. A base local
Apex check does not require a plugin.

## `@glade/performance`

Registry install:

```bash
glade plugins install @glade/performance
```

The short alias `performance` resolves to `@glade/performance`.

Commands:

- `glade performance scan --project .`

The performance plugin owns advisory Salesforce project performance scans. It
does not replace measured profiling. Use trace input when you need ranked
runtime cost.

## `@glade/orgpackage`

Registry install:

```bash
glade plugins install @glade/orgpackage
```

The short alias `orgpackage` resolves to `@glade/orgpackage`.

Commands:

- `glade orgpackage capture --target-org packaging --namespace pkg --output .glade/packages/pkg.glade-package.json --config-snippet`
- `glade package capture --target-org packaging --namespace pkg --output .glade/packages/pkg.glade-package.json --config-snippet`

Use an explicitly authorized Salesforce org for capture. The aliases and
namespace in the command examples must match that org and package.

The orgpackage plugin owns live Salesforce org capture for package artifacts.
The base `glade package capture` command is a bridge to that plugin when it is
installed or linked. Base Glade owns artifact loading, type checking, local
runtime boundaries, and optional source shims.

## Maintainer support tools

Common command roots:

- `glade compat ...`
- `glade surface ...`
- `glade local-tests ...`
- `glade post-parity ...`
- `glade examples ...`
- `glade dashboard ...`
- `glade gaps ...`
- `glade stdlib ...`

`@glade/compat` owns maintainer support tools, fixtures, surface ledgers, and
parity scanners. Its packaged manifest and registry row are authoritative for
the complete command-root list. Use the
[glade-tools maintainer guide](/maintainer/glade-tools) when you need it.
