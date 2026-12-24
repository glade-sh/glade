---
description: Find, install, lock and remove Glade plugins, and check what each one may call.
pageType: guide
canonicalTask: /guide/plugins
---

# Plugins

You do not need a plugin to check, test, run or preview code. Plugins add a few extra jobs as separate programs, installed and run through `glade plugins`. Glade Tools and the current first-party plugin archives use the Apache License 2.0 and carry project and linked-component notices. Plugin versions are independent of Glade's.

| Job | Plugin | Command |
| --- | --- | --- |
| Advisory performance scan of a project | `@glade/performance` | `glade performance scan --project .` |
| Capture an installed package's API from an org you are authorized to use | `@glade/orgpackage` | `glade package capture --target-org <alias> --namespace <ns> --output <file> --config-snippet` |
| Fixtures and support scanners for Glade itself (maintainers) | `@glade/compat` | [glade-tools notes](/maintainer/glade-tools) |

The performance scan is advice, not measurement: use a [trace](/guide/editor#profile-a-debug-log) to rank runtime cost. Captured packages are covered in [Project reports](/guide/rich-local-workflows#package-artifacts).

## Trust {#trust}

A plugin runs as your user with a reduced environment; Glade does not sandbox it. Review it before you install or link it. See [plugin security](/guide/security-trust#plugins).

## Install and manage {#install-manage}

```bash
glade plugins available
glade plugins install @glade/performance
glade plugins list
glade plugins which performance
glade plugins doctor
glade plugins remove @glade/performance
```

Direct archives and local links remain available for offline, private, and development use.

`performance` and `orgpackage` are short names for the two plugins. The default registry is `https://plugins.glade.sh/index.json`; `available` (or `search <words>`) lists it, and `info <name>` shows one. `which` names the plugin that owns a command.

For team and CI setups, record the set with `glade plugins lock` and `restore`; see [plugins in CI](/guide/workflows/ci#plugin-lock-files).

## Other sources {#third-party}

These names are made up; use a plugin you have reviewed.

```bash
glade plugins install @acme/quality@1.2.0
glade plugins install https://example.com/quality_1.2.0_darwin_arm64.tar.gz --sha256 <hash>
glade plugins link --exec ./glade-plugin-quality
```

A custom registry is set with `--registry`. A remote archive needs a pinned `--sha256`. A linked local program is trusted at once, is not copied or deleted by Glade, and does not travel to CI.
