---
pageType: guide
canonicalTask: /guide/plugins/install-manage
---

# Install and manage plugins

Use canonical coordinates for registry installs. Review the executable and
[plugin trust boundary](/guide/security-trust#plugins) before installation.
The first-party examples below install from the default registry. `@acme/quality`
appears only in the third-party section; it is an illustrative coordinate, not
an advertised package.

::: tip Default registry
The default public registry is `https://plugins.glade.sh/index.json`. It
serves `@glade/compat`, `@glade/orgpackage`, and `@glade/performance` at
their current published versions. Use `glade plugins available` to inspect
them. Direct archives and local links remain available for offline, private,
and development use.
:::

```bash
glade plugins available
glade plugins install @glade/performance
glade plugins install @glade/orgpackage
```

The short aliases `performance` and `orgpackage` resolve to
`@glade/performance` and `@glade/orgpackage`.
Registry installs appear by canonical coordinate in `plugins list`,
`plugins which`, and `plugins doctor`. Linked development plugins without a
catalog coordinate use their manifest name.

## Before you start

Confirm `glade version` works and inspect the configured registry with
`glade plugins available`. Plugin installation does not require a Salesforce
project. Review executable trust before installing or linking a package.

## Find and inspect

```bash
glade plugins available
glade plugins search
glade plugins info @glade/performance
glade plugins list
glade plugins which performance
glade plugins which orgpackage
glade plugins doctor
```

`available` lists every plugin in the configured marketplace. Bare `search`
lists the same catalog; add a query to filter it. `which` reports the
installed plugin that owns a command root. `doctor` checks installed
executables and manifests.

## Third-party plugins

These coordinates are fictional. Substitute a reviewed plugin from your own
registry. To pin a version, add it after the name:

```bash
glade plugins search quality
glade plugins info @acme/quality
glade plugins install @acme/quality@1.2.0
```

## Remove and restore

```bash
glade plugins remove @glade/performance
glade plugins lock
glade plugins restore
```

Lock files record canonical names, exact versions, platform, registry, and
archive digest.

## Local development

```bash
go build -o ./glade-plugin-quality ./cmd/glade-plugin-quality
glade plugins link --exec ./glade-plugin-quality
```

Linked plugins are recorded in installed state. Glade does not copy the binary
and does not delete it during removal.
