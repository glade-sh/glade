---
description: Every glade command and flag, with examples.
pageType: reference
canonicalTask: /reference/cli
---

<script setup>
import { onMounted } from 'vue'
import { setupCommandFilter, setupCommandLookup } from '../../.vitepress/theme/commandSearch'
import releaseManifest from '../../release-manifest.json'

onMounted(setupCommandFilter)
onMounted(setupCommandLookup)
</script>

# Commands

<div class="docs-intro">
  <p class="docs-intro-eyebrow">Reference</p>
  <p>Find the command you need, then copy a real example. Most project commands accept <code>--project &lt;root&gt;</code> and default to the current directory when a project is discoverable.</p>
</div>

<div class="docs-command-lookup">
  <label for="cli-reference-search">Find a command or flag</label>
  <input id="cli-reference-search" data-command-lookup type="search" placeholder="Try glade test or --json" autocomplete="off" />
</div>

Supported source checks and local execution run on your machine. Installation, updates, toolchain downloads, plugin installs, and org-backed imports or captures can use the network. Plugins execute separately with your OS user permissions.

Human output is terminal text. Use `--json` for a single JSON document on
stdout, including on failure. Progress and human diagnostics go to stderr.
Result envelopes repeat the process status in `exitCode`. Commands with
established JSON formats keep their payloads. Text-only results appear under
`data.output` in a result envelope.

| Exit code | Meaning |
| ---: | --- |
| 0 | Success, including an empty test selection |
| 1 | Command failure, including compile diagnostics, operational or internal errors, and stopped test runs |
| 2 | Unknown command, invalid arguments or flags, or incompatible output modes |
| 3 | Missing Glade configuration reported by config commands |
| 100 | Completed Apex test run with a failed assertion or uncaught Apex exception |

