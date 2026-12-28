# Architecture

Glade is organized as a set of narrow packages that can be tested separately
and composed by the CLI.

## Current packages

- `cmd/glade`: executable entry point.
- `internal/gladecli`: command routing and user-facing CLI behavior.
- `internal/pluginhost`: plugin manifests, install state, archive and registry
  install, lock restore, and command dispatch to installed executables.
- `internal/apexast`: parser adapter and stable source model over the local
  tree-sitter Apex parser module.
- `internal/config`: `glade.yml` discovery and parsing.
- `internal/diagnostic`: shared diagnostic model for parser, semantic analysis,
  runtime, and CLI.
- `internal/flagparse`, `internal/cliui`, `internal/gladehome`, and
  `internal/runartifact`: shared command parsing, terminal output, user data
  locations, and checked artifact paths.
- `internal/project`: SFDX package directory discovery and source file
  collection.
- `internal/resource`, `internal/orgimport`, and `internal/automation`:
  local project resource loading, Salesforce data import orchestration, and
  editor/automation-facing payload contracts.
- `internal/schema`: Metadata API custom object, field, picklist, and record type
  model.
- `internal/orgdescribe`: captured describe-symbol support for local
  intelligence.
- `internal/typesys`: first symbol index for declarations, members, triggers,
  and schema objects, plus immutable source and companion-metadata build
  artifacts. One physical source byte snapshot can back multiple logical
  namespace or dependency views without another filesystem read.
- `internal/codeintel`: editor-neutral project intelligence built from the type
  index, metadata schema, dependency artifacts, cached describe symbols, and
  source files. It powers symbol inspection, reference queries, conservative
  refactor planning, enterprise graph edges, changed-test selection, semantic
  query diagnostics, local server symbol endpoints, and future editor clients.
- `internal/sema`: semantic analysis for known-type catalogs, declaration and
  member references, method-body checks, overload matching, visibility,
  namespace/schema aliases, and stable diagnostics for the supported subset.
- `internal/ir`: compact executable representation for VM-supported Apex
  statements and expressions.
- `internal/vm`: interpreter for the supported Apex subset, including
  anonymous execution, class and method dispatch, constructors, instance and
  static fields, inheritance/super dispatch, common control flow, exceptions,
  SObjects, SOQL/DML entry points, governor counters, platform API basics, and
  trace/debug snapshots.
- `internal/apextest` and `internal/testreport`: Apex test discovery,
  project class/trigger compilation, `@TestSetup`, per-test org isolation,
  static reset, `startTest`/`stopTest`, `runAs`, Queueable/Future/Batch/
  Scheduled draining, async job records, and console/JSON/JUnit reporting.
- `internal/sobject`: runtime SObject value and schema describe helpers.
- `internal/storage`: org/object/record model, generated standard object schema
  baseline, generated SObject stub field overlay, fixture envelope,
  deterministic IDs, cloneable transaction snapshots, fixture alias/reference
  resolution, deterministic platform users/profiles/permissions, SQLite
  persistence, and schema migrations.
- `internal/soql`: in-memory SOQL parser and executor for the supported query
  subset, including binds, ordering, limits, offsets, `COUNT()`, and simple
  parent relationship projection.
- `internal/sosl`: local SOSL parsing/execution for the supported search
  surface.
- `internal/dml`: DML insert/update/delete/upsert/undelete pipeline,
  all-or-none result shaping, validation, rollback snapshots, and trigger
  invocation hooks for the supported VM paths.
- `internal/dap`: Debug Adapter Protocol framing, request/response handling,
  and snapshot sessions used by `glade exec --debug` and `glade test --debug`.
- `internal/lsp`: stdio LSP/JSON-RPC server backed by the project index for
  initialize/shutdown, diagnostics, symbols, hover, and completion basics.
- `internal/watch`: file classification, snapshot diffing, native/polling watch
  backends, debounce, JSON events, cancellation, incremental Apex re-indexing,
  and reference-graph affected-test selection (reverse-reachability over a static
  type-dependency graph, refreshed incrementally).
- `internal/profile`: native trace/profile aggregation and JSON/Markdown
  reporting.
- `internal/debuglog`, `internal/apexlog`, and `internal/trace`: debug log
  parsing, Apex log surfaces, and native trace event capture.
- `internal/enterprise`, `internal/enterprisegraph`,
  `internal/enterpriseassess`, `internal/enterprisecruft`, and
  `internal/refactorproof`: enterprise report contracts, static project graph,
  assessment findings, conservative cruft classification, and branch proof
  reports. These packages consume the product parser, type index, semantic
  analyzer, trace model, and test-selection graph. They do not regenerate
  support ledgers.
