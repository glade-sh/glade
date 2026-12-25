---
description: The parts of Glade, how a test run works, its limits and running user, and the startup cache.
pageType: reference
canonicalTask: /guide/modules
---

# How Glade works

Glade reads source and metadata from disk, checks it, and runs supported behavior in its own local runtime. The command line, editor and browser tools are different ways into that runtime. It is more than a static analyzer. It is not a hidden Salesforce org, and not a full emulator of the platform.

| Part | What it does | Start with |
| --- | --- | --- |
| [Apex runtime](#apex-runtime) | Parser, checks, virtual machine, SOQL, DML, triggers, SObjects and schema | `glade check` |
| [Test runner](#test-runner) | Finds, runs and isolates tests; affected-test loops and warm servers | `glade test` |
| [Local org and data](#local-org-and-data) | SQLite databases, local orgs, Salesforce-style REST routes | `glade org create refinement-local` |
| [LWC preview](#lwc-preview) | Component and page preview routes | `glade dev lwc --open` |
| [Visualforce preview](#visualforce-preview) | Local pages and controller flows | `glade dev vf --open` |
| [Debug and profile](#debug-and-profile) | Debug adapter and log analysis | `glade dap` |
| [Editor and workbench](#editor-and-workbench) | VS Code extension and language server | `glade editor doctor vscode` |
| [Plugins](#plugins) | Separate extension programs | `glade plugins list` |

## Apex runtime

It checks Apex, inspects symbols (`glade inspect symbols`) and runs anonymous Apex. Details: [Apex support](/reference/apex-support) and its [language rules](/reference/apex-support#language).

## Test runner

It discovers, runs and isolates tests and writes the results. Details: [Run tests](/guide/workflows/apex-tests), [how tests run](#how-tests-run) and [the startup cache](#test-startup-cache).

## How tests run {#how-tests-run}

The commands are in [Run tests](/guide/workflows/apex-tests).

### Large suites {#large-suites}

- A class file lists one exact class per line. Blank and `#` lines are ignored. A file with no classes is an error, never the whole suite (in JSON: `status` `failed`, `problem.type` `Selector`).
- A generated shard with nothing in it starts with `# glade-empty-class-shard-v1`. Running it reports `empty` and exits `0`.
- Both of those still write `--junit` and `--trace` files, and both reject `--perf-json`, `--cpu-profile` and `--mem-profile`.
- Full runs record durations in `.glade/test-durations.json`, which balances later shards. `--write-class-shards` writes `shard-NNN.txt` files and exits.
- `--parallelism` sets the total worker count. Methods also run in parallel. Use `--no-parallel-methods` for tests that share local state.

### Time limit per test {#timeouts}

Each test, and each `@TestSetup`, may run for 10 minutes. Change it with `--test-timeout 2m` or `GLADE_TEST_TIMEOUT=15m`; the flag wins. `0` removes the cap, and a negative or invalid value is an error. It applies to daemon, watch and `glade dev` runs too, and is separate from governor limits.

Glade checks the clock every 64 Apex statements, so one long native operation, such as a large query, sort or regex, can overrun before it stops.

### Governor limits and memory {#limit-modes}

`--limit-mode strict` enforces the supported governor limits. `permissive` lets a run continue past them, which helps while you work through unsupported areas. Use `strict` for gates.

By default `glade test` sets a soft memory limit of half the memory of the machine or container, at least 4 GiB and at most 16 GiB. With `--gc-aggressive` it is 4 GiB. An explicit `GOMEMLIMIT` always wins. The limit is not a hard cap on process memory. `--gc-aggressive` makes garbage collection follow that limit instead of heap growth. Add `--no-serve` so these settings apply to the process that runs the tests, not to an already running test server.

### Running user {#running-user}

- Tests run as a local user in `America/Los_Angeles`. Set `TimeZoneSidKey` on users you insert for `System.runAs`.
- Without profile metadata, that user may read and write every custom object. Custom fields [need a grant](/guide/workflows/apex-tests#field-grants). Salesforce's Standard User may have no access at all. To test restricted access, use a restricted profile under `System.runAs`. `test.permissionSets: [Access_Set]` in `glade.yml` assigns permission sets to the running user.
- Three checked differences: the permissive default above; `Security.stripInaccessible(CREATABLE)` keeps `Name` where Salesforce removes it; and at API 67 a denied `COUNT()` raises `System.QueryException` here and `System.SecurityException` in Salesforce.
- `Limits.getLimitHeapSize()` returns 10,000,000 for synchronous Apex and 25,000,000 for Queueable, future and Batch Apex. Local heap use is an estimate.
- During `Test.stopTest()`, an Apex exception in a platform event subscriber does not fail the test, and its earlier writes stay.

### Speed and caches {#speed}

Glade caches the warmed project between runs, and `glade test serve` keeps it in memory. `glade check` and `glade test` also keep exact semantic results under `.glade/semantic/` and reuse them from memory, disk, or build. If a result looks stale, run once with `--no-cache`, which bypasses the startup and semantic caches; `glade test clear-cache` removes both. See [test startup cache](#test-startup-cache).

### Profile Glade itself {#capture-local-telemetry}

```bash
glade check --cpu-profile reports/check.cpu.pprof --mem-profile reports/check.mem.pprof --perf-json reports/check.perf.json
glade test --no-serve --no-cache --cpu-profile reports/test.cpu.pprof --mem-profile reports/test.mem.pprof --perf-json reports/test.perf.json
```

CPU and heap profiles cover the whole command, including daemon and watch mode, and cannot be used with `--connect`. `--perf-json` is for one-off local runs, not daemon, watch, `--watch-once`, `--connect`, `--wizard`, `--last-failed` or shard planning.

- Check performance JSON reports the project and semantic cache provenance: `semanticCache.source` says memory, disk, or build, with waits, safe-miss reasons, retained bytes and evictions, plus source reads, allocations and garbage collection.
- Test performance JSON adds an `execution` object with invocation arguments, requested and effective parallelism, method policy, `GOMAXPROCS`, cache policy and mode, and counters for cache phases and slow classes or methods.

These profiles do not replace Salesforce validation. They contain project paths and command arguments, so check them before you share them.

## Local org and data

Named local orgs, their SQLite databases, project auth to them, SObjects and REST routes. No live OAuth, org identity, deploy or retrieve, Streaming, Pub/Sub, GraphQL or hosted Tooling. Details: [local data](/guide/workflows/local-data), [local API server](/guide/local-api-server), [the `sf` CLI](/guide/glade-orgs).

## LWC preview

Component, record, app, tab, action, utility, Flow and community routes with bounded data and service shims, in the Workbench Console. Not hosted Lightning Experience, its GraphQL semantics or every base component. It needs the LWC toolchain (`glade toolchain status`). Details: [Preview LWC](/guide/workflows/lwc-preview), [options](/guide/lwc-local-shell), [support](/reference/lwc-support).

## Visualforce preview

Page routes, controllers, common components, remoting, uploads, view state and preview diagnostics. Not hosted chrome, exact lifecycle timing, `PageReference.getContent*` or byte-for-byte PDF output. Details: [Preview Visualforce](/guide/workflows/visualforce-preview), [support](/reference/visualforce-support).

## Debug and profile

Debug Adapter Protocol sessions and Apex log analysis, from local traces and saved logs. Replay debugging and hosted logs stay with Salesforce. Details: [Debug in VS Code](/guide/editor), [protocols](/reference/editor-protocols).

## Editor and workbench

The VS Code extension, language features, Test Explorer, CodeLens and debug wiring. Deploy, retrieve, org tests, SOQL Builder, replay debugging and the org language server stay with Salesforce's tools.

## Plugins

Installing, linking, locking and running separate executables, so extra workflows stay out of `glade`. Some may call Salesforce; review them. Details: [Plugins](/guide/plugins).

## Test startup cache {#test-startup-cache}

`glade test` can reuse warmed project state between runs. That saves time on large projects, but a stale cache can make tests pass or fail against the wrong local org or compiled helpers.

### In short

- Glade caches warmed project state at `.glade/test/startup.meta.json` plus a
  hashed payload.
- Check and test semantic results use a separate exact cache under
  `.glade/semantic/`.
- Clear it after branch switches, Glade upgrades, or confusing stale behavior.
- Use `--no-cache` once to confirm whether the cache is involved.
- Restart `glade test serve` if the warm server still has old state.

### Three kinds of state

| State | Who resets it | What you do |
| --- | --- | --- |
| Disk caches under `.glade/test/` and `.glade/semantic/` | Glade, on every run. A changed, added, deleted or renamed input, a Glade upgrade, or a corrupt file is a safe miss and a cold rebuild. | Nothing. |
| Memory of a running `glade test serve` | Nobody, until you restart it. `clear-cache` does not reach a separate server process. | `glade test daemon stop --project .`, then `glade test serve --project .`. |
| Manual clearing | You. It is a diagnostic step, not routine upkeep. | `--no-cache` for one run, then `glade test clear-cache --project .`. |

If a run gives a different result with `--no-cache`, the cache or a warm server
is involved. Say so in the report.

### What is cached

The disk cache stores harness work that happens **before** tests run:

- Local org state inferred from metadata and Apex references
- Compiled project helper methods, classes, and triggers

It does **not** store test results, per-test org clones, or git state.

### Where it lives

Under `.glade/test/` in the project root:

| File | Purpose |
| ---- | ------- |
| `startup.meta.json` | Opaque binary header with freshness manifest, checksum, and payload hash |
| `startup.payload.<sha256>.gob` | Gob-encoded org and compiled runtime payload |
| `serve.sock` | Unix socket when `glade test serve` is running |
| `serve.pid` | PID file for the test server |

The header keeps the historical `.json` suffix for path compatibility, but it
is a bounded, checksummed binary header. Treat it as a private implementation
artifact; do not parse or edit it.

Do not commit `.glade/`. `glade dap` uses a separate cache at
`.glade/dap/startup.json`.

The separate semantic result cache is used by `glade check` and the test
semantic gate. An exact result may come from memory, disk, or build. Exact
project source, companion metadata, schema, dependencies, analyzer and platform
ABIs, and analysis options must match. Mismatch, corruption, or an incomplete
source generation produces a safe miss or error.

### When it is created

`startup.meta.json` and `startup.payload.<sha256>.gob` are written after a
**cold harness build** completes: project load, org inference, helper
compilation, payload write, then an atomic header write. The first run on a
large project is slow; later runs can read the header first and load the payload
only when the manifest is fresh.

Creation is skipped when `--no-cache` is set or when a one-shot run uses
parallel methods with more than one effective worker. That parallel mode
deliberately bypasses restored-runtime disk caching to protect test isolation.
A run of one method or up to eight classes is the exception: from the third run
without a source change it starts from the compiled project of an earlier run.
Set `GLADE_TEST_RESTORED_RUNTIME=0` to turn that off.
`glade test --wizard` prints the effective policy.

### When it is reused

On each run whose effective policy allows restored-runtime disk reuse (unless
`--no-cache` or a running test server handles the request), Glade reads
`startup.meta.json` and checks **freshness**:

- Cache format version matches (currently **28**), along with manifest schema,
  platform ABI, and test-runtime ABI.
- Project root and the canonical project digest match. The digest covers API
  version, namespace and remaps, package directories, managed dependencies,
  artifacts, package shims, and effective org-shape features.
- Reloading the project produces the exact recorded input set. Additions,
  deletions, and renames are stale.
- Every tracked file matches its recorded size, modification time, and SHA-256
  content hash. Size and time are early rejection checks, not acceptance by
  themselves.

If anything fails, Glade cold-builds and writes a new cache. Malformed,
oversized, checksum-invalid, corrupt, or mismatched headers and payloads are
ignored. Payload writes are streamed, content-addressed, and activated
atomically. A headerless legacy `startup.gob` is ignored and rebuilt.

### Trust and recovery

Cache acceptance uses both the rebuilt input set and content hashes. New,
deleted, renamed, or changed tracked inputs produce a safe miss. Corrupt or
incompatible headers and payloads also produce a cold rebuild.

`glade test clear-cache` removes the project-local startup and semantic caches
and resets caches in the current CLI process. A separate `glade test serve`
process keeps its in-memory state after `clear-cache`; restart the server when
that warm process must reload. Glade upgrades that change the cache, runtime,
or platform ABI also produce a safe miss.

If tests act like an old project is still loaded, use `--no-cache` once, then
`glade test clear-cache`.

### Commands

```bash
glade test clear-cache --project .
glade test --project . --no-cache --class CaseServiceTest
glade test serve --project .
glade test daemon status --project .
glade test daemon stop --project .
glade test --project . --wizard
```

| Situation | Action |
| --------- | ------ |
| After `git pull` or branch switch | `clear-cache` |
| After upgrading Glade | `clear-cache` |
| Stale harness / missing new code | `--no-cache`, then `clear-cache` |
| `clear-cache` but serve still warm | `glade test daemon stop`, then start `glade test serve` again |

`--no-cache` bypasses startup and semantic caches, including semantic memory
reuse, and does not auto-connect to a test server.

When the project path is too long for a Unix socket, the server socket and PID
file live in a private directory under the OS cache directory instead.
`glade test daemon status --project .` prints the real `socket:` and `pid:`
lines.

### Report a suspected stale cache

Send these, so the report can be reproduced:

- `glade version`
- the exact `glade test` command
- whether `glade test serve` or `--daemon` was running (`glade test daemon status --project .`)
- what changed since the last good run: branch switch, pull, Glade upgrade, edited metadata
- whether `--no-cache` changes the result, and whether it still does after `glade test clear-cache`

A different result with `--no-cache` is a lead, not proof of a cache bug.

See the repository doc
[`docs/TEST_STARTUP_CACHE.md`](https://github.com/glade-sh/glade/blob/main/docs/TEST_STARTUP_CACHE.md) for the full manifest rules
and serve/watch behavior.

### Upgrading a test server {#upgrading-a-test-server}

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
