---
pageType: hub
canonicalTask: /guide/plugins
---

# Plugins

Most Glade work does not require plugins. The base runtime covers local Apex
checks, focused tests, anonymous Apex, SOQL, DML, local data, VS Code, and CI
output.

Use plugins when you need a first-party extension that stays outside the base runtime.
Glade plugins are standalone executables installed and run through
`glade plugins`.

::: info First-party licensing
Glade Tools source and current first-party plugin archives use the
Apache License 2.0 and carry project and linked-component notices. Product and
plugin versions are independent. The [Quickstart](/guide/quickstart) needs no
plugin.
:::

::: tip Default registry
The default public registry at `https://plugins.glade.sh/index.json` serves
`@glade/compat`, `@glade/orgpackage`, and `@glade/performance`.
`glade plugins available` shows the current published versions. Base Glade
install and local Apex workflows do not require plugins. Direct archives and
local links remain available for offline, private, and development use.
:::

## Choose by task

| I want to | Plugin | Command |
| --- | --- | --- |
| Check, test, query, or run Apex locally | None. The base runtime covers it. | [Quickstart](/guide/quickstart) |
| Scan a project for advisory performance findings | `@glade/performance` | `glade performance scan --project .` |
| Capture an installed package's contract from an authorized Salesforce org | `@glade/orgpackage` | `glade orgpackage capture ...` |
| Run compatibility fixtures and support scanners for Glade itself | `@glade/compat` (maintainers) | [glade-tools maintainer guide](/maintainer/glade-tools) |

Install the first two from the default registry:

```bash
glade plugins available
glade plugins install @glade/performance
glade plugins install @glade/orgpackage
```

The short aliases `performance` and `orgpackage` resolve to
`@glade/performance` and `@glade/orgpackage`. After `@glade/orgpackage` is
installed or linked, `glade package capture ...` dispatches to
`glade orgpackage capture ...`.

## Maintainer support tools

`@glade/compat` is a first-party maintainer plugin. It carries compatibility
fixtures, runtime capability reports, compatibility dashboards, and support
scanners used to extend and check Glade itself. Keep that work out of the
base runtime. Use the maintainer lane when you need it.

## Registry and third-party plugins

```bash
glade plugins available
glade plugins search
glade plugins search quality
glade plugins info @acme/quality
glade plugins install @acme/quality
```

`@acme/quality` and its archive URL are illustrative examples. Substitute a
real reviewed plugin and digest; those examples do not advertise an available
package.

Registry catalogs are configured. Third-party publishers can also use a custom
registry or a direct archive URL. `available` and bare `search` list the
installable catalog before you know a plugin name.

Install a remote archive only with a pinned digest:

```bash
glade plugins install https://github.com/acme/glade-plugin-quality/releases/download/v1.2.0/glade-plugin-quality_1.2.0_darwin_arm64.tar.gz --sha256 <hash>
```

Team and CI lock files should restore registry or archive installs.

## Plugin docs

<div class="docs-route-grid">
  <a class="docs-route-card" href="/guide/plugins/first-party">
    <strong>First-party plugins</strong>
    <span>Choose first-party workflows when the base runtime is not enough.</span>
  </a>
  <a class="docs-route-card" href="/guide/plugins/install-manage">
    <strong>Install and manage</strong>
    <span>Install registry, archive, and linked plugins.</span>
  </a>
  <a class="docs-route-card" href="/guide/plugins/lock-ci">
    <strong>Lock files and CI</strong>
    <span>Restore the same plugin set on another machine.</span>
  </a>
</div>