- `internal/server`: Salesforce-shaped HTTP handler for supported SObject CRUD,
  query/queryAll, describe/recent, limits and record counts, identity/userinfo
  stubs, Tooling `executeAnonymous`, local Tooling source/schema metadata reads,
  composite sObject insert, fixture/scoped reset endpoints, project-backed Apex
  REST dispatch, explicit errors for unsupported routes or signatures, and
  optional SQLite-backed persistence.
- `internal/dbmanager`: browser-facing local record-manager API contracts used
  by the DB UI.
- `internal/playground`, `internal/tui`, `internal/visualforce`,
  `internal/aura`, `internal/lwc`, `internal/lwcbrowser`,
  `internal/lwcruntime`, and `internal/lwcshell`: local browser preview,
  terminal UI, Visualforce, Aura/LWC analysis, runtime asset, and shell support.
- `internal/namespaceremap`, `internal/refactor`, and `internal/refactorproof`:
  namespace aliasing and conservative refactor/proof support.
- `internal/startupcache`: validated local test-runtime startup state.
- `internal/frontendcache`: validated frontend generations restored before
  index construction. A cache failure falls back to a fresh build.
- `internal/testdaemon`: long-lived test daemon that holds one immutable
  project generation (index, artifacts, selection graph) for repeated runs.
- `internal/packageartifact`: package build artifacts for dependency source.
- `internal/apexversion` and `internal/apexlang`: API-version ranges and
  version-gated features, and shared Apex language helpers (annotation
  catalog, case-insensitive name lowering).
- `internal/tzdata`, `internal/testutil`, and `internal/repoguard`: embedded
  timezone data, test-only helpers, and repository convention tests.
- `internal/semanticcache`: checksummed, bounded exact semantic results for
  checks and the test semantic gate.
- Maintenance scanners, compatibility fixtures, capability catalogs, advisory
  performance scans, docs inventory, and surface ledgers ship as plugins.
  Salesforce docs inventory extraction lives in the compat plugin because it
  feeds support ledgers, not runtime execution. Plugins
  may depend on this framework; this framework does not depend on plugins.

## Runtime pipeline

1. Load project configuration and Salesforce metadata into one captured source
   generation.
2. Parse the captured Apex source through `internal/apexast`.
3. Build declarations and immutable build artifacts through `internal/typesys`.
4. Build cross-source symbol references through `internal/codeintel`.
5. Type-check through `internal/sema`, optionally reusing a semantic result only
   when its exact content and ABI identity matches the captured generation.
6. Lower checked code into `internal/ir`.
7. Execute with `internal/vm`, routing SObject, SOQL, DML, trigger, limit, and
   platform calls into dedicated packages where behavior has a supported
   baseline.
8. Surface the same runtime through CLI execution, tests, watch mode, LSP/DAP
   snapshots, profile analysis, plugin dispatch, and the local API server.
9. Record diagnostics, traces, profiles, test reports, storage fixtures, and
   server responses in stable machine-readable formats.

## Design constraints

- Keep the parser behind an adapter so grammar dependencies can change.
- Attach source ranges early and preserve them through diagnostics and runtime
  traces.
- Keep source and companion metadata in one immutable generation. Validate that
  generation before publishing or returning cached diagnostics or runtime
  state; a mismatch fails with an explicit generation diagnostic.
- Keep startup-runtime caching and semantic-result caching independent. Cache
  reuse changes latency and resource use, not the Salesforce behavior being
  modeled or the documented compatibility boundary.
- Return explicit unsupported-feature diagnostics instead of panicking.
- Keep Salesforce behavior claims tied to compatibility fixtures.

## Local server data access

The server resolves the user under its request lock. Composite reads share
the same `vm.DataAccess` until a write or a change of org or API version.
Only the indexes of versioned permission rows can outlive a request.
Visualforce Remote Objects use the page's configured user.

Some routes need the live org or a transaction copy.

- Identity, login and session checks resolve the principal before data access.
  Administrators, unresolved profiles and projects without permission files
  keep their existing access.
- REST, Tooling data queries, Bulk queries and search need the stored rows for
  joins and sharing. They check access before computing result pages.
  Direct reads, the record picker and Remote Objects check candidate records
  before returning fields. List and layout adapters receive filtered views.
- REST, composite, Bulk, SOAP, UI API, Lightning, Remote Objects and database
  manager saves need real indexes, automation and rollback. They check keys
  and submitted rows through the request engine. A save returns the committed
  ID even when a fresh read denies access to the fields.
- Apex REST, anonymous Apex, page controllers, remoting and Lightning Apex
  use the VM's own execution mode and sharing rules. Local fixture export,
  import and reset require unrestricted access to operate on the whole org.

## Adding Salesforce functionality

When Salesforce ships something new (a class, namespace, method, or surface) or
a gap is found, keep product runtime changes in this repository and use
installed plugins for gap discovery, fixtures, and support ledger updates.
