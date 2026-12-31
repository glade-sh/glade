# Glade CLI Reference

The built-in command options below follow the help shipped with this checkout.
Run `glade <command> --help` for the options in your installed version, or
`glade help commands` to list commands.

Project examples use a Salesforce DX project. For the local database and
Refinement Service examples, load the bundled project into an unused playground
workspace. Choose a new name if `refinement-docs` is already in use.

```sh
glade playground --example refinement-service --workspace refinement-docs --once
```

Run the examples from the directory printed on the `Project` line.

Most subcommands share their parent command’s help. The usage forms show which
options apply to each subcommand. Plugins provide their own help.

**Global options**

| Flag | Description |
| --- | --- |
| `--help, -h` | Show help. |
| `--version` | Print the version, commit, and semantic and platform ABI versions. `glade version` prints the version alone. |
| `--json, -j` | Request JSON output. Interactive and streaming modes report a usage error in JSON. |
| `--sibling-dependencies` | Opt in to resolving declared Salesforce DX package dependencies from sibling project directories. Off by default. |

[check](#check) · [completion](#completion) · [config](#config) · [dap](#dap) · [db](#db) · [debug](#debug) · [dev](#dev) · [doctor](#doctor)

[editor](#editor) · [examples](#examples) · [exec](#exec) · [explain](#explain) · [help](#help) · [init](#init) · [inspect](#inspect) · [lsp](#lsp)

[org](#org) · [package](#package) · [parse](#parse) · [playground](#playground) · [plugins](#plugins) · [profile](#profile) · [refactor](#refactor) · [report](#report)

[schema](#schema) · [server](#server) · [support](#support) · [test](#test) · [toolchain](#toolchain) · [tui](#tui) · [update](#update) · [version](#version)

## check

Run semantic checks over a project.

**Usage**

```text
glade check [--project <root>] [--format text|json|sarif|github] [--output <path>] [--no-cache] [--cpu-profile <path>] [--mem-profile <path>] [--perf-json <path>] [--progress|--progress-json|--no-progress]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--project <root>` | Project root. Defaults to current directory. |
| `--json` | Write semantic result as JSON. |
| `--progress` | Show progress on stderr; uses a progress bar on TTY and line output when redirected. |
| `--progress-json` | Print NDJSON progress events to stderr. |
| `--no-progress` | Disable progress. |
| `--quiet` | Alias for --no-progress. |
| `--format <mode>` | Output format: text, json, sarif, or github. |
| `--output <path>` | Write the selected output format to a file. |
| `--no-cache` | Bypass semantic disk and memory caching for this run. |
| `--cpu-profile <path>` | Write a CPU profile for this check run. |
| `--mem-profile <path>` | Write a heap profile after this check run. |
| `--perf-json <path>` | Write opt-in check performance counters as JSON. |

**Examples**

```text
glade check --project .
glade check --project . --format sarif --output glade.sarif
glade check --project . --format github
```

## completion

Generate shell completion scripts.

**Usage**

```text
glade completion bash|zsh|fish
```

**Install**

```text
bash: source <(glade completion bash)
zsh:  glade completion zsh > ~/.zsh/completions/_glade
fish: glade completion fish > ~/.config/fish/completions/glade.fish
```

**Examples**

```text
glade completion zsh > ~/.zsh/completions/_glade
glade completion fish > ~/.config/fish/completions/glade.fish
```

## config

Inspect, validate, and create glade.yml.

**Usage**

```text
glade config show [--project <root>] [--json]
glade config validate [--project <root>]
glade config init [--project <root>] [--yes] [--force] [--namespace <name>] [--package-dir <path>] [--feature <name>]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--project, -p <root>` | Project root. Defaults to current directory. |
| `--json, -j` | Write config show output as JSON. |
| `--yes, -y` | Accept inferred defaults when creating glade.yml. |
| `--force, -f` | Overwrite an existing glade.yml. |
| `--namespace, -n <name>` | Default package namespace. |
| `--package-dir <path>` | Package directory. Repeat for more than one. |
| `--feature <name>` | Org feature. Repeat for more than one. |

**Examples**

```text
glade config show --project .
glade config validate --project .
glade config init --project . --yes
```

## dap

Run the Debug Adapter Protocol server over stdio.

**Usage**

```text
glade dap [--project <root>] [--db <path>] [--dry-run]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--project <root>` | Default project root for launch requests. |
| `--db <path>` | SQLite local org path for DB-backed debug sessions. |
| `--dry-run` | Debug against the selected local org and discard changes made by Apex. |

**Examples**

```text
glade dap --project .
glade dap --project . --db .glade/envs/dev.sqlite
```

## db

Seed, import, reset, export, inspect, query, and describe a persistent local database.

**Usage**

```text
glade db ui [--project <root>] [--env <name>|--db <path>] [--port <port>|--addr <host:port>] [--no-open]
glade db --ui [--project <root>] [--env <name>|--db <path>] [--target-org <alias>] [--object <Object>]
glade db seed [--project <root>] [--env <name>|--db <path>] [--json] [--progress|--progress-json|--no-progress] <fixture.json>
glade db seed --wizard [--project <root>] [--env <name>|--db <path>] <fixture.json>
glade db import sf [--target-org <alias>] [--project <root>] [--env <name>|--db <path>] [--object <Object>|--query <soql>] [--fields Id,Name] [--limit <n>] [--json]
glade db import sf [--target-org <alias>] --list-objects [--category all|standard|custom] [--json]
glade db reset [--project <root>] [--env <name>|--db <path>] [--json]
glade db export [--project <root>] [--env <name>|--db <path>]
glade db inspect [--project <root>] [--env <name>|--db <path>] [--json]
glade db query [--project <root>] [--env <name>|--db <path>] --json [--limit <n>] [--query-all] <soql>
glade db describe [--project <root>] [--env <name>|--db <path>] --json [ObjectName]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--allow-public-demo` | Allow access to a network-exposed disposable demo without a capability or issued credential. |
| `--env <name>` | Project local data environment. Defaults to dev at .glade/envs/dev.sqlite. |
| `--db <path>` | Explicit database path override. |
| `--project <root>` | Project root for schema bootstrap. |
| `--ui` | Open the TUI on the data board. |
| `--addr <host:port>` | Address for glade db ui. Defaults to 127.0.0.1:0. Network-reachable binds require GLADE_SERVER_PUBLIC=1. |
| `--port <port>` | Port for glade db ui on 127.0.0.1. |
| `--open` | Open the browser record manager. |
| `--no-open` | Start glade db ui without opening a browser. |
| `--ready-file <path>` | Write glade db ui readiness details as JSON. |
| `--json` | Write structured JSON output. |
| `--wizard` | Print a seed and inspect command pair. |
| `--limit <n>` | Limit glade db query rows or generated Salesforce import rows. Generated imports default to 25. |
| `--query-all` | Include soft-deleted rows in supported local or Salesforce import queries. |
| `--target-org, -o <alias>` | Salesforce CLI target org for import. |
| `--object <Object>` | Object to import. Can be repeated. |
| `--fields <list>` | Comma-separated fields for generated import queries. Defaults to Id,Name. |
| `--query <soql>` | Raw SOQL query for Salesforce import. |
| `--list-objects` | List importable Salesforce objects instead of seeding rows. |
| `--category <name>` | Object list category: all, standard, or custom. |
| `--progress` | Show progress on stderr; uses a progress bar on TTY and line output when redirected. |
| `--progress-json` | Print NDJSON progress events to stderr. |
| `--no-progress, --quiet` | Disable progress. |

**Examples**

```text
glade db ui --project .
glade db inspect --project .
glade db seed --wizard --project . seed.json
glade db seed --project . --progress seed.json
glade db inspect --project . --env qa
glade db query --project . --json "SELECT Id, Name FROM Account"
glade db describe --project . --json Account
```

The bundled `seed.json` contains no records, so the query returns zero rows in a fresh database.
The import examples require the Salesforce CLI and an authenticated target org.

```text
glade db import sf --target-org devhub --project . --object Account --fields Id,Name --limit 25 --json
glade db import sf --target-org devhub --list-objects --category custom --json
```

## debug

Parse, profile, explain, analyze for editors, and synthesize from Salesforce debug logs.

**Usage**

```text
glade debug parse --log <path> [--json]
glade debug profile --log <path> [--json] [--format text|markdown]
glade debug explain --log <path> [--project <root>] [--min-confidence <n>] [--json]
glade debug editor --log <path> [--project <root>] [--min-confidence <n>] [--max-candidates <n>] [--json]
glade debug repro --log <path> [--project <root>] [--min-confidence <n>]
glade debug replay --log <path> [--project <root>] [--min-confidence <n>] [--entry-index <n>] [--json]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--progress` | Show progress on stderr. |
| `--progress-json` | Print NDJSON progress events to stderr. |
| `--no-progress, --quiet` | Disable progress. |
| `--log <path>` | Debug log path. Use - to read from stdin. |
| `--project <root>` | Project root for explain, editor, repro, and replay. |
| `--min-confidence <n>` | Minimum confidence for explain, editor, repro, and replay. |
| `--max-candidates <n>` | Maximum source candidates for editor analysis. |
| `--entry-index <n>` | Zero-based log entry index for replay from a source-backed frame. |
| `--json` | Write structured output where available. |
| `--format <mode>` | Profile output format: text or markdown. |

**Notes**

debug parse always writes parsed-log JSON on success; --json is a compatibility no-op for parse.
Replay works best with Apex Code: DEBUG minimum, FINER/FINEST for METHOD_ENTRY detail.
Use Database: INFO for SOQL/DML setup evidence and System: DEBUG for System.debug branch markers.
Use Apex Profiling: INFO for limits, Callout: INFO for HTTP paths, Validation/Workflow: INFO when automation changes data, Visualforce: INFO only for Visualforce entry points, and NBA/Wave/other feature categories: NONE unless used.

**Examples**

```text
glade debug profile --log apex.log
glade debug explain --log apex.log --project .
glade debug editor --log apex.log --project . --json
glade debug replay --log apex.log --project . --json
```

## dev

Run the human-focused local development cockpit.

**Usage**

```text
glade dev [--project <root>]
glade dev test [--project <root>] [--class <pattern>|--test <pattern>|--changed|--failed] [--out <runs-dir>]
glade dev watch [--project <root>] [--out <runs-dir>]
glade dev vf [--project <root>] [--port <port>|--addr <host:port>] [--ready-file <path>] [--open]
glade dev lwc [--project <root>] [--db <path>] [--port <port>|--addr <host:port>] [--ready-file <path>]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--test-timeout <dur>` | Per-test wall-clock cap for test or watch. Overrides GLADE_TEST_TIMEOUT (default 10m; 0 disables). |
| `--progress` | Show progress for a one-shot test run on stderr. |
| `--progress-json` | Print NDJSON progress events for a one-shot test run on stderr. |
| `--no-progress, --quiet` | Disable progress for a one-shot test run. |
| `--project <root>` | Project root. Defaults to current directory. |
| `--out <runs-dir>` | Run artifact directory. |
| `--all` | Run all tests. |
| `--class <pattern>` | Match case-insensitive substrings of the full Class.method test name; comma-separated alternatives; ignored in watch mode. |
| `--test <pattern>` | Match case-insensitive substrings of the full Class.method test name; comma-separated alternatives; ignored in watch mode. |
| `--changed` | Run tests affected since HEAD. |
| `--failed` | Rerun tests from the last failed run. |
| `--watch` | Watch during dev test. |
| `--watch-once` | Run one watch cycle and exit. |

**Examples**

```text
glade dev --project .
glade dev test --project . --class refund
glade dev test --project . --failed
```

### dev vf

Start a local Visualforce preview development server with hot reload.

**Usage**

```text
glade dev vf [--project <root>] [--port <port>|--addr <host:port>] [--ready-file <path>] [--open]
```

**Listener and progress flags**

| Flag | Description |
| --- | --- |
| `--project <root>` | Project root. Defaults to current directory. |
| `--port <port>` | Port on 127.0.0.1. |
| `--addr <host:port>` | Bind address. Network-reachable binds require GLADE_SERVER_PUBLIC=1. |
| `--ready-file <path>` | Write listener readiness details as JSON. |
| `--open` | Open the page in your browser, already signed in. |
| `--allow-public-demo` | Allow access to a network-exposed disposable demo without a capability or issued credential. |
| `--progress` | Show progress on stderr. |
| `--progress-json` | Print NDJSON progress events to stderr. |
| `--no-progress, --quiet` | Disable progress. |

**Preview feature**

Useful local /apex rendering for development. Not full hosted Salesforce
chrome, lifecycle, component-edge, getContent*, or PDF parity.
Pages render as the seeded local user. Set GLADE_VISUALFORCE_HTML_USER_ID to
use another User Id.

**Examples**

```text
glade dev vf --project . --open
glade dev vf --port 8080
glade dev vf --addr 127.0.0.1:0 --ready-file /tmp/glade-vf-ready.json
```

### dev lwc

Start a local LWC preview development shell with Salesforce-like context.

**Usage**

```text
glade dev lwc [--project <root>] [--db <path>] [--context <name>] [--open]
glade dev lwc [--project <root>] [--db <path>] [--target component|record-page|app-page|home-page|tab|url-addressable|record-action|global-action|utility-bar|flow-screen|flow-action] [flags]
```

**Listener and progress flags**

| Flag | Description |
| --- | --- |
| `--project <root>` | Project root. Defaults to current directory. |
| `--port <port>` | Port on 127.0.0.1. |
| `--addr <host:port>` | Bind address. Network-reachable binds require GLADE_SERVER_PUBLIC=1. |
| `--ready-file <path>` | Write listener readiness details as JSON. |
| `--allow-public-demo` | Allow access to a network-exposed disposable demo without a capability or issued credential. |
| `--progress` | Show progress on stderr. |
| `--progress-json` | Print NDJSON progress events to stderr. |
| `--no-progress, --quiet` | Disable progress. |

**Preview feature**

Useful local Lightning-style preview routes. Not full hosted Lightning
Experience, permissions, full console API, full UI API, or exact hosted
base-component behavior.

**Preview routes**

```text
/lwc/preview/component/c/contextProbe
/lwc/preview/record/Account/<recordId>?page=Account_Record_Page
/lwc/preview/app/App_Page
/lwc/preview/home/Home_Page
/lwc/preview/tab/Lwc_Probe
/lwc/preview/utility/Support_Utility
/lwc/preview/flow/Membership_Flow
/lwc/preview/cmp/c/actionProbe?c__mode=demo
/lwc/preview/action/Account/<recordId>/Update_Status
/lwc/preview/action/global/Global_Status
/lwc/preview/community/Partner_Portal/Account
/lwc/preview/community/Partner_Portal/cmp/c/communityProbe
```

**Context flags**

```text
--context <name>
--context-file <path>
--db .glade/envs/lwc-preview.sqlite
--target component|record-page|app-page|home-page|tab|url-addressable|record-action|global-action|utility-bar|flow-screen|flow-action
--component c:contextProbe
--object Account
--record 001000000000001AAA
--page Account_Record_Page
--tab Lwc_Probe
--action Update_Status
--app Sales
--flow Membership_Flow
--flow-input name=value
--form-factor Large|Medium|Small
--state key=value
--open
```

Community routes open from named contexts in glade.lwc.json. Direct flags cover component, page, tab, action, utility, and Flow route shapes. Visualforce-backed tabs redirect to `/apex/<page>`, where `<apex:includeLightning/>` and Lightning Out render through the same local Lightning runtime.

See [LWC local shell](LWC_LOCAL_SHELL.md) for named contexts and route-specific values.

**Examples**

```text
glade dev lwc --project .
glade dev lwc --project . --context accountRecord --open
glade dev lwc --project . --target record-page --object Account --record 001000000000001AAA --page Account_Record_Page --open
glade dev lwc --port 8080
glade dev lwc --addr 127.0.0.1:0 --ready-file /tmp/glade-lwc-ready.json
```

## doctor

Print environment and project configuration status.

**Usage**

```text
glade doctor [--project <root>] [--json]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--project, -p <root>` | Project root. Defaults to current directory. |
| `--json, -j` | Write doctor status as JSON. |

**Notes**

Ready means Apex check and test prerequisites passed; Salesforce is not contacted.
A missing LWC toolchain is an advisory for Apex and blocks LWC compilation and Lightning runtime routes.

**Examples**

```text
glade doctor
glade doctor --project . --json
```

## editor

Install and check editor integrations.

**Usage**

```text
glade editor install vscode [--vsix <path>] [--editor <code|cursor|windsurf>] [--force]
glade editor doctor vscode [--editor <code|cursor|windsurf>] [--json]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--vsix <path>` | VS Code extension package. Defaults to bundled or source-checkout VSIX when available. |
| `--editor <name>` | Editor command: code, cursor, or windsurf. |
| `--force` | Force extension installation. |
| `--json` | Write editor doctor status as JSON. |

**Examples**

```text
glade editor doctor vscode
glade editor install vscode --force
```

## examples

List and inspect bundled playground examples.

**Usage**

```text
glade examples [--tag <tag>]
glade examples show <id>
glade examples run <id>
```

**Flags**

| Flag | Description |
| --- | --- |
| `--tag <tag>` | Filter examples by tag. |

**Notes**

Follow the [bundled project setup](#glade-cli-reference) to prepare Refinement Service.

**Examples**

```text
glade examples
glade examples show refinement-service
glade examples run refinement-service
```

## exec

Execute anonymous Apex.

**Usage**

```text
glade exec [--project <root>] [--db <path>] [--dry-run] [--json] [--trace <path>] [--debug-log <path>] [--limit-mode <mode>] '<anonymous apex>'
```

**Flags**

| Flag | Description |
| --- | --- |
| `--project, -p <root>` | SFDX project root used for metadata and local org shape. |
| `--db <path>` | SQLite local org path for DB-backed anonymous Apex execution. |
| `--dry-run` | Run against the selected local org and discard changes made by Apex. |
| `--json` | Write VM result and trace as JSON. |
| `--debug` | Serve one DAP snapshot for the run. |
| `--trace <path>` | Write trace JSON to a file. |
| `--trace-limit <events>` | Trace events the trace and debug log keep (default 10000). |
| `--debug-log <summary\|raw\|path>` | Select debug-log mode or write a Salesforce-style debug log. Use - for stdout. |
| `--log-out <path>` | Write the raw Salesforce-style debug log to a file. |
| `--limit-mode <mode>` | Governor limit mode: permissive or strict. |

Each asynchronous job and Finalizer gets a log of its own, in a file with
`.job-1`, `.job-2` and so on before the extension of the caller's log. On
stdout they follow the caller's log.

`--debug-log -` and `--debug-log raw` write the raw Apex log to stdout by
default, before the `--json` result. To keep stdout parseable as JSON, send the
log to a separate file with `--debug-log <path>` or `--log-out <path>`.

**Examples**

```text
glade exec "System.debug('hello');"
glade exec --debug-log raw --log-out reports/exec.log "System.debug('hello');"
glade exec --json --debug-log reports/exec.log "System.debug('hello');"
glade exec --project . --db .glade/envs/dev.sqlite "insert new Account(Name = 'Local');"
```

See [Governor limit options](#governor-limit-options) for profiles and cap overrides.

## explain

Explain Glade diagnostic codes.

**Usage**

```text
glade explain <error-code>
```

**Examples**

```text
glade explain GLADESEMA002
```

## help

Use `glade help` for a workflow overview, or `glade help <command>` for command help.

```text
glade help commands
glade help workflows
glade help exit-codes
```

## init

Create a glade.yml starter file.

**Usage**

```text
glade init [--project <root>] [--yes] [--force] [--namespace <name>] [--package-dir <path>] [--feature <name>]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--project, -p <root>` | Project root. Defaults to current directory. |
| `--yes, -y` | Accept inferred defaults. |
| `--force, -f` | Overwrite an existing glade.yml. |
| `--namespace, -n <name>` | Default package namespace. |
| `--package-dir <path>` | Package directory. Repeat for more than one. |
| `--feature <name>` | Org feature. Repeat for more than one. |

**Examples**

```text
glade init --project . --yes
glade init --namespace pkg --package-dir force-app
```

## inspect

Inspect indexed project symbols and code intelligence.

**Usage**

```text
glade inspect symbols [--project <root>] [--kind <kind>] [--full-paths] [--json]
glade inspect graph [--project <root>] [--json]
glade inspect definition [--project <root>] --symbol <name> [--json]
glade inspect definition [--project <root>] --file <path> --line <n> --column <n> [--json]
glade inspect references [--project <root>] --symbol <name> [--include-declaration] [--json]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--progress` | Show progress on stderr. |
| `--progress-json` | Print NDJSON progress events to stderr. |
| `--no-progress, --quiet` | Disable progress. |
| `--project <root>` | Project root. Defaults to current directory. |
| `--symbol <name>` | Symbol name, such as RefinementService, RefinementService.createFileRow, or Account.Name. |
| `--file <path>` | Project-relative source file for location lookup. |
| `--line <n>` | One-based source line for location lookup. |
| `--column <n>` | One-based source column for location lookup. |
| `--kind <kind>` | Filter the `inspect symbols` text table by class, interface, enum, trigger, object, or sobject. |
| `--full-paths` | Print absolute file paths in the `inspect symbols` text table. |
| `--include-declaration` | Include the declaration in references output. |
| `--json` | Write structured output. For `inspect symbols`, this includes the complete index. |

**Examples**

```text
glade inspect symbols --project .
glade inspect symbols --project . --kind class
glade inspect definition --project . --symbol RefinementService
glade inspect definition --project . --file force-app/main/default/classes/RefinementService.cls --line 2 --column 25
glade inspect references --project . --symbol RefinementService.createFileRow --json
glade inspect references --project . --symbol Account.Name --include-declaration
glade inspect graph --project . --json
```

## lsp

Run the Language Server Protocol server over stdio.

**Usage**

```text
glade lsp [--project <root>] [--diagnostics-once]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--project <root>` | Project root. Defaults to current directory. |
| `--diagnostics-once` | Write one diagnostics batch and exit. |

**Examples**

```text
glade lsp --project . --diagnostics-once
```

## org

Create, inspect, start, and authenticate local Glade org targets.

**Usage**

```text
glade org create <alias> [--project <root>] [--db <path>] [--addr <host:port>] [--json]
glade org list [--project <root>] [--json]
glade org suggest [--project <root>] [--json]
glade org status <alias> [--project <root>] [--json]
glade org start <alias> [--project <root>]
glade org auth <alias> [--project <root>] [--sf-config-dir <path>] [--print]
glade org token <alias> [--project <root>]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--project <root>` | Project root. Defaults to current directory. |
| `--db <path>` | Persistent local database path. Defaults to `.glade/orgs/<alias>.sqlite`. |
| `--addr <host:port>` | Local server address. Defaults to 127.0.0.1:17911 and scans upward. Network-reachable binds require GLADE_SERVER_PUBLIC=1. |
| `--sf-config-dir <path>` | Salesforce CLI config directory for org auth. |
| `--print` | Print the login command. When run, it checks that the instance URL still matches before contacting the listener or running `sf`. |
| `--json` | Write structured JSON output. |

**Examples**

```text
glade org create refinement-local
glade org create refinement-local --project /path/to/macrodata-apex
glade org create refinement-local --db .glade/orgs/refinement-local.sqlite --addr 127.0.0.1:17911
glade org start refinement-local --project .
glade org auth refinement-local --project .
```

## package

Build, inspect, validate, diff, and capture managed package artifacts.

**Usage**

```text
glade package build --project <root> --namespace <namespace> --output <artifact> [--version <version>] [--json] [--progress|--progress-json|--no-progress]
glade package info <artifact.json> [--json]
glade package validate <artifact.json> [--json]
glade package diff <from.json> <to.json> [--json]
glade package capture --target-org <alias> --namespace <namespace> --output <artifact> [--config-snippet]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--project <root>` | Project root. Defaults to current directory. |
| `--namespace <namespace>` | Managed package namespace. |
| `--output <artifact>` | Artifact JSON path. |
| `--version <version>` | Optional package version. |
| `--target-org <alias>` | Org alias passed to orgpackage capture. |
| `--config-snippet` | Ask orgpackage capture to print a glade.yml dependency snippet. |
| `--json` | Write structured JSON output. |
| `--progress` | Show progress on stderr; uses a progress bar on TTY and line output when redirected. |
| `--progress-json` | Print NDJSON progress events to stderr. |
| `--no-progress` | Disable progress. |

**Notes**

`glade package capture` requires the @glade/orgpackage plugin. Install it with `glade plugins install @glade/orgpackage` or link a local plugin executable.
Capture dispatches to `glade orgpackage capture`; base Glade keeps artifact loading, validation, diffing, and local runtime behavior.

**Examples**

```text
glade package build --project . --namespace pkg --output pkg.json --progress
glade package info pkg.json --json
glade package diff old.json new.json
glade plugins install @glade/orgpackage
glade package capture --target-org packaging --namespace pkg --output .glade/packages/pkg.glade-package.json --config-snippet
```

## parse

Parse Apex source files.

**Usage**

```text
glade parse <paths...> [--json] [--progress|--progress-json|--no-progress]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--json` | Write parsed files and diagnostics as JSON. |
| `--progress` | Show progress on stderr; uses a progress bar on TTY and line output when redirected. |
| `--progress-json` | Print NDJSON progress events to stderr. |
| `--no-progress` | Disable progress. |

**Examples**

```text
glade parse force-app/main/default/classes/RefinementService.cls
glade parse force-app --progress
glade parse force-app --json
```

## playground

Start the local Apex playground web UI.

**Usage**

```text
glade playground [--addr <host:port>] [--workspace <id>] [--data-root <path>] [--project <root>] [--db <path>] [--open|--no-open]
glade playground --example <id> [--once|--open]
glade playground --list-examples [--project-ref <name=path>]
glade playground --wizard [--project <root>] [--examples]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--trusted-proxy <ip>` | Trust this proxy IP for client addresses used in rate limiting. |
| `--progress` | Show progress on stderr. |
| `--progress-json` | Print NDJSON progress events to stderr. |
| `--no-progress, --quiet` | Disable progress. |
| `--addr <host:port>` | Bind address. Defaults to 127.0.0.1:1789. Network-reachable binds require GLADE_SERVER_PUBLIC=1. |
| `--db <path>` | Persistent local database. |
| `--no-db` | Use memory-only org state and do not write org.sqlite. |
| `--project <root>` | Attach a project to the workspace. |
| `--project-ref <name=path>` | Add a named project reference. |
| `--examples` | Show bundled examples. |
| `--list-examples` | Print example ids, names, file counts, and tags without serving. |
| `--example <id>` | Load a bundled example. Choose an unused `--workspace` name or a fresh `--data-root`. |
| `--reset-on-start` | Clear scratch workspace and org state before serving; refuses --project. |
| `--public` | Default to all interfaces on PORT (8080 when unset) unless --addr is explicit. Public serving requires GLADE_SERVER_PUBLIC=1. |
| `--run-timeout <dur>` | Anonymous Apex run timeout. |
| `--rate-per-minute <n>` | Request rate limit. |
| `--data-root <path>` | Playground data directory. |
| `--workspace <id>` | Workspace identifier. |
| `--limit-mode <mode>` | Default limit mode. |
| `--open` | Open the browser. |
| `--no-open` | Do not open the browser. |
| `--once` | Prepare and exit without serving. |
| `--wizard` | Print a ready playground command without serving. |

**Examples**

```text
glade playground --project . --open
glade playground --example deal-desk-discount-guard --workspace deal-desk-demo --once
glade playground --list-examples
glade playground --wizard --project . --examples
```

## plugins

Find, install, and manage Glade plugins.

**Usage**

```text
glade plugins list [--json]
glade plugins available [--progress|--progress-json|--no-progress]
glade plugins search [query] [--progress|--progress-json|--no-progress]
glade plugins info <name> [--progress|--progress-json|--no-progress]
glade plugins install <plugin-name-or-archive> [--registry <url>] [--sha256 <hash>] [--yes] [--progress|--progress-json|--no-progress]
glade plugins link --exec <plugin-executable>
glade plugins remove <plugin-name>
glade plugins which <command>
glade plugins doctor [--json] [--progress|--progress-json|--no-progress]
glade plugins lock [--include-linked]
glade plugins restore [--progress|--progress-json|--no-progress]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--json, -j` | Write JSON for list and doctor. |
| `--registry <url>` | Use a plugin registry URL for install. |
| `--sha256 <hash>` | Required for remote archive installs. |
| `--yes` | Accept community or unlisted plugin trust prompts in CI. |
| `--exec <plugin-executable>` | Link a local plugin executable. |
| `--include-linked` | Include locally linked plugins in the lock file. |
| `--progress` | Show progress on stderr; uses a progress bar on TTY and line output when redirected. |
| `--progress-json` | Print NDJSON progress events to stderr. |
| `--no-progress, --quiet` | Disable progress. |

**Examples**

```text
glade plugins available
glade plugins install @glade/compat
glade plugins install @glade/performance
glade plugins list --json
glade plugins link --exec ./glade-plugin-quality
glade plugins lock
glade plugins restore
```

## profile

Analyze Glade native trace output.

**Usage**

```text
glade profile analyze <trace.json> [--json] [--format text|markdown|pprof]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--json` | Write profile report as JSON. |
| `--format <mode>` | Profile output format: text, markdown, or pprof. |

**Examples**

```text
glade profile analyze trace.json
glade profile analyze trace.json --json
glade profile analyze trace.json --format markdown
```

## refactor

Plan and apply safe source refactors.

**Usage**

```text
glade refactor rename [--project <root>] --symbol <name> --to <name> [--dry-run|--write] [--json]
glade refactor rename [--project <root>] --file <path> --line <n> --column <n> --to <name> [--dry-run|--write] [--json]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--full` | Show all file edits in the text plan. |
| `--progress` | Show progress on stderr. |
| `--progress-json` | Print NDJSON progress events to stderr. |
| `--no-progress, --quiet` | Disable progress. |
| `--project <root>` | Project root. Defaults to current directory. |
| `--symbol <name>` | Symbol name or id, such as RefinementService, RefinementService.createFileRow, or Account.Name. |
| `--file <path>` | Project-relative source file for location lookup. |
| `--line <n>` | One-based source line for location lookup. |
| `--column <n>` | One-based source column for location lookup. |
| `--to <name>` | New Apex or schema identifier. |
| `--dry-run` | Plan edits without writing files. This is the default. |
| `--write` | Apply the planned edits after stale-file checks. |
| `--json` | Write structured output. |

**Examples**

```text
glade refactor rename --project . --symbol RefinementService --to FileRefinementService --dry-run --json
glade refactor rename --project . --file force-app/main/default/classes/RefinementService.cls --line 2 --column 25 --to createRefinedFileRow --dry-run
```

## report

List saved run reports and generate enterprise reports.

**Usage**

```text
glade report assess [--project <root>] [--format json|html|md] [--out <path>]
glade report cruft [--project <root>] [--format json|html|md] [--out <path>]
glade report refactor-proof [--project <root>] [--since <ref>] [--format json|html|md] [--out <path>]
glade report list [--runs-dir <path>]
glade report show latest [--runs-dir <path>] [--json]
glade report github latest [--runs-dir <path>]
glade report export latest --output <path> [--format zip|html] [--runs-dir <path>]
glade report clean [--runs-dir <path>] [--keep <n>]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--progress` | Show progress on stderr for enterprise reports. |
| `--progress-json` | Print NDJSON progress events to stderr for enterprise reports. |
| `--no-progress, --quiet` | Disable progress. |
| `--runs-dir <path>` | Run artifact directory. |
| `--project <root>` | Project root for enterprise reports. |
| `--output <path>` | Export output path. |
| `--out <path>` | Enterprise report output path. |
| `--format <mode>` | Report format. |
| `--since <ref>` | Git ref for refactor proof. |
| `--include-metadata` | Include metadata files in assessment scans. |
| `--include-tests` | Include test classes in assessment pattern scans. |
| `--strict` | Promote assessment diagnostics to failure findings. |
| `--trace <path>` | Trace JSON to summarize in refactor proof. |
| `--fail-on-api-break` | Fail when an existing public or global Apex surface is removed or changed. |
| `--json` | Write latest report metadata and results as JSON. |
| `--keep <n>` | Number of newest reports to keep. Defaults to 10. |

**Examples**

```text
glade report assess --project . --format html --out reports/glade-assessment.html
glade report cruft --project . --format json
glade report refactor-proof --project . --since origin/main --format json
glade report show latest --json
```

## schema

Load local Salesforce metadata schema.

**Usage**

```text
glade schema load [--project <root>] [--json] [--progress|--progress-json|--no-progress]
glade schema import describe --input <describe.json> [--output <schema.json>] [--project-cache <root>]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--project <root>` | Project root. Defaults to current directory. |
| `--json` | Write schema as JSON. |
| `--progress` | Show progress on stderr; uses a progress bar on TTY and line output when redirected. |
| `--progress-json` | Print NDJSON progress events to stderr. |
| `--no-progress` | Disable progress. |
| `--quiet` | Alias for --no-progress. |

**Examples**

```text
glade schema load --project .
glade schema load --project . --progress
glade schema import describe --input reports/org-describe.json --output local.schema.json --project-cache .
```

### schema import describe

Import captured Salesforce describe JSON into a local Glade schema.

**Usage**

```text
glade schema import describe --input <describe.json> [--output <schema.json>] [--project-cache <root>]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--input <describe.json>` | Captured org describe catalog JSON. |
| `--output <schema.json>` | Write schema JSON to a file. Defaults to stdout. |
| `--project-cache <root>` | Write schema symbols into the project codeintel cache. |

Live org capture belongs in a plugin.

This command imports an existing catalog. See [Storage schema](STORAGE_SCHEMA.md) for an import example.

## server

Start the local Salesforce-compatible API baseline.

**Usage**

```text
glade server [--addr <host:port>] [--project <root>] [--db <path>] [--limit-mode <mode>]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--allow-public-demo` | Allow access to a network-exposed disposable demo without a capability or issued credential. |
| `--progress` | Show progress on stderr. |
| `--progress-json` | Print NDJSON progress events to stderr. |
| `--no-progress, --quiet` | Disable progress. |
| `--addr <host:port>` | Bind address. Defaults to 127.0.0.1:8080. Network-reachable binds require GLADE_SERVER_PUBLIC=1. |
| `--db <path>` | Persistent local database. |
| `--project <root>` | Project root. Defaults to current directory. |
| `--limit-mode <mode>` | Governor limit mode: permissive or strict. |

**Examples**

```text
glade server --project .
glade server --db .glade/org.sqlite
```

See [Governor limit options](#governor-limit-options) for profiles and cap overrides.

## support

Print commands and artifacts useful for support reports.

**Usage**

```text
glade support
```

**Examples**

```text
glade support
```

## test

Run local Apex tests.

**Usage**

```text
glade test [--project <root>] [flags]
glade test changed [--project <root>] [--since <ref>] [--test-timeout <dur>] [--impact-json <path>|--daemon] [--json] [progress flags]
glade test failed [--project <root>] [flags]
glade test serve [--project <root>] [serve flags]
glade test daemon status|stop [--project <root>]
glade test clear-cache [--project <root>]
```

**Cache control**

```text
clear-cache removes the project-local startup and semantic caches.
```

**Common flags**

| Flag | Description |
| --- | --- |
| `--project <root>` | Project root. Defaults to current directory. |
| `--filter <pattern>` | Run matching test classes or methods. |
| `--class <name>` | Run one exact test class. |
| `--method <name>` | Run one exact test method. Requires --class. |
| `--class-file <path>` | Read exact test class names, one per line. |
| `--shard-count <n>` | Select one deterministic class shard. |
| `--shard-index <i>` | Shard index to run, starting at 0. |
| `--duration-history <path>` | Weight shard planning with prior class durations. |
| `--write-class-shards <dir>` | Write class shard files and exit. |
| `--connect` | Require a running test server (see serve). |
| `--no-serve` | Do not auto-connect to a running test server. |
| `--read-only` | Run one local test pass without project writes; incompatible with UI, wizard, debug, watch, daemon, connect, and shard generation. |
| `--no-cache` | Bypass startup and semantic caches for this run. |
| `--last-failed` | Rerun tests that failed in the last completed run. |
| `--ui` | Open the TUI on the test board. |
| `--wizard` | Print daily test loop command suggestions. |
| `--daemon` | Keep index warm in-process for --watch loops. |
| `--json` | Write JSON test results. |
| `--junit <path>` | Write JUnit XML results. |
| `--code-coverage` | Record Apex code coverage per test, class and trigger. |
| `--synchronous` | Report coverage as sf apex run test --synchronous does: every trigger is listed in the run and in each test's rows. It does not change how tests run. Needs --code-coverage. |
| `--coverage-gate <level>` | Apply the RunLocalTests or RunSpecifiedTests deployment coverage rule; implies --code-coverage. A failed gate fails the run. |
| `--cpu-profile <path>` | Profile the local command lifetime (including watch/daemon); finalized on exit. |
| `--mem-profile <path>` | Write a heap profile on local command exit (including watch/daemon). CPU/heap profiles are incompatible with explicit --connect. |
| `--perf-json <path>` | Write opt-in performance counters for this local one-shot run. |
| `--impact-json <path>` | Write per-test execution dependencies and shared inputs (local one-shot). |
| `--cpu-risk` | Print an advisory Salesforce CPU risk estimate to stderr (local one-shot). |
| `--cpu-risk-json <path>` | Write the advisory CPU risk report as JSON. |
| `--trace <path>` | Write a Chrome trace JSON document for this run. |
| `--trace-blockers` | Retain trace and profile for non-passing tests. |
| `--slow-test-ms <n>` | Retain trace and profile for tests meeting this duration in milliseconds (default 0, disabled). |
| `--services <path>` | Validate a services.yml virtualization config. |
| `--progress` | Show progress on stderr; uses a progress bar on TTY and line output when redirected. |
| `--progress-json` | Print NDJSON progress events to stderr. |
| `--no-progress, --quiet` | Disable progress. |
| `--debug` | Run one DAP snapshot session after tests. |
| `--watch` | Watch source files and emit NDJSON events for tools. To watch yourself, use glade dev watch. |
| `--watch-once` | Run one watch cycle and exit. |
| `--changed-since <ref>` | Select tests affected since a git ref. |
| `--since <ref>` | Git ref for glade test changed (default HEAD). |
| `--debounce <dur>` | Watch debounce interval (default 200ms). |
| `--watch-backend <mode>` | Watch backend: auto, native, or poll. |
| `--parallel-methods` | Run test methods in parallel (default). |
| `--no-parallel-methods` | Force serial method execution within a class. |
| `--parallelism <n>` | Local worker budget (default GOMAXPROCS, or 1 with --no-parallel-methods). |
| `--test-timeout <dur>` | Per-test wall-clock cap; overrides GLADE_TEST_TIMEOUT (default 10m; 0 disables). |
| `--runtime-rest-api-version <version>` | Test org REST context (default 68.0), independent of source API versions. |
| `--tooling-api-version <version>` | Tooling API request version for named Apex tests (50.0 through 68.0). |
| `--gc-aggressive` | Follow the soft memory limit instead of heap growth; unlimited memory falls back to GOGC=50 (default limit 4 GiB). |
| `--limit-mode <mode>` | Use strict or permissive governor limits (default strict). |

**Serve flags**

| Flag | Description |
| --- | --- |
| `--project <root>` | Project root. Defaults to current directory. |
| `--socket <path>` | Server socket (default .glade/test/serve.sock). |
| `--watch, --no-watch` | Enable or disable watching (default enabled). |
| `--warm, --no-warm` | Enable or disable startup warmup (default enabled). |

Clients discover only the standard project socket; --socket does not change client discovery.

**Examples**

```text
glade test --project . --class RefinementServiceTest
glade test --project . --class RefinementServiceTest --method createsAndLabelsFileRow
glade test --project . --class-file tests.txt
glade test --project . --shard-count 2 --shard-index 0
```

See [Governor limit options](#governor-limit-options) for profiles and cap overrides.

## toolchain

Install or inspect local runtime toolchains.

**Usage**

```text
glade toolchain install [--from <glade-checkout>]
glade toolchain status [--json]
glade toolchain install dataweave [--engine-from <executable-or-directory>] [--json]
glade toolchain status dataweave [--json]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--from <glade-checkout>` | Install from a Glade checkout. Defaults to an auto-discovered checkout. |
| `--engine-from <executable-or-directory>` | Install a trusted local DataWeave helper. |
| `--json, -j` | Write toolchain status or DataWeave installation result as JSON. |

**Notes**

The native DataWeave helper runs local Apex transformations after an explicit installation.
The toolchain installs to the Glade data directory, normally ~/.local/share/glade.
GLADE_HOME selects an active toolchain root; the shell installer also uses it as its destination.
Without --from, glade toolchain install searches the current directory and its ancestors for a checkout. Use `--from <glade-checkout>` to install from a checkout elsewhere.
XDG_DATA_HOME overrides the base directory for the global toolchain.

**Examples**

```text
glade toolchain status
glade toolchain install --from path/to/glade
```

## tui

Open the terminal UI for project, test, data, and plugin workflows.

**Usage**

```text
glade tui [--project <root>] [--env <name>|--db <path>] [--view <project|tests|data|plugins>] [--target-org <alias>] [--object <Object>]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--project <root>` | Project root. Defaults to current directory. |
| `--env <name>` | Project local data environment for the data board. Defaults to dev. |
| `--db <path>` | Explicit SQLite database path override for DB actions. |
| `--view <name>` | Initial board: project, tests, data, or plugins. |
| `--query <soql>` | Default SOQL for the data query action. |
| `--fixture <path>` | Default fixture path for the data seed action. |
| `--target-org <alias>` | Salesforce CLI target org for the data import action. |
| `--object <Object>` | Default object for the data import action. |
| `--no-ui` | Validate options and print the selected TUI target without launching. |

**Examples**

```text
glade tui --project .
glade tui --project . --view tests
glade tui --project . --view data
glade tui --project . --env qa --view data
glade tui --project . --view data --target-org devhub --object Account
```

## update

Update the Glade binary and bundled assets.

**Usage**

```text
glade update [--dry-run]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--dry-run` | Print the update command without running it. |

**Notes**

Running the update command requires GLADE_UPDATE_ALLOW_SHELL=1.

**Examples**

```text
glade update --dry-run
GLADE_UPDATE_ALLOW_SHELL=1 glade update
```

## version

Print the glade version.

**Usage**

```text
glade version [--json]
```

**Flags**

| Flag | Description |
| --- | --- |
| `--json, -j` | Write version, Go runtime, OS, and architecture as JSON. |

**Examples**

```text
glade version
glade version --json
```

## Governor limit options

Use these options with `glade exec`, `glade test`, and `glade server`.

| Flag | Description |
| --- | --- |
| `--limit-profile <name>` | Local caps profile: default, strict-sync, strict-async, or custom. |
| `--limit-queries <n>` | Override SOQL queries cap (sync base 100). |
| `--limit-query-rows <n>` | Override SOQL rows cap (sync base 50000). |
| `--limit-dml-statements <n>` | Override DML statements cap (sync base 150). |
| `--limit-dml-rows <n>` | Override DML rows cap (sync base 10000). |
| `--limit-heap-size <n>` | Override heap bytes cap (sync base 10000000). |
| `--limit-cpu-ms <n>` | Override estimated CPU milliseconds cap (sync base 10000). |
| `--limit-callouts <n>` | Override callouts cap (sync base 100). |
| `--limit-email-invocations <n>` | Override email invocations cap (sync base 10). |
| `--limit-async-jobs <n>` | Override async jobs cap (sync base 50). |
| `--limit-future-calls <n>` | Override future calls cap (sync base 50). |
| `--limit-queueable-jobs <n>` | Override queueable jobs cap (sync base 50). |
| `--limit-batch-jobs <n>` | Override batch jobs cap (sync base 5). |
| `--limit-scheduled-jobs <n>` | Override scheduled jobs cap (sync base 100). |
| `--limit-sosl-queries <n>` | Override SOSL queries cap (sync base 20). |
| `--limit-query-locator-rows <n>` | Override query-locator rows cap (sync base 10000). |
| `--limit-run-as <n>` | Override run-as counter cap (sync base 100). |
| `--limit-savepoints <n>` | Override savepoints cap (sync base 5). |
| `--limit-savepoint-rollbacks <n>` | Override savepoint rollbacks cap (sync base 100). |
| `--limit-publish-immediate-dml <n>` | Override publish-immediate DML cap (sync base 150). |

Profiles: default, strict-sync, custom (same sync base), or strict-async (200 queries, 25000000 heap bytes, 60000 CPU ms; other caps unchanged). Names are case-insensitive. With no profile or caps, retain native context-sensitive defaults. An explicit profile or any cap installs a complete local cap set; async entry preserves it and strict mode enforces its local heap cap. Choose the profile first; explicit cap flags override its values regardless of argument order. Caps are non-negative integers; zero is a zero cap, not unlimited. Mode is independent: profiles do not enable strict mode. CPU milliseconds are Glade's deterministic work estimate, not host elapsed time or native Salesforce CPU parity. The per-test wall-clock timeout is separate. These options apply to exec, test execution (including daemon/watch and test-server requests), and server execute-anonymous Apex; not test serve startup or ordinary REST data operations. Custom local caps do not establish Salesforce governor parity.
