# Run Apex tests locally

This page is the repository companion to [Run Apex tests locally](https://glade.sh/guide/workflows/apex-tests) on the site.

Glade runs Apex tests from local Salesforce source without a Salesforce org.
There is no org login, scratch org, source push, or metadata deploy in the
normal loop. Glade reads the Salesforce DX project on disk, loads supported metadata, and
runs tests in the local VM.

## Offline operation

`glade init`, local Apex Metadata deployments through `glade exec --db`,
anonymous Apex, `glade test`, and the LSP use local project files and storage.
`glade server` accepts inbound requests on its loopback listener by default.
`glade test` can reuse a running local test daemon over a Unix socket.

Glade has no background update checks or outbound telemetry. Performance
reports write local files. To download an update, explicitly run
`GLADE_UPDATE_ALLOW_SHELL=1 glade update`. Remote plugin installs download
artifacts when requested. `glade org status`, `glade org token`, and
`glade org auth` contact the configured local org server.

On Linux, run the offline smoke test with Python 3 and a `strace` version that
supports `--kill-on-exit`. The harness blocks outbound socket calls from Glade
and its subprocesses and fails on any unexpected attempt, including a failed
call the command ignores. It checks persisted Apex Metadata through a separate
Apex invocation and a loopback REST query.

```bash
CGO_ENABLED=1 go build -o ./bin/glade ./cmd/glade
scripts/smoke-offline.py ./bin/glade
```

## Project setup

Start from a Salesforce-shaped project with `sfdx-project.json` at the root:

```text
salesforce-dx-project/
  sfdx-project.json
  force-app/main/default/classes/
  force-app/main/default/triggers/
  force-app/main/default/objects/
```

The bundled sample from the [Get started page](https://glade.sh/get-started#no-project-handy)
has this shape: run `glade playground --example refinement-service --once --data-root glade-sample`,
then `cd glade-sample/workspaces/default`. Run from the project root:

```bash
test -f glade.yml || glade init --project . --yes
glade doctor --project .
glade check --project .
glade test --project .
```

`glade check` parses and type-checks the project. Like `glade test`, it fails in
a folder with no project and no Apex. `glade test` discovers
`@IsTest` classes and runs them locally. Add `--json` for machine-readable
output and `--junit reports/glade-junit.xml` for CI reports. Create the
`reports/` directory first on a fresh runner. Add `--code-coverage` for Apex
code coverage, or `--coverage-gate RunLocalTests` to apply the 75% deployment
rule; see [CODE_COVERAGE.md](CODE_COVERAGE.md).

`glade doctor` must report `Ready.` for Apex check and test. If the parser is
unavailable, install a C compiler and rebuild or reinstall a parser-capable
release artifact. A missing LWC toolchain is reported as an advisory because it
does not block Apex check or test; packaged releases include it for LWC
compilation and Lightning runtime routes, including Visualforce Lightning Out.

Doctor reports the project Apex API default. Individual class metadata can set
a different effective source version. Doctor reports a checked source-version
window of 50.0 to 68.0. The Salesforce release inventory behind generated
support reports covers 62.0–68.0. Glade also
preserves older whole versions when loading a project. Use Salesforce to validate deployment, org
permissions, and hosted services.

## DataWeave scripts

Install the optional DataWeave toolchain if your local Apex executes project
`.dwl` scripts.

```bash
glade toolchain install dataweave
glade toolchain status dataweave
```

A release build downloads its verified native helper during that explicit
install. From a source checkout, build and install the component locally.

```bash
CGO_ENABLED=0 go build -o ./bin/glade-dataweave ./cmd/glade-dataweave
glade toolchain install dataweave --engine-from ./bin/glade-dataweave
```

Glade starts the helper when Apex executes a script. Ordinary checks, tests,
and Apex runs start without the helper.
When a project or a loaded source dependency contains DataWeave scripts,
`glade check` warns if the toolchain is unavailable and still reports the Apex
check result. A test or Apex invocation that executes a script reports the
toolchain issue at that point. Other tests in the same run can still execute.

## Permission-gated tests

When a project has no profile metadata, the default System Administrator has
CRUD access to ordinary custom objects. User-mode reads and writes of their
optional custom fields require a field grant. Salesforce's
Standard User can have no access to a new custom object. Native restricted-user
captures show false describe permissions, denied user-mode DML, and an API 67
plain-DML denial without grants; the captured API 62 plain insert succeeds.

Other captured differences include `Name` retained by local
`Security.stripInaccessible(CREATABLE)` and the API 67 plain `COUNT()` error
type (`System.QueryException` locally, `System.SecurityException` natively).
See [configuration](CONFIG.md#test-user-permissions) for assigning permission
sets and modeling a restricted user.

If project setup requires assigning a permission set before tests, include its
metadata and add its API name to `glade.yml`:

```yaml
test:
  permissionSets: [Synthetic_Access]
  permissionSetGroups: []
```

For example, a secret-storage service can require a custom permission before
returning a stored value, while an invocation service can use the same check
to enable a feature:

```apex
if (!FeatureManagement.checkPermission('Synthetic_View')) {
    throw new SecurityException('Synthetic view permission required');
}
```

`Synthetic_Access.permissionset-meta.xml` must grant `Synthetic_View`, and
`Synthetic_View.customPermission-meta.xml` must declare it. Assignment is ready
before class initialization and `@TestSetup`, with the same effective grants
in every isolated test. No per-test assignment boilerplate is needed.
`System.runAs(other)` still requires assignments for that other user.

Use `test.permissionSetGroups: [Synthetic_Group]` for a group whose
metadata lists the desired permission sets. See [configuration](CONFIG.md#test-user-permissions)
for metadata requirements and error behavior.

## Run LWCs locally

Release installs include the local LWC toolchain. Verify it first:

```bash
glade toolchain status
```

Source-checkout developers can install it with
`glade toolchain install --from path/to/glade`.

Start the LWC dev shell from a Salesforce-shaped project:

```bash
glade dev lwc --project . --open
```

The command opens the Workbench Console at the printed base URL; `/lwc` is the
stable link. Component Lab filters exposed LWCs and edits preview properties,
page context, and form factor. Page Workbench groups component, record, app,
home, tab, action, utility, Flow, and configured community routes discovered
from LWC bundle metadata, FlexiPages, custom tabs, quick actions, and context
presets. `/lwc/builder` remains the draft page composer.
Use a named context when a page needs record, app, tab, form-factor, or state
values:

```bash
glade dev lwc --project . --context accountRecord --open
```

Use direct flags for one route:

```bash
glade dev lwc --project . --target record-page --object Account --record 001000000000001AAA --page Account_Record_Page --open
```

Use `--target url-addressable`, `--target record-action`, `--target
global-action`, `--target utility-bar`, `--target flow-screen`, or
`--target flow-action` with the matching `--component`, `--action`, `--object`,
`--record`, `--page`, `--flow`, and `--flow-input` flags when you need those
shell contexts without a named preset. Community routes use named contexts in
`glade.lwc.json` so the site, base path, IDs, guest mode, and PageReference
travel together.

Put reusable contexts in `glade.lwc.json` at the project root, or pass an
explicit context file:

```bash
glade dev lwc --project . --context-file config/lwc-contexts.json --context accountRecord --open
```

Use `--port 8080` for the common localhost shortcut. Use `--addr` when scripts
need a full bind address. The selected context is written to the ready file as
`selectedContext` and `selectedUrl` when you use `--ready-file`.

The startup output lists routes for scripts and browser bookmarks. This
example selects `accountRecord` in the checkout's
`testdata/local-tests/lwc-shell` project. The watched path depends on where
you cloned the checkout.

```text
LWC dev shell: http://127.0.0.1:8080
Selected context accountRecord: http://127.0.0.1:8080/lwc/preview/record/Account/001000000000001AAA?app=Sales&formFactor=Large&page=Account_Record_Page&state.c__mode=demo
Routes: 18 available
  /lwc/preview/action/Account/<recordId>/Update_Status
  /lwc/preview/action/global/Global_Status
  /lwc/preview/app/Sales_Dashboard
  /lwc/preview/cmp/c/actionProbe?c__name=value
  /lwc/preview/community/Partner_Portal/Account
  /lwc/preview/component/c/actionProbe
  /lwc/preview/component/c/baseComponentHost
  /lwc/preview/component/c/communityProbe
  ... 10 routes omitted. Open /lwc for home or /lwc/builder for the page builder; use --ready-file or /lightning/local/context.json for the complete list.
Watching ... for lwc, flexipage, tab, Visualforce, Apex, and static resource changes.
```

Route shapes:

```text
/lwc
/lwc/preview/component/<namespace>/<component>
/lwc/preview/cmp/<namespace>/<component>?c__name=value
/lwc/preview/record/<Object>/<recordId>?page=<FlexiPage>
/lwc/preview/app/<Page>
/lwc/preview/home/<Page>
/lwc/preview/tab/<Tab>
/lwc/preview/utility/<UtilityBar>
/lwc/preview/flow/<FlowApiName>
/lwc/preview/action/<Object>/<recordId>/<ActionName>
/lwc/preview/action/global/<ActionName>
/lwc/preview/community/<site>/<page>
/lwc/preview/community/<site>/cmp/<namespace>/<component>
```

The LWC local shell is a preview feature. It gives a useful local Lightning
workbench and preview routes, not full hosted Lightning Experience parity.

Visualforce-backed tabs redirect to `/apex/<Page>`. That redirect and shared
Lightning Out runtime are the Visualforce boundary for this LWC loop.

The shell supports `CurrentPageReference`, basic `NavigationMixin` URL and
navigation behavior for local targets, Apex wire and imperative controller
imports, `getRecord`, `getRecords`, local DML-backed create/update/delete
record helpers, `getRecordCreateDefaults`, record-input helper functions,
`lightning/uiObjectInfoApi` object info and picklist wires,
`lightning/uiRelatedListApi` child rows, schema tokens, custom labels, static
resources and subpaths, content assets, user values, checked i18n values, form
factor, custom permission defaults, Experience Cloud context, local message
service, resource loading, toast events, workspace API approximations,
alert/confirm/prompt/config/page-reference helper shims, Flow screen and
refresh events, practical common and expanded checked base components, and
packaged local SLDS 2 styling with classic SLDS assets available. Create
defaults include object info, record defaults, and project layout field
sections when available, with a generated full layout from createable fields as
the local fallback.
`lightning/uiLayoutApi` `getLayout` returns the same local Record Layout shape.
Local org data comes from project schema plus Glade storage fixtures in
`data/*.json`.

When an LWC needs real records or Apex controller data, put the rows the
component needs into a Glade storage fixture under `data/` and run the shell
from the project:

```bash
glade dev lwc --project . --port 8080
```

The active builder context flows into `recordId`, `objectApiName`, LDS wire
adapters, record forms, output fields, navigation state, and controller
arguments that the component passes through.

The shell exposes current local state for tooling:

```text
/lightning/local/context.json
```

That JSON includes active route, PageReference, route context, mounted
components, routes, diagnostics, and supported services.

Read [LWC_LOCAL_SHELL.md](LWC_LOCAL_SHELL.md) for route details and current
limits. Read [LWC_SUPPORT.md](LWC_SUPPORT.md) for the support table.

## Symbol cache

Code intelligence cache files live under `.glade/symbols`. They are separate
from the test and DAP startup caches. `glade schema import describe --project-cache .`
can populate schema symbols from captured describe JSON. This example resolves
`Account.Name` from the imported schema in a project with Apex source and no
local object metadata.

```bash
mkdir -p schema
glade schema import describe --input reports/org-describe.json --output schema/local.schema.json --project-cache .
glade inspect definition --project . --symbol Account.Name
glade inspect references --project . --symbol RefinementService.createFileRow --json
glade refactor rename --project . --symbol RefinementService --to FileRefinementService --dry-run --json
```

`glade refactor rename` can also locate a symbol by `--file`, `--line`, and
`--column`. Use a project-relative path and one-based coordinates. Rename
previews edits by default. Use `--write` to apply the plan after the stale-file
checks.

## Run Visualforce pages locally

Visualforce local rendering is a preview feature. It gives useful local
`/apex/<PageName>` previews, not full hosted Visualforce parity.

Start the Visualforce dev server from a Salesforce-shaped project:

```bash
glade dev vf --project . --addr 127.0.0.1:8080 --open
```

The `testdata/local-tests/visualforce-rendering` project produces this
startup output, with the watched path abbreviated.

```text
Visualforce dev server: http://127.0.0.1:8080
Pages: 1 available
  /apex/Core
Watching ... for .page, .component, .cls, aura, lwc, and static resource changes.
```

Pages render as the seeded local user. To render as someone else, set
`GLADE_VISUALFORCE_HTML_USER_ID` to the Id of an existing local `User` row.
`glade server` and public demos have no default user: without the variable,
their `/apex` routes return `Visualforce HTML execution user is not configured`.

Open the sign-in link that the command prints, or add `--open`. It goes to the
project's page, or to a list at `/apex` when there is more than one.
Render diagnostics use a local HTML overlay with the page file and Visualforce
expression when Glade can pin the source. The same server exposes the current
standard-component support rows as local JSON. Use the same credential with the
`glade_curl` helper from [Owner credentials](https://glade.sh/guide/local-api-server#owner-credentials).

```bash
glade_curl /services/data/v65.0/glade/visualforce/support
```

Use `--port 8080` for the common localhost shortcut. Use an ephemeral address
and a ready file for scripts:

```bash
glade dev vf --project . --addr 127.0.0.1:0 --ready-file /tmp/glade-vf-ready.json
```

The local renderer covers common standard components, custom components,
controller actions, page messages, expression and form binding, static
resources, uploads, remoting envelopes, Lightning Out/LWC hosts, AJAX refresh
paths, and local PDF fallback output. It does not promise Salesforce-hosted
chrome, every component edge, exact lifecycle timing, Apex
`PageReference.getContent*` parity, or byte-for-byte PDF output.

Form posts carry signed Visualforce view state and a CSRF token. Controller and
extension state comes back across posts, while Apex fields marked `transient`
stay out of the saved state. Lightning Out pages validate `ltng:outApp`
dependencies before creating local LWC modules, so a missing Aura dependency or
component name reports a local rendering diagnostic instead of a browser fetch
failure.

## Run tests without an org

Run every local Apex test:

```bash
glade test --project . --json
```

Run one test class or one method:

```bash
glade test --project . --class RefinementServiceTest --json
glade test --project . --class RefinementServiceTest --method createsAndLabelsFileRow --json
```

Use `--read-only` for a single local run without project writes. It bypasses
test-server and cache reuse. Put any requested artifact files outside the
project. Use the regular local runner for watch, daemon, wizard, debug, UI,
and class-shard generation modes.

A compile error blocks only the classes it reaches. A class with a compile
error, and every class that references it directly or through other classes,
is excluded. Their tests report `compile_error`. A dependent class reports the
Salesforce message `Dependent class is invalid and needs recompilation`, which
names the class it references, and the line of the root class's error. A class
with errors of its own reports only those, even when it also references,
implements, or extends an invalid class. A class whose only errors are methods
it must implement for an invalid interface or superclass is a dependent of
that type. References bind as
Apex binds them: a local variable, parameter, field, method, inner class, or
a setter's implicit `value` with the same name as a class is not a reference,
a reference inside a SOQL or SOSL bind expression is, and names compare
without case. `Type.forName` and other string literals are not
references. All other tests run.

The console, JUnit, GitHub annotation, and HTML reports list the excluded
classes. JSON lists them by name under `excludedClasses` with `className`,
`file`, `line`, `dependsOn`, `root`, and `message`; a root class with more than
one error also lists each in `problems`. If a dependency signature change
invalidates the class selected with `--class`, the report lists only that class
and the command exits with code `100`. This also applies when `--method` selects
one of its methods. Run `glade test --project . --json` to see the project-wide
exclusions. Compile exclusions fail a run even when every test that ran passed.
A compile error that cannot be attributed to a class or trigger keeps the whole
project from running. Class metadata errors, such as an unsupported
`apiVersion` in a `-meta.xml` file, also block the whole project.
A trigger that references an invalid class is excluded alongside
that class and its dependents; unrelated tests still run. Missing package
dependencies are scoped to classes that statically reference the missing
namespace and their dependents when Glade can attribute the diagnostic.
Unattributed dependency errors retain the whole-project fallback. In that fallback every
selected test reports `compile_error`. The first test's `problem.message`
lists each diagnostic once; each later test's message keeps the first
diagnostic line and names the test that carries the full list.

A file that Salesforce runs but that Glade itself cannot run, or cannot run
completely, never fails a test on its own. The report lists each one under
"Glade did not fully run", with the reason, and JSON lists them under `notRun`.
A test that relies on such a flow or trigger proves nothing until Glade
supports it. A trigger with a compile error is listed with the excluded
classes and fails the run.

## Running user and limits

The default local running user uses `America/Los_Angeles`. Local Datetime
construction, date components, and `format()` follow the current user's time
zone; GMT methods keep GMT semantics. Set `TimeZoneSidKey` explicitly on users
you insert for `System.runAs` rather than relying on a default. Configure the
default running test user with `test.user.timeZone`, `test.user.locale`,
`test.user.language`, and `test.user.defaultCurrencyIsoCode`. Set `test.clock.start`
to an RFC3339 timestamp to choose the initial test date. See
[the configuration guide](CONFIG.md#test-user-and-clock) for defaults and validation.

`glade test --runtime-rest-api-version <version>` selects the REST API version
of the local test org. The default is `68.0`. Source API versions still come
from the project and class metadata.

Apex tests use strict governor limits by default, while anonymous Apex uses
permissive mode. Both `glade test` and `glade exec` accept
`--limit-mode strict|permissive`. Their `--limit-profile` and individual cap
flags configure local limits independently of the mode.

The checked Winter '27 `Limits.getLimitHeapSize()` values are 10,000,000 bytes
for synchronous Apex (including tests and Scheduled Apex) and 25,000,000 for
Queueable, future, and Batchable execution. Local heap usage is an approximation;
these reported caps do not establish exact hosted allocation accounting.

During `Test.stopTest()`, ordinary Apex exceptions from platform-event
subscribers do not fail the enclosing test. Writes made before the exception
remain visible. Retry/checkpoint handling and internal VM errors have separate
paths; this rule does not suppress every asynchronous failure.

When a test method returns, Glade runs the jobs it left pending, as Salesforce
does: jobs submitted after `Test.startTest()` without `Test.stopTest()`, after
`Test.stopTest()`, and scheduled Apex in both cases. A job that throws, fails an
assertion or exceeds a limit there fails the test with its own exception. A
test that failed runs none of them, and platform events are not delivered.

## Capture local run telemetry

`glade check` and local `glade test` runs can write CPU and heap profiles. A
local one-shot run can also write opt-in performance counters. Keep each
artifact path distinct:

```bash
mkdir -p reports
glade check --project . --cpu-profile reports/check.cpu.pprof --mem-profile reports/check.mem.pprof --perf-json reports/check.perf.json
glade test --project . --no-serve --no-cache --cpu-profile reports/test.cpu.pprof --mem-profile reports/test.mem.pprof --perf-json reports/test.perf.json
```

These files are local profiling artifacts. They help investigate local runtime
costs; they do not replace Salesforce validation. CPU and heap profiles capture
the lifetime of the local command and may also profile daemon or watch mode;
they are written when that command exits and cannot be used with `--connect`.
`--perf-json` is for a local one-shot run and cannot be combined with daemon,
watch, watch-once, connect, wizard, last-failed, or shard-plan-only modes.

Check performance JSON reports the project and semantic cache provenance.
`semanticCache.source` records whether the exact result came from memory, disk,
or build; related fields report waits, safe-miss reasons, retained bytes, and
evictions. Check counters also cover physical source reads, reused logical
views, allocations, and garbage collection.

Test performance JSON adds an `execution` object with invocation arguments,
requested and effective parallelism, method-parallel policy, `GOMAXPROCS`, disk
cache policy, and execution mode. Its remaining counters cover cache phases
and slow classes or methods. These versioned local artifacts contain project
paths and, for tests, command arguments, so review them before sharing.

`glade check` and the test semantic gate store exact results under
`.glade/semantic/`. Use `glade check --no-cache` or test `--no-cache` to bypass
semantic cache reads, writes, and memory reuse. Immutable source-generation
validation still runs before any cached result is published or returned.

## Run a performance risk scan

Generate an advisory performance report from source and metadata first:

```bash
# Uses the default public registry; custom registries, archives, and links are also supported.
mkdir -p reports
glade plugins install @glade/performance
glade performance scan --project . --format json > reports/glade-performance.json
```

Add trace data from a representative local run to rank measured paths first:

```bash
mkdir -p reports
glade test --project . --class RefinementServiceTest --trace reports/slow-path.trace.json
glade performance scan --project . --trace reports/slow-path.trace.json --format markdown --top 10
```

Static findings are leads. Trace-backed findings are measured local evidence.
Org facts raise or lower confidence when metadata or data shape changes the
risk.

For org-shape triage, pass a local snapshot. The plugin never logs in to
Salesforce for this path:

```bash
glade performance scan --project . --org-facts reports/org-facts.json --fail-on high
glade performance scan --project . --format sarif > reports/glade-performance.sarif
```

Plugin install, archive, and author details are in [PLUGINS.md](PLUGINS.md).
The short alias `performance` resolves to `@glade/performance`.

Use `--parallelism` to set the local worker budget, capped at Go's
`GOMAXPROCS`. Method-level parallel execution is on by default and uses
`GOMAXPROCS` workers unless you pass `--parallelism`. `--no-parallel-methods`
runs methods serially within each class and defaults the worker budget to one.
The scheduler uses recorded class durations when available and shifts freed
capacity to methods in the remaining classes.

```bash
glade test --project . --parallelism 8 --json
```

For repositories with roughly 2,000 tests or more, start with
`--parallelism 2`, or raise the outer runner's whole-run wall-clock cap to
allow the selected suite to finish. Choose parallelism within the host's memory
budget. This whole-run cap is separate from Glade's per-test `--test-timeout`.

Classes run longest-first using recorded durations when available; without
history, classes with more test methods run first. Reports list each class at
its first occurrence in the test selection and keep its methods in selection
order. An outer runner that stops the process at its cap can leave smaller
classes unobserved. Record the selected class list, duration history,
parallelism, and class ordering alongside each
run's results. Keep completed results separate from canceled or unstarted tests;
a capped run does not establish a verdict for those tests. Use exact class files
or balanced shards to finish the remaining selection.

## Split and balance test suites

Use an exact class file when a wrapper already owns selection. It contains one
class per line; blank lines and lines beginning with `#` are ignored:

```bash
glade test --project . --class-file test-classes.txt
```

Run one deterministic shard, or write balanced class lists for separate
workers:

```bash
glade test --project . --shard-count 4 --shard-index 0
glade test --project . \
  --shard-count 4 \
  --duration-history .glade/test-durations.json \
  --write-class-shards reports/test-shards
```

An unfiltered, unsharded run maintains `.glade/test-durations.json`. Duration
history balances later shards; the assignment is deterministic for the same
selected classes, shard count, and history. `--write-class-shards` writes
`shard-NNN.txt` files and exits without running tests.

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
The cap starts when a test or `@TestSetup` begins; it is not a project-loading
or `glade check` deadline. Disabling it still preserves caller cancellation.

SIGINT and SIGTERM request cooperative cancellation. An executing test reports
cancellation through the normal test summary. Check and test startup honor
cancellation between loading phases; a synchronous load, parse, or semantic
analysis already in progress must finish before that boundary is reached.
After cancellation is requested, default signal handling is restored so a later
signal can terminate the process.

Keep an explicit cap in CI:

```bash
glade test --test-timeout 2m
```

For a longer local run or to disable the cap:

```bash
GLADE_TEST_TIMEOUT=15m glade test
GLADE_TEST_TIMEOUT=0 glade test
```

With a finite memory limit, `--gc-aggressive` sets `GOGC=off`, making garbage
collection follow Go's soft memory limit instead of a heap-growth percentage.
Without that flag the default limit for `glade test` is half the memory of the
machine or container, at least 4 GiB and at most 16 GiB. With the flag it is
4 GiB. An explicit `GOMEMLIMIT` always wins.
Set a limit appropriate for the host and leave room for other processes:

```bash
GOMEMLIMIT=2GiB glade test --project . --no-serve --gc-aggressive --parallelism 2
```

Use `--no-serve` to apply these settings to the process executing the tests.
An existing test server retains its own startup GC settings.

The limit is a soft target for Go runtime memory, not a hard process RSS cap.
If the effective soft limit is unlimited (`GOMEMLIMIT=off` or Go's maximum
`int64` limit), `--gc-aggressive` falls back to `GOGC=50` so automatic
heap-growth collection remains enabled.

## Run Tests Affected By Local Changes

Instead of running the whole suite on every edit, `glade` can run only the tests
affected by your changes. This is the fast inner loop: change a class, run the
handful of tests that exercise it, get a verdict in a fraction of the time.

### How selection works (no extra steps)

Selection is **fully static and automatic**. There is no profiling pass, no
instrumentation run, and nothing to record or keep in sync. `glade` reads the
type index it already builds for compilation and derives a **reference graph**:
an edge means "type A uses type B" (B is named in A's source, or is A's
superclass or an interface A implements).

When a file changes, `glade` walks that graph **backwards** from the changed
type to find every test that reaches it — directly or transitively through
helper classes, base classes, and interfaces. So a change to a deep utility
class that no test names by hand still selects the tests that depend on it
through the call chain.

This mirrors how the platform treats your org: compiled classes and their
relationships are static metadata, so the dependency graph is a free byproduct
of indexing. Only the data records change between tests, never the graph.

Every watch event reports a `selection` with one of three modes:

| Mode     | Meaning                                                                 |
| -------- | ----------------------------------------------------------------------- |
| `direct` | A precise set of test classes reaches the changed types. Only they run. |
| `all`    | Conservative fallback — the full suite runs (see below).                |
| `none`   | The change cannot affect any test (e.g. a change with no tests present).|

To never skip a test that could catch a regression, selection falls back to
`all` whenever it cannot prove a precise set:

- a changed production class that no test reaches (it may be called dynamically);
- a changed class not found in the type index;
- a changed **trigger** (it can fire for any DML in any test);
- changed **object or field metadata** (schema affects the whole org).

### Run once against a git ref

Use `glade test changed --since <git-ref>` to select tests from everything
changed since a ref. The ref is passed to git, so common choices are
`origin/main`, `main`, or the merge-base branch CI uses.

```bash
git fetch origin main
glade test changed --project . --since origin/main --json --no-progress
```

`--since` defaults to `HEAD`. Use `glade test --changed-since <git-ref>` when
you need one-shot test flags such as `--junit` alongside affected-test selection.

Only the selected classes execute. If the change set hits a trigger or schema,
the full suite runs automatically.

### Watch mode for editor-style feedback

To watch tests yourself, run `glade dev watch`. It shows each result when the
run ends, and saves the run files when you stop it with Ctrl-C. A stop between
runs says where those files are.

```bash
glade dev watch --project .
```

For tools that read JSON lines, `glade test --watch` re-runs on save and streams
newline-delimited JSON (NDJSON) events. The first run covers the full set, or the
explicit class/method selection; later runs select affected tests.

```bash
glade test --project . --watch          # run continuously
glade test --project . --watch-once     # run the initial selection, then exit
```

`--debounce <duration>` groups file changes for 200ms by default. Set
`--watch-backend` to `native` or `poll` to choose the backend explicitly.
The default `auto` uses native watching with a polling fallback.

`--watch-once` does not wait for an edit or select from a Git diff. Use
`glade test changed --since <git-ref>` for a one-shot affected-test run. An empty
selection is not runtime evidence for the change; inspect the selected and
executed test counts.

This NDJSON excerpt shows the next run after editing `RefinementService.cls`
in the Refinement Service sample. The initial run is omitted.

```json
{"schemaVersion":1,"event":"watch.started","time":"2026-11-28T09:13:06.153918893Z","config":{"root":".","debounceMillis":200,"backend":"poll"}}
{"schemaVersion":1,"event":"watch.changes","time":"2026-11-28T09:13:07.547216491Z","changes":[{"path":"/path/to/project/force-app/main/default/classes/RefinementService.cls","op":"modified","kind":"apex_class","name":"RefinementService","before":{"modTimeUnixNano":1795856712694754927,"size":332},"after":{"modTimeUnixNano":1795857187514023958,"size":362}}]}
{"schemaVersion":1,"event":"watch.debounced","time":"2026-11-28T09:13:07.547322158Z","delayMs":200,"changes":[{"path":"/path/to/project/force-app/main/default/classes/RefinementService.cls","op":"modified","kind":"apex_class","name":"RefinementService","before":{"modTimeUnixNano":1795856712694754927,"size":332},"after":{"modTimeUnixNano":1795857187514023958,"size":362}}]}
{"schemaVersion":1,"event":"watch.tests_selected","time":"2026-11-28T09:13:07.548730224Z","selection":{"mode":"direct","testClasses":["RefinementServiceTest"],"reason":"changed types reach affected tests"}}
{"schemaVersion":1,"event":"watch.run_started","time":"2026-11-28T09:13:07.548776322Z","runId":2,"testClasses":["RefinementServiceTest"]}
{"schemaVersion":1,"event":"watch.run_finished","time":"2026-11-28T09:13:08.269903696Z","runId":2,"summary":{"total":1,"passed":1,"failed":0,"compileErrors":0,"unsupported":0,"passedAll":true}}
```

Editing a trigger selects the full suite:

```json
{"schemaVersion":1,"event":"watch.tests_selected","time":"2026-11-28T09:13:08.269903696Z","selection":{"mode":"all","testClasses":["RefinementServiceTest"],"reason":"changed trigger may affect any test"}}
```

### Startup cache and warm runs

Large projects pay a startup cost to build local org state and compile project
helpers before the first test runs. Eligible `glade test` modes can persist
that harness in `.glade/test/startup.meta.json` plus a hashed
`startup.payload.<sha256>.gob` and reload it when fingerprint checks pass.
One-shot parallel-method runs with more than one effective worker deliberately
bypass restored-runtime disk caching to protect isolation; `glade test
--wizard` prints the effective policy.

Semantic analysis is independent. `glade check` and `glade test` can reuse an
exact result under `.glade/semantic/` from memory, disk, or build even when the
restored-runtime payload is bypassed. Source, companion metadata, schema,
dependencies, analyzer and platform ABIs, and options must all match.

**Read [TEST_STARTUP_CACHE.md](TEST_STARTUP_CACHE.md) for the full rules** —
what is cached, when it is written, how freshness works, and when a bad cache
can make results untrustworthy.

Quick reference:

| Goal | Command |
| ---- | ------- |
| Run tests affected by changed files | `glade test changed --project . --since HEAD` |
| Rerun the last failed tests | `glade test failed --project .` |
| Pick the next loop command | `glade test --project . --wizard` |
| Delete startup and semantic caches | `glade test clear-cache --project .` |
| One run without startup or semantic cache reuse | `glade test --project . --no-cache` |
| Fastest repeated CLI loops | `glade test serve --project .` (see below) |

Clear the caches after `git pull`, branch switches, Glade upgrades, or whenever
tests behave as if old project state is still loaded. `--no-cache` bypasses the
startup and semantic caches, including semantic memory reuse, while debugging
harness, org-inference, or analysis issues. A separately running test server
keeps its own memory until stopped or restarted.

For the fastest repeated loops, start a persistent test server in one terminal:

```bash
glade test serve --project .
```

Then run focused tests from another terminal. `glade test` auto-connects when
`.glade/test/serve.sock` is reachable:

```bash
glade test daemon status --project .
glade test --project . --class RefinementServiceTest
glade test daemon stop --project .
```

Use `--connect` to require the server, or `--no-serve` to force a local cold or
disk-cache warm build. See the [test server options](TEST_STARTUP_CACHE.md#test-server-glade-test-serve)
for warmup, watching, and socket settings.

### Keep the index warm inside one watch loop

For a single long-lived watch session, `--daemon` holds a warm, incrementally
updated index and reference graph in-process. Eligible Apex-only edits update
incrementally. Metadata, configuration, project-topology, uncertain, and
recovery changes fall back to an authoritative rebuild. Selection remains
conservative, so a change that cannot be proven safe runs the full suite.

```bash
glade test --project . --daemon --watch
```

Use `glade test serve` when separate CLI invocations should stay warm. Use
`--daemon` when one `glade test --watch` process should avoid reloading the
project on every save. For a one-shot changed-file run, use
`glade test changed --project . --since origin/main`.

## Per-test impact traces

`glade test --impact-json <path>` writes a versioned JSON artifact alongside
normal test results. It runs the local one-shot test runner, honors class,
method and shard selection, and records passing and failing tests. It works
with `--read-only` when the artifact is outside the project. New artifact
directories use mode 0700 and new files use mode 0600.

Each `tests` entry identifies its class, method, source file and status. Its
sorted, deduplicated `sourceFiles`, `classes`, `methods` and `operations`
describe observed execution. Paths are relative to the project root, with
forward slashes; dependencies outside that root retain `../` components.
Operations include observed DML, SOQL and describe activity. Arguments, record
values, query text and source contents are omitted.

`sharedInputs` applies to every test. It conservatively includes indexed Apex
sources, their companion metadata, loaded project metadata, dependency
artifacts, schema snapshots and configuration paths. Org shape inputs include
`config/project-scratch-def.json`, `config/hc-project-scratch-def.json`,
`cumulusci.yml`, `cumulusci.template.yml` and the `config_file` JSON paths
discovered by the project loader in either CumulusCI file. These paths are
included for project, dependency and shim roots. Configuration and Apex
companion paths may be listed when absent, because adding them can change
behavior. Compilation and shared initialization consume inputs before a test
method runs; the artifact does not attribute those inputs to one method.

The top-level `inputInventoryComplete` field is explicitly `false`, even for
an empty report. This inventory is partial: inherited configuration, runner
data reads and negative dependencies are not exhaustively recorded. Every
reported test also carries `project-input-inventory-incomplete` in its
`fallbackReasons`. A loaded project or an untruncated trace does not establish
inventory completeness. Consumers **must run the full suite** when this field
is false or absent, including when consuming artifacts from older versions.
The current implementation never sets it to true; these artifacts cannot yet
authorize skipping tests.

Tests with other `fallbackReasons` also require conservative selection. For example,
`trace-truncated` means the runner reached its detailed-event bound, and
`test-not-completed` covers compile, cancellation and unsupported outcomes.
An empty artifact after a selector error establishes no execution coverage.

Consumers must run all tests when shared inputs change, the input inventory
changes, a trace is incomplete, or the runtime binary changes without an
independently validated mapping to execution keys. Observed method sets alone
do not prove that skipping a test is safe: static field access, setup, dynamic
lookup, negative dependencies and native dispatch are not exhaustively traced.
This flag records evidence; it does not change the test selector or provide
a mapping from Go changes to native/stdlib methods or semantic diagnostics.

Collection reuses the existing bounded VM trace and test isolation. It adds
trace/profile allocation and CPU cost during execution, then reduces events to
sets. `--trace` requests tracing for the whole run. `--trace-blockers`
retains traces and profiles for non-passing tests with trace events, and
`--slow-test-ms <n>` retains them for tests taking at least that many
milliseconds. The slow-test threshold defaults to `0` (off).
`BenchmarkImpactJSONTestRunner` measures an owned synthetic project with
collection disabled/enabled and reports output size and allocations. Results
depend on the project; tight loops can hit the trace bound. The runner retains
each test's bounded events until reduction, so a small final artifact does not
bound collection memory for a large suite.

`--impact-json` rejects connect, daemon, watch, debug, wizard, last-failed
and shard-plan-only modes. Those paths either execute elsewhere or can return
before running tests. Artifact destinations must be distinct from other
reports and duration history.

## Anonymous Apex

Run a short execute-anonymous snippet against local source:

```bash
glade exec --project . "System.debug('hello from glade');"
```

Use `--db <path>` to run against a SQLite local org. With `exec --dry-run` or
`dap --dry-run`, Glade discards changes made by Apex. Opening the database can
still create it, run migrations, recover a journal, checkpoint a WAL, or refresh
project metadata.

Capture a trace when you need to inspect runtime behavior:

```bash
mkdir -p reports
glade exec --project . --trace reports/trace.json "System.debug(1);"
glade profile analyze reports/trace.json
glade profile analyze reports/trace.json --format pprof > reports/trace.pb.gz
```

## Offline debug log analysis

`glade debug` runs on saved Salesforce logs without org access:

- `parse` prints structured JSON log entries.
- `profile` builds measured runtime output.
- `explain` adds conservative source candidate matches.
- `editor` builds the Apex Log editor map for navigation, folding, hovers, and diagnostics.
- `repro` writes a best-effort Apex test class from the subscriber log.
- `replay` builds dry-run anonymous Apex for VS Code log replay.

```bash
glade debug parse --log logs/apex-debug.log
glade debug profile --log logs/apex-debug.log --format markdown
glade debug explain --log logs/apex-debug.log --project .
glade debug explain --log logs/apex-debug.log --project . --json
glade debug editor --log logs/apex-debug.log --project . --json
glade debug repro --log logs/apex-debug.log --project . > repro.apex
glade debug replay --log logs/apex-debug.log --project . --json
# Set this to a replayable entry index from the editor map for your log.
entry_index=2
glade debug replay --log logs/apex-debug.log --project . --entry-index "$entry_index" --json
```

`repro` infers setup records from SOQL equality filters, entry-point calls from
code-unit or stack-frame entries, and baseline assertions from DML and exception
events. Review the generated source, then save it in the project with a
`.cls` filename that matches its declared class name. Treat it as the first
local reproducer, then tighten the assertions after the bug is understood.

`profile --format` accepts `text` (the default) or `markdown`. `explain`,
`repro`, and `replay` default to a `--min-confidence` of `0.50`. `explain`
applies that threshold to text output. `editor` defaults to `0.35` and uses
`--max-candidates` to control the maximum number of source candidates,
which defaults to five.

`editor` uses that same evidence to make `.apexlog` and `.apex.log` files
easier to scan in VS Code. It folds execution units, methods, constructors,
SOQL, DML, limits, and exceptions. It links classes, methods, source-line
events, variables, SOQL objects, SOQL fields, and DML objects when local source
or metadata proves the target. Downloaded `.log` or `.txt` files can use
`Glade: Treat Current File as Apex Log`.

`replay` uses the same evidence to create anonymous Apex that VS Code can run
through `glade dap --dry-run`. `--entry-index` replays from one source-backed
frame when the log has enough entry-point evidence.

For best replay and editor navigation, capture Apex Code at FINEST, Apex
Profiling at FINE, Callout at INFO, Database at FINE, System at DEBUG,
Validation at INFO, Visualforce at INFO, Workflow at INFO, and NBA/Wave/other
feature categories at NONE unless the feature is in the path. The minimum useful
trace is Apex Code: FINE, Apex Profiling: INFO, Database: INFO, System: DEBUG,
Validation: INFO, and Workflow: INFO. Variable navigation and frame replay lose
shape when Apex Code is below FINEST. SOQL and DML links lose shape when
Database is below INFO. Limit folding loses shape when Apex Profiling is below
INFO.

## Playground

Use the browser playground for quick experiments with local files, anonymous
Apex, logs, limits, traces, and local org diffs:

```bash
glade playground --project . --db .glade/playground/org.sqlite --open
```

The playground runs on localhost and uses the same compiler, VM, and storage
layers as `glade test` and `glade exec`.

Static resources and playground workspaces accept only regular, supported files
that resolve beneath their selected roots. Unsafe paths and symlink escapes are
rejected.