Like Salesforce CLI, Glade uses `100` for completed Apex test failures and
`1` for anonymous Apex compile and execution errors. Compile-only failures and
unsupported local outcomes in `glade test` use `1`. [Salesforce Apex test reporter](https://github.com/salesforcecli/plugin-apex/blob/main/src/reporters/testReporter.ts) · [Salesforce anonymous Apex command](https://github.com/salesforcecli/plugin-apex/blob/main/src/commands/apex/run.ts)

Interactive and streaming modes such as watch, DAP, LSP, and live servers
reject `--json` with a JSON usage error. Use `--progress-json` for live
progress on stderr. For `check --json --output <path>` and JSON enterprise
reports with `--out <path>`, Glade writes the report to the file and to stdout.

See [Output and exit codes](/reference/output).

**Download release: {{ releaseManifest.version }}.** This reference describes the checked source. A release label is not a verification result; use `glade help <command>` for the installed binary.

Three searches work on this page. The box at the top searches this page's
command names, flags, and text and links to the matching section. The filter
below only narrows the command-group cards. The site search in the header
searches every page.

<div class="docs-command-filter">
  <label for="cli-command-filter">Filter command groups</label>
  <input id="cli-command-filter" data-command-filter=".docs-command-card" type="search" placeholder="Try check, test, report, plugin, playground" autocomplete="off" />
</div>

<div class="docs-command-grid" aria-label="Command groups">
  <a class="docs-command-card" href="#glade-config">
    <strong>Project setup</strong>
    <span><code>glade doctor</code>, <code>glade update</code>, <code>glade init</code>, <code>glade config</code>, and shell completion.</span>
  </a>
  <a class="docs-command-card" href="#glade-check">
    <strong>Check, inspect, and refactor</strong>
    <span><code>glade parse</code>, <code>glade inspect</code>, <code>glade schema</code>, <code>glade refactor</code>, and <code>glade check</code>.</span>
  </a>
  <a class="docs-command-card" href="#glade-test">
    <strong>Test</strong>
    <span>Run all tests, one class, one method, changed tests, daemon mode, and cache controls.</span>
  </a>
  <a class="docs-command-card" href="#glade-report-assess">
    <strong>Reports</strong>
    <span>Assessment, cruft, refactor-proof, saved run reports, and CI artifacts.</span>
  </a>
  <a class="docs-command-card" href="#glade-debug">
    <strong>Editor and debug</strong>
    <span>LSP, DAP, VS Code install, debug-log parsing, and profile analysis.</span>
  </a>
  <a class="docs-command-card" href="#glade-tui">
    <strong>Terminal UI</strong>
    <span>Open project, test, data, and plugin workflows in one terminal board.</span>
  </a>
  <a class="docs-command-card" href="#glade-plugins">
    <strong>Plugins</strong>
    <span>Install, link, inspect, lock, restore, and run first-party plugins.</span>
  </a>
  <a class="docs-command-card" href="#glade-playground">
    <strong>Server and playground</strong>
    <span>Start local Salesforce API routes and browser playground examples.</span>
  </a>
  <a class="docs-command-card" href="#glade-org">
    <strong>sf target</strong>
    <span>Create, start, and register a local Glade org target for supported <code>sf</code> commands.</span>
  </a>
  <a class="docs-command-card" href="#glade-db">
    <strong>Database</strong>
    <span>Seed, import, query, describe, inspect, reset, and export persistent local org state.</span>
  </a>
</div>

## Common flags

Run `glade --help` for global flags and `glade help <command>` for command-specific flags.

| Flag | Commands | Default | Effect |
| --- | --- | --- | --- |
| `--project <root>` | most project commands | current directory | Project root. |
| `--json` | `check`, `test`, `doctor` | off | Write the command’s JSON result to stdout. See [JSON envelope](/reference/output#envelope). |
| `--format <mode>` | `check` | text | `text`, `json`, `sarif`, or `github`. |
| `--output <path>` | `check` | stdout | Write the selected format to a file. |
| `--no-cache` | `check`, `test` | caches on | Bypass semantic and startup caches for one run. |
| `--no-progress`, `--quiet` | `check`, `test` | progress auto | Disable progress on stderr. |
| `--class <name>`, `--method <name>` | `test` | all tests | Run one class or method. `--method` requires `--class`. |

The git examples assume `origin/main` is your intended base ref and is available
locally. Substitute the correct existing ref for your repository before running
changed-test or refactor commands.

## `glade version`

Print build and version information.

```bash
glade version
```

## `glade update`

Update the Glade binary and bundled assets. The default dry run prints the
installer command without running it. A real update requires an explicit shell
opt-in.

```bash
glade update --dry-run
GLADE_UPDATE_ALLOW_SHELL=1 glade update
```

## `glade doctor`

Doctor JSON consumers should check `schemaVersion` before reading fields
such as `apexReady` and scoped recovery steps, which use schema `1.1`.

Check Apex readiness for one project. Doctor reports the resolved project root,
configuration, parser, project Apex API default, local-data state, runtime, and
the fact that Salesforce was not contacted. A missing LWC toolchain is an
advisory for Apex check/test and blocks LWC compilation and Lightning runtime
routes, including Visualforce Lightning Out; packaged releases are expected to
include it.

```bash
glade doctor --project .
glade doctor --project . --json
```

Failed rows are followed by project-scoped recovery commands. `Ready.` and JSON
`apexReady: true` mean the local Apex prerequisites passed. LWC-toolchain and
local-data issues remain named advisories for their own workflows. This does not
mean a test was selected or that Salesforce deployment, permissions, hosted
services, or parity were validated.

Doctor also suggests `glade.yml` entries for undeclared org features and project
permission-set assignments detected in source. JSON exposes this optional advice
as [`orgSetup`](/reference/output#doctor-json). Suggestions do not change
runtime setup or the command's exit code; review and apply them explicitly.
See [setup suggestions](/reference/config#setup-suggestions).

## `glade toolchain`

Install or inspect the global LWC toolchain used by local Lightning Out routes.
Release installs populate it for normal use; source checkouts can refresh it
from the current tree.

```bash
glade toolchain status
glade toolchain status --json
glade toolchain install --from path/to/glade
```

Install the optional native DataWeave helper to run project `.dwl` resources
from local Apex. Release builds verify the helper against a checksum embedded
in Glade. Set `GLADE_HOME` to use a separate toolchain root.

```bash
glade toolchain install dataweave --json
glade toolchain status dataweave --json
```

For an offline or source installation, explicitly select a helper you trust.

```bash
CGO_ENABLED=0 go build -o ./bin/glade-dataweave ./cmd/glade-dataweave
glade toolchain install dataweave --engine-from ./bin/glade-dataweave
```

The local compatibility tests cover JSON, CSV, XML, text, binary, and typed Apex
record transformations. Glade checks the installed helper before each script
execution. Projects with DataWeave resources receive a setup warning when the
helper is unavailable.

From a Glade source checkout, run the sample transform through the Apex test
runner after installing the toolchain:

```bash
glade test --project testdata/local-tests/dataweave-typed --class TypedCsvTransformTest --read-only
```

## `glade completion`

Generate shell completion scripts.

```bash
source <(glade completion bash)
glade completion zsh > ~/.zsh/completions/_glade
glade completion fish > ~/.config/fish/completions/glade.fish
```

## Discovery commands

Use these when you are not sure where to start:

```bash
glade help workflows
glade help commands
glade help exit-codes
glade examples
glade examples --tag limits
glade examples show refinement-service
glade explain GLADESEMA002
glade support
```

`glade` without arguments shows the short workflow doorway. `glade help commands` shows the full command inventory.

## `glade config`

Inspect, validate, and create `glade.yml`.

```bash
glade config show --project .
glade config show --project . --json
glade config validate --project .
glade config init --project . --yes --package-dir force-app
```

`glade init` is a top-level alias for `glade config init`.

## `glade parse`

Parse Apex files and report parser diagnostics.

```bash
glade parse force-app/main/default/classes/RefinementService.cls
glade parse force-app/main/default/classes --progress
glade parse force-app/main/default/classes --json
```

## `glade inspect symbols`

Build the project symbol index and print declarations, members, triggers, and schema objects.

```bash
glade inspect symbols --project .
glade inspect symbols --project . --kind class
glade inspect symbols --project . --full-paths
glade inspect symbols --project . --json
```

## `glade inspect graph`

Build the enterprise graph for Apex, triggers, metadata references, SObjects,
and code-intelligence references with conservative fallbacks.

```bash
glade inspect graph --project . --json
```

## `glade inspect definition`

Resolve a symbol or source location to its definition.

```bash
glade inspect definition --project . --symbol RefinementService
glade inspect definition --project . --file force-app/main/default/classes/RefinementService.cls --line 6 --column 13
```

Use `--json` when an editor task or script needs the structured result.

## `glade inspect references`

Print references for an Apex type, member, SObject, or schema field.

```bash
glade inspect references --project . --symbol FileRow.label --json
glade inspect references --project . --symbol Account.Name --include-declaration
```

## `glade refactor rename`

Plan or apply a safe rename from the same code-intelligence graph. Dry run is
the default. Use `--write` only after reviewing the planned edits.

```bash
glade refactor rename --project . --symbol RefinementService --to FileRefinementService --dry-run --json
glade refactor rename --project . --file force-app/main/default/classes/RefinementService.cls --line 2 --column 25 --to createRow --write
```

## `glade schema load`

Load supported Salesforce metadata from a Salesforce DX project.

```bash
glade schema load --project .
glade schema load --project . --json
```

## `glade schema import describe`

Convert captured Salesforce describe JSON into a local Glade schema file.
Live org capture belongs in a plugin. The base command only imports a captured
catalog.

```bash
glade schema import describe --input reports/org-describe.json
glade schema import describe --input reports/org-describe.json --output schema/local.schema.json
glade schema import describe --input reports/org-describe.json --output schema/local.schema.json --project-cache .
```

`--project-cache PROJECT_ROOT` writes schema symbols under `.glade/symbols` for
offline definition, reference, and rename queries. That cache is advisory and
does not feed local Apex execution. To use imported describe data in `check` and
`test`, configure the output file and its exact SHA-256 as
`project.schemaSnapshot` and `project.schemaSnapshotSHA256` in `glade.yml`.

## `glade check`

Parse and type-check supported Apex and metadata semantics.

```bash
glade check --project .
glade check --project . --json
glade check --project . --format sarif --output glade-check.sarif
glade check --project . --format github
glade check --project . --no-cache
```

For local profiling, `--cpu-profile <path>` writes a CPU profile,
`--mem-profile <path>` writes a heap profile, and `--perf-json <path>` writes
opt-in check performance counters:

```bash
mkdir -p reports
glade check --project . --cpu-profile reports/check.cpu.pprof --mem-profile reports/check.mem.pprof --perf-json reports/check.perf.json
```

These artifacts describe local work and do not replace Salesforce validation.
Exact results can be reused under `.glade/semantic/` from memory, disk, or
build. `--no-cache` bypasses semantic disk and memory reuse. Cache identity
covers immutable project source and companion metadata, schema, dependencies,
analyzer and platform ABIs, and analysis options; invalid or corrupt entries
fail closed.

## `glade report assess`

Generate an enterprise assessment report.

```bash
glade report assess --project . --format json
mkdir -p reports
glade report assess --project . --format html --out reports/glade-assessment.html --include-metadata --include-tests
```

## `glade report cruft`

Classify conservative delete, deprecate, review, and do-not-delete candidates.

```bash
glade report cruft --project . --format json
mkdir -p reports
glade report cruft --project . --format html --out reports/glade-cruft.html
```

## `glade report refactor-proof`

Collect local evidence for changed Apex and metadata.

```bash
glade report refactor-proof --project . --since origin/main --format json
mkdir -p reports
glade report refactor-proof --project . --since origin/main --format html --out reports/glade-refactor-proof.html
```

## Governor options

`glade exec`, `glade test`, and `glade server` accept `--limit-profile <name>`
and the cap flags below. With `server`, these settings configure
execute-anonymous Apex, not ordinary REST data operations. Test execution
carries the cap set into local, watch/daemon, and test-server requests;
`glade test serve` startup does not accept these flags.

Profiles are case-insensitive: `default`, `strict-sync`, and `custom`
start from the synchronous base below. `strict-async` changes queries to
200, heap size to 25000000 bytes, and CPU to 60000 ms; all other caps remain
the same. `custom` does not require an override and is not an unlimited profile.

| Flag (each takes `<n>`) | Unit / counter | Synchronous base |
| --- | --- | ---: |
| `--limit-queries` | SOQL queries | 100 |
| `--limit-query-rows` | SOQL rows | 50000 |
| `--limit-dml-statements` | DML statements | 150 |
| `--limit-dml-rows` | DML rows | 10000 |
| `--limit-heap-size` | heap bytes | 10000000 |
| `--limit-cpu-ms` | estimated CPU milliseconds | 10000 |
| `--limit-callouts` | callouts | 100 |
| `--limit-email-invocations` | email invocations | 10 |
| `--limit-async-jobs` | async jobs | 50 |
| `--limit-future-calls` | future calls | 50 |
| `--limit-queueable-jobs` | queueable jobs | 50 |
| `--limit-batch-jobs` | batch jobs | 5 |
| `--limit-scheduled-jobs` | scheduled jobs | 100 |
| `--limit-sosl-queries` | SOSL queries | 20 |
| `--limit-query-locator-rows` | query-locator rows | 10000 |
| `--limit-run-as` | run-as counter | 100 |
| `--limit-savepoints` | savepoints | 5 |
| `--limit-savepoint-rollbacks` | savepoint rollbacks | 100 |
| `--limit-publish-immediate-dml` | publish-immediate DML | 150 |

The selected profile supplies the base; explicit cap flags override its fields
regardless of argument order. All cap values must be non-negative integers;
zero means a zero cap, not unlimited. Omitted profile/caps retain native
context-sensitive defaults. Any explicit profile (including `default`) or cap
installs a complete local cap set: async execution preserves those caps and
strict mode enforces the explicit local heap cap rather than the native-default
heap threshold. A single cap override uses the synchronous base for other caps.

`--limit-mode strict|permissive` is independent of profile selection: a name
starting with `strict-` does not turn on strict mode. Permissive mode records
violations; strict mode raises limit errors. CPU milliseconds use Glade's
deterministic work estimate, not host elapsed time or native Salesforce CPU.
The test wall-clock `--test-timeout` policy is separate. These are local cap
controls, not evidence of Salesforce governor parity.

## `glade exec`

Run execute-anonymous Apex against local source and storage.
Default output summarizes debug lines and limit counters, then writes the raw log under `.glade/logs`.
The default local running user uses `America/Los_Angeles`; local Datetime
construction and formatting follow that user, while GMT methods retain GMT
semantics. Use explicit `TimeZoneSidKey` values for `System.runAs` users.
`URL.getOrgDomainUrl()` uses the configured canonical org origin from
`org.domainUrl`, defaulting to `https://local.glade.example`.

```bash
glade exec --project . "System.debug('hello from glade');"
mkdir -p reports
glade exec --project . --trace reports/trace.json "System.debug(1);"
glade exec --project . --debug-log raw "System.debug('hello from glade');"
glade exec --project . --log-out reports/exec.log "System.debug('hello from glade');"
glade exec --project . --limit-mode strict "System.debug(Limits.getDmlStatements());"
```

A run keeps 10,000 trace events. A debug log that lacks SOQL, DML, trigger or
callout lines past that says so; `--trace-limit <events>` raises the limit.
Each asynchronous job gets a log of its own beside the caller's (`.job-1`,
`.job-2`).

## `glade test`

`glade test serve` accepts `--project`, `--socket`, `--watch`, `--no-watch`,
`--warm`, and `--no-warm`. Watching and warming default to on. The default
socket is `.glade/test/serve.sock` under the project root; clients discover
only this standard socket, even when the server uses a custom socket.


Discover and run local Apex tests. The
`RefinementServiceTest.createsAndLabelsFileRow` examples match the bundled
[Refinement Service example](/guide/playground#refinement-service); substitute a class and
method that exist in your project. Read
JSON counts: an empty selection can exit `0`, and an unsupported test outcome
exits `1` as a test error.

Useful flags include `changed --since <ref>`,
`--watch`, `--watch-once`, `--last-failed`, `--wizard`, `--daemon`,
`--connect`, `--no-serve`, `--class`, `--method`, `--class-file`,
`--shard-count`, `--shard-index`, `--duration-history`,
`--write-class-shards`, `--test-timeout`, `--gc-aggressive`, `--json`,
`--junit`, `--code-coverage`, `--coverage-gate`, and `--limit-mode`.

`--code-coverage` records Apex code coverage per test, class and trigger, as
`sf apex run test --code-coverage` reports it. `--coverage-gate RunLocalTests`
or `--coverage-gate RunSpecifiedTests` also applies that deployment coverage
rule and fails the run when it is not met. See
[Code coverage](https://github.com/glade-sh/glade/blob/main/docs/CODE_COVERAGE.md).

The per-test wall-clock cap defaults to **10 minutes** and also applies to
`@TestSetup`. Choose a Go duration such as `90s` or `15m` with
`GLADE_TEST_TIMEOUT`; `--test-timeout` takes precedence over the environment,
then the default. Invalid or negative settings are errors. `0` disables the
per-test cap. This policy also applies to daemon, watch, and `glade dev`
test/watch runs. CPU and governor limits are independent and unchanged.
Timeout failures name the applied setting and explain how to raise or disable it.
The VM checks cancellation every 64 Apex statements. A long native operation
(such as a SOQL/DML scan, JSON conversion, regex or sort) can run beyond the
cap before reaching the next cancellation check.
Caller deadlines and the connected daemon's one-hour request timeout remain
separate; `--test-timeout 0` disables the per-test cap only.

Keep an explicit cap in CI:

```bash
glade test --test-timeout 2m
```

For a longer local run or to disable the cap:

```bash
GLADE_TEST_TIMEOUT=15m glade test
GLADE_TEST_TIMEOUT=0 glade test
```

`--cpu-profile <path>` writes a CPU profile, `--mem-profile <path>` writes a
heap profile, and `--perf-json <path>` writes opt-in performance counters. CPU
and heap profiles capture the lifetime of the local command, including daemon
or watch mode, and are written when it exits; they cannot be combined with
`--connect`. `--perf-json` is for a local one-shot run and cannot be combined
with daemon, watch, watch-once, connect, wizard, last-failed, or
shard-plan-only modes:

```bash
mkdir -p reports
glade test --project . --no-serve --no-cache --cpu-profile reports/test.cpu.pprof --mem-profile reports/test.mem.pprof --perf-json reports/test.perf.json
```

They are local profiling artifacts and do not replace Salesforce validation.
The versioned JSON records effective execution and cache policy.
`semanticCache.source` identifies memory, disk, or build provenance, alongside
safe-miss reasons, waits, retained bytes, and evictions.

`glade test serve` keeps the runtime warm across CLI invocations. Later runs
auto-connect through `.glade/test/serve.sock` unless `--no-serve` is set.

Eligible modes cache warmed harness state on disk at
`.glade/test/startup.meta.json` plus a hashed payload after a cold build.
One-shot parallel-method runs with more than one effective worker bypass this
restored-runtime payload. Semantic results are independent and live under
`.glade/semantic/`. See
[Test startup cache](/guide/modules#test-startup-cache) for freshness rules.

```bash
glade test serve --project .
glade test daemon status --project .
glade test --project .
glade test --project . --class RefinementServiceTest --json
mkdir -p reports
glade test --project . --class RefinementServiceTest --method createsAndLabelsFileRow --junit reports/glade-junit.xml
glade test --project . --connect --class RefinementServiceTest
glade test changed --project . --since origin/main --json --no-progress
glade test --project . --changed-since origin/main --junit reports/glade-junit.xml
glade test failed --project .
glade test --project . --wizard
glade test --project . --watch
glade test --project . --daemon --watch
glade test --project . --limit-mode permissive --json
glade test daemon stop --project .
```

Use `--changed-since <ref>` with `glade test` to generate JUnit for the
tests selected by a Git diff. The `glade test changed` shorthand accepts
`--since` but does not accept `--junit`. See [the CI commands](/guide/workflows/ci).

The persistent test server requires daemon protocol **5**. Stop a server started by
an older binary before upgrading, then restart it with the new binary:

```bash
glade test daemon stop --project .
glade test serve --project .
```

If the new client reports a protocol mismatch, stop the old foreground server
with Ctrl-C (or use its original binary's stop command), then start the new
server. A newer client's stop command may only remove stale socket/PID files
when it cannot speak the old protocol; that does not prove the old process exited.

For daemon-backed watch loops, eligible Apex-only edits update incrementally.
Metadata, configuration, project-topology, uncertain, and recovery changes
fall back to an authoritative rebuild; selection remains conservative.

Clear the project-local startup and semantic caches, or bypass both for one
run:

```bash
glade test clear-cache --project .
glade test --project . --no-cache --class RefinementServiceTest
```

Use exact class files, deterministic shards, saved duration history, and
per-test timeouts for larger suites:

```bash
glade test --project . --class-file test-classes.txt
glade test --project . --shard-count 4 --shard-index 0
glade test --project . --shard-count 4 --duration-history .glade/test-durations.json --write-class-shards reports/test-shards
glade test --project . --test-timeout 2m
```

`--write-class-shards` writes balanced `shard-NNN.txt` class lists and exits.
An empty generated shard contains `# glade-empty-class-shard-v1` and safely
returns `status=empty` without selecting the full suite. A hand-written empty or
comment-only `--class-file` is a `Selector` failure (JSON: `status=failed`, exit
code `1`). Both outcomes write requested `--junit` and `--trace` artifacts;
`--perf-json`, `--cpu-profile`, and `--mem-profile` are rejected for empty class
files. JSON `status=partial` identifies a run with skipped selected tests and
no failures.
Unfiltered, unsharded runs maintain the default duration history. Test
`--no-cache` bypasses startup and semantic cache disk operations plus semantic
memory reuse. With a finite memory limit, `--gc-aggressive` sets `GOGC=off`
so Go's soft memory limit drives collection instead of a heap-growth percentage.
Without that flag, the default soft limit for `glade test` is half the memory of
the machine or container, at least 4 GiB and at most 16 GiB. With the flag it is
4 GiB. An explicit `GOMEMLIMIT` always wins.
If the effective limit is unlimited (`GOMEMLIMIT=off` or Go's maximum `int64`
limit), the flag falls back to `GOGC=50`. This soft limit is not a hard process
RSS cap. Use `--no-serve` to apply the settings to the process executing the
tests; an existing test server retains its own startup GC settings.

Run `glade help test` for the full flag list.

## `glade tui`

Open the terminal UI for project, test, data, and plugin workflows.

```bash
glade tui --project .
glade tui --project . --view tests
glade tui --project . --db .glade/refinement-local.sqlite --view data
glade tui --project . --db .glade/refinement-local.sqlite --view data --target-org devhub --object Account
glade tui --project . --no-ui
```

## `glade dev` and `glade report`

Run the human-focused test loop and save artifacts under `.glade/runs`.

```bash
glade dev --project .
glade dev test --project . --out .glade/runs
glade dev test --project . --failed --out .glade/runs
glade report list --runs-dir .glade/runs
glade report show latest --runs-dir .glade/runs --json
glade report github latest --runs-dir .glade/runs
glade report export latest --runs-dir .glade/runs --format html --output glade-report.html
```

Serve local Visualforce pages with hot reload. This is a preview feature for
useful local `/apex` rendering, not exact hosted Visualforce behavior:

```bash
glade dev vf --project . --port 8080
glade dev vf --project . --addr 127.0.0.1:0 --ready-file /tmp/glade-vf-ready.json
```

The Visualforce server prints `/apex/<PageName>` routes and watches `.page`,
`.component`, `.cls`, Aura, LWC, and static resource changes.

Serve local LWCs in a Lightning-style shell. This is a preview feature for
local routes, not exact hosted Lightning Experience behavior:

```bash
glade toolchain install
glade dev lwc --project . --open
glade dev lwc --project . --context accountRecord --open
glade dev lwc --project . --addr 127.0.0.1:0 --ready-file /tmp/glade-lwc-ready.json
```

The printed base URL opens the Workbench Console, with `/lwc` available as a
stable link. Component Lab filters exposed LWCs and edits their preview
properties and context. Page Workbench groups discovered routes, and
`/lwc/builder` opens the draft page composer. The shell also provides
`/lwc/preview/component/<namespace>/<component>`,
`/lwc/preview/cmp/<namespace>/<component>?c__name=value`,
`/lwc/preview/record/<Object>/<recordId>?page=<FlexiPage>`,
`/lwc/preview/app/<Page>`, `/lwc/preview/home/<Page>`,
`/lwc/preview/tab/<Tab>`, `/lwc/preview/utility/<UtilityBar>`,
`/lwc/preview/flow/<FlowApiName>`,
`/lwc/preview/action/<Object>/<recordId>/<Action>`,
`/lwc/preview/action/global/<Action>`,
`/lwc/preview/community/<site>/<page>`, and
`/lwc/preview/community/<site>/cmp/<namespace>/<component>` routes. Community
routes come from named contexts such as `communityAccount`; named contexts such
as `baseComponents` can also open fixture-specific service probes.
Visualforce-backed tabs redirect to `/apex/<Page>` and share the same Lightning
Out runtime.

## `glade lsp`

Run the Language Server Protocol server over stdio, or emit one diagnostics pass.

```bash
glade lsp --project .
glade lsp --project . --diagnostics-once
```

## `glade profile analyze`

Read a Glade native trace and emit terminal, JSON, Markdown, or pprof-compatible profile output.

```bash
mkdir -p reports
glade exec --project . --trace reports/trace.json "System.debug(1);"
glade profile analyze reports/trace.json
glade profile analyze reports/trace.json --json
glade profile analyze reports/trace.json --format markdown
glade profile analyze reports/trace.json --format pprof > reports/trace.pb.gz
```

## `glade plugins`

Install, link, list, inspect, lock, and restore executable plugins. First-party
plugins provide advisory scanners and org package capture without putting that
work in the base runtime.

```bash
# Uses the default public registry; custom registries, archives, and links are also supported.
glade plugins available
glade plugins install @glade/performance
glade plugins install @glade/orgpackage
glade plugins list
glade plugins search quality
glade plugins info @glade/performance
glade plugins doctor
glade plugins which performance
glade plugins lock
glade plugins restore
```

The short aliases `performance` and `orgpackage` resolve to `@glade/performance`
and `@glade/orgpackage`. `available` lists configured registry plugins that can
be installed.

Once installed, plugin command roots behave like Glade commands:

```bash
glade performance scan --project . --json
glade package capture --target-org packaging --namespace pkg --output .glade/packages/pkg.glade-package.json --config-snippet
```

See [Plugins](/guide/plugins) for first-party install and lock-file docs.

## `glade debug`

Parse, profile, explain, analyze for editors, and synthesize from Salesforce
debug logs.

```bash
glade debug parse --log apex.log --json
glade debug profile --log apex.log
glade debug profile --log apex.log --format markdown
glade debug explain --log apex.log --project . --json
glade debug editor --log apex.log --project . --json
glade debug repro --log apex.log --project . > ReproTest.cls
glade debug replay --log apex.log --project . --json
```

`glade debug profile --log apex.log` profiles a Salesforce debug log. `glade profile analyze reports/trace.json` profiles a Glade native trace.

## `glade editor` and `glade dap`

Install and check editor integrations, or run the Debug Adapter Protocol server.

```bash
glade editor doctor vscode
glade editor install vscode --force
glade dap --project .
```

## `glade package`

Build, inspect, validate, diff, and capture managed package artifacts.

```bash
glade package build --project . --namespace pkg --output pkg.json --progress
glade package info pkg.json --json
glade package validate pkg.json
glade package diff old.json pkg.json --json
glade plugins install @glade/orgpackage
glade package capture --target-org packaging --namespace pkg --output .glade/packages/pkg.glade-package.json --config-snippet
```

`glade package capture` is a bridge to the `orgpackage` plugin. Base Glade keeps
artifact loading, type checking, and local runtime behavior; the plugin owns
live Salesforce org capture.

## `glade server`

Start the local Salesforce API baseline. Use `--db` for persistence and `--limit-mode` for execute-anonymous limit behavior.

```bash
glade server --addr 127.0.0.1:8080
glade server --project . --db .glade/refinement-local.sqlite --addr 127.0.0.1:8080
glade server --project . --limit-mode strict
```

## `glade org`

Create, start, and register a local Glade org target for supported `sf`
commands. This is a Glade-backed local API target, not a Salesforce scratch org.

```bash
glade org suggest --project .
glade org create refinement-local
glade org start refinement-local --project .
glade org auth refinement-local --project .
sf data create record -o refinement-local -s FileRow__c -v "Name='Refine 01'"
sf apex run -o refinement-local -f scripts/refinement.apex
```

`glade org suggest` reports source-backed setup advice without changing the project. Add `--json` for structured output.

See [Use Glade as an sf target](/guide/glade-orgs) for the data import path and
support boundary.

## `glade db`

Seed, import, query, describe, inspect, reset, and export local org storage fixtures.

```bash
glade db reset --db .glade/refinement-local.sqlite --json
glade db seed --wizard --db .glade/refinement-local.sqlite --project . data/file-rows.json
glade db seed --db .glade/refinement-local.sqlite --project . --progress data/file-rows.json
glade db import sf --target-org devhub --db .glade/refinement-local.sqlite --project . --object Account --fields Id,Name --limit 25 --json
glade db import sf --target-org devhub --list-objects --category custom --json
glade db ui --db .glade/refinement-local.sqlite --project .
glade db --ui --db .glade/refinement-local.sqlite --project .
glade db inspect --db .glade/refinement-local.sqlite --json
glade db query --db .glade/refinement-local.sqlite --project . --json "SELECT Id, Name FROM FileRow__c"
glade db describe --db .glade/refinement-local.sqlite --project . --json FileRow__c
glade db export --db .glade/refinement-local.sqlite > refinement-export.json
```

## `glade playground`

Start the local browser playground for editing classes, running anonymous Apex, and inspecting logs, limits, traces, and org diffs.

Use `--once` to write a managed example project without starting a server. Use `--open` to start
the browser workbench.

```bash
glade playground --db .glade/playground/org.sqlite --addr 127.0.0.1:1789 --open
glade playground --examples --db .glade/playground/org.sqlite
glade playground --example refinement-service --once --data-root glade-sample
glade playground --list-examples
glade playground --no-db --addr 127.0.0.1:1789 --open
glade playground --examples --reset-on-start
glade playground --project . --db .glade/playground/org.sqlite
glade playground --wizard --project . --examples
```

Useful flags:

- `--list-examples` prints built-in example ids, names, file counts, and tags. Add `--project-ref name=path` to include a local project reference.
- `--example <id>` enables built-in examples and starts at `/playground/?example=<id>`. It uses the managed scratch workspace and cannot be combined with `--project` or `--project-ref`.
- `--no-db` keeps org state in memory and writes no `.glade/playground/org.sqlite`. Managed workspace files and the result cache are still written under the data root (`.glade/playground` by default; see `--data-root`).
- `--reset-on-start` clears the scratch workspace and local org state before serving. It refuses `--project <path>` so project source is not deleted.

Built-in examples:

| ID | Name | Command |
| --- | --- | --- |
| `contact-relationship-drill` | Account + Contact Query | `glade playground --example contact-relationship-drill` |
| `refinement-service` | Refinement Service | `glade playground --example refinement-service` |
| `trigger-contact-task` | Before Insert Trigger | `glade playground --example trigger-contact-task` |
| `bulk-trigger-rollup` | Bulk Trigger Rollup | `glade playground --example bulk-trigger-rollup` |
| `collection-selector` | Collection Selector | `glade playground --example collection-selector` |
| `deal-desk-discount-guard` | Deal Desk Discount Guard | `glade playground --example deal-desk-discount-guard` |
| `limit-counter-drill` | Governor Counter Drill | `glade playground --example limit-counter-drill` |
| `governor-limits-strict` | Governor Limits (strict) | `glade playground --example governor-limits-strict` |
| `map-selector-drill` | Map Selector Drill | `glade playground --example map-selector-drill` |
| `org-diff-review-loop` | Org Diff Review Loop | `glade playground --example org-diff-review-loop` |
| `org-diff-dml` | Org Diff after DML | `glade playground --example org-diff-dml` |
| `persist-mode-ledger` | Persist Mode Ledger | `glade playground --example persist-mode-ledger` |
| `renewal-health-scorecard` | Renewal Health Scorecard | `glade playground --example renewal-health-scorecard` |

::: tip Local workbench
Open the local playground with examples:

```bash
glade playground --examples --addr 127.0.0.1:1789 --open
```
:::
