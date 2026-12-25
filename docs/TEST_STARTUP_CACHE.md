# Test startup cache

This page is the repository companion to [Test startup cache](https://glade.sh/guide/modules#test-startup-cache) on the site.

`glade test` can reuse warmed project state between runs. That saves time on
large projects, but a stale cache can make tests pass or fail against the wrong
local org or compiled helpers. Treat the cache as a performance optimization,
not a source of truth.

## What gets cached

The disk cache stores the expensive **harness** work that happens before your
tests execute:

| Cached | Not cached |
| ------ | ---------- |
| Local org state built from project metadata and Apex references | Per-test org clones |
| Inferred standard fields, record types, and related org shape | Test results or reports |
| Compiled project helper methods, classes, and triggers | Git state or branch selection |
| Visualforce page names registered on the base VM | Whether a test server is running |

Test methods themselves are compiled separately per run. The cache only affects
how long you wait before the first test starts.

## Where it lives

All test-runtime artifacts live under `.glade/test/` in the project root:

| File | Purpose |
| ---- | ------- |
| `startup.meta.json` | Opaque binary header with freshness manifest, checksum, and payload hash |
| `startup.payload.<sha256>.gob` | Gob-encoded org and compiled runtime payload |
| `serve.sock` | Unix socket for `glade test serve` (when a server is running) |
| `serve.pid` | PID file for the running test server |

The header keeps the historical `.json` suffix for path compatibility, but it
is a bounded, checksummed binary header. It is a private implementation
artifact. Do not parse or edit it.

`.glade/` is gitignored by default. Do not commit these files.

## Daemon directory trust rule

On macOS and Linux, `glade test serve` and the commands that find it use the
project-local `.glade/test/` directory only when every existing path component
is owned by you or root and is not group- or world-writable (a sticky shared
directory such as `/tmp` is allowed as an ancestor). Glade checks owner and mode
on every use, not only at creation. A volume whose root is group-writable fails
this check.

When the check fails, or the socket path would be too long, Glade refuses that
location, prints one warning line, and uses a `glade-test-serve-<hash>`
directory under `glade/` in the per-user cache directory. If the cache directory
cannot be determined or fails the same check, it uses the temp root. Glade creates
the directory with mode
0700. It never reads a PID file or socket from a refused location.

`glade dap` uses a **separate** cache at `.glade/dap/startup.json`. Clearing or
changing the test cache does not affect DAP.

## Warm runtime layers and semantic results

Glade can keep test runtime state warm at three levels. They are related but
independent.

1. **Disk cache (`startup.meta.json` plus payload)** — survives across CLI
   invocations and terminal restarts. Loaded on the next `glade test` when
   freshness checks pass.
2. **In-process cache** — lives inside a single `glade test`, `glade test serve`,
   or `glade test --daemon --watch` process. Dropped when the process exits.
3. **Test server (`glade test serve`)** — keeps layer 2 warm across separate CLI
   runs by auto-connecting through `serve.sock`.

A fast run might use disk cache only. A faster loop uses `glade test serve`. The
slowest path is a cold harness build with no disk hit.

Semantic analysis has a separate exact-result cache under `.glade/semantic/`.
Both `glade check` and the test semantic gate can reuse it from memory, disk, or
build a new result. Reuse requires exact project source, companion metadata,
schema, dependency, semantic ABI, platform ABI, and analysis-option identity.
Mismatch, corruption, or an incomplete source generation cannot be accepted as
current.

## When the disk cache is created

`startup.meta.json` and `startup.payload.<sha256>.gob` are written **after** a
full cold harness build completes:

1. Load project, schema, and type index.
2. Build local org state (`orgFromIndex`) and compile project helpers.
3. Write the gob payload under its SHA-256 name.
4. Atomically write `.glade/test/startup.meta.json` (temp file + rename).

Creation is skipped when:

- `--no-cache` is set on the run.
- A one-shot run uses parallel methods with more than one effective worker.
  That mode deliberately bypasses restored-runtime disk caching to protect test
  isolation. `glade test --wizard` prints the effective policy.
- A fresh split cache was already loaded for this harness build (no rewrite on
  every run).

The first eligible test run on a large project pays the cold cost and writes
the cache for later eligible runs. Use `glade test serve` for the fastest
repeated commands from separate terminals.

## When the disk cache is loaded

On each run whose effective cache policy allows restored-runtime disk reuse
(unless `--no-cache` or a running test server handles the request), Glade:

1. Reads `startup.meta.json` if it exists.
2. Verifies the cache version, manifest schema, and platform ABI.
3. Reloads the project and verifies the header manifest is **fresh** (see below).
4. If fresh, checks the payload file name, size, and SHA-256 hash.
5. Verifies the test runtime ABI, then restores org state and compiled runtime
   and skips the cold harness.
6. If missing, corrupt, stale, wrong version, or hash-mismatched, performs a
   cold build and may write a new cache.

Headerless legacy `startup.gob` files are ignored and trigger a cold rebuild.
Malformed, oversized, checksum-invalid, or corrupt headers and payloads are
also ignored and trigger a cold rebuild. Payload writes are streamed to a
content-addressed temporary file and activated atomically.

## Freshness: how the cache stays up to date

Each cache entry carries a schema-versioned **manifest** of fingerprints
recorded at write time. The current cache version is **28** and the current
manifest schema is **1**. On load, `Fresh()` requires:

- Cache version, manifest schema, and platform ABI match the running Glade
  binary. The test runtime ABI is checked separately.
- `projectRoot` matches the current `--project` path.
- Reloading the project and rebuilding its trusted input set succeeds.
- The rebuilt set exactly matches the recorded project, dependency, package
  shim, artifact, and config paths. Additions, deletions, and renames are
  stale.
- The canonical project digest still matches. It covers API version,
  namespace, namespace remaps, package directories, managed dependencies,
  artifacts, package shims, and effective org-shape features.
- Every tracked file still has the recorded size and modification time. These
  are early rejection checks only. Acceptance also requires the recorded
  SHA-256 content hash to match.

### Tracked project files

The manifest includes paths from the reloaded project model, including Apex
classes and triggers, object and field metadata, profiles, permission sets,
recursive managed-package dependency projects, package-shim projects,
dependency artifacts, and other metadata files Glade indexes. It also includes
the inputs discovered directly by the test runtime:

- Optional `-meta.xml` sidecars for every known Apex class and trigger. These
  files select the API version used to compile project methods.
- `*.notiftype` and `*.notiftype-meta.xml` files below the project root. These
  files populate `CustomNotificationType` records.
- JSON files below eligible `data` directories in the main project and loaded
  direct managed dependencies. These files contribute inferred fields,
  relationships, and record types. Hidden directories and generated or
  dependency directories such as `node_modules`, `vendor`, `dist`, and `bin`
  are skipped, matching runtime discovery. Transitive dependency data is not
  scanned because the test runtime does not consume it.

Unrelated JSON files outside `data` directories are not cache inputs.

### Tracked config files

- `sfdx-project.json`
- `glade.yml`
- `config/project-scratch-def.json`
- `config/hc-project-scratch-def.json`
- `cumulusci.yml`
- `cumulusci.template.yml`
- JSON scratch definitions referenced by CumulusCI `config_file` entries
- JSON scratch definitions named by `definitionFile` in `sfdx-project.json`

An optional config file is part of the exact set as soon as it exists. Adding a
new `glade.yml`, scratch definition, or CumulusCI input invalidates a cache that
was built without it.

### Package roots and project semantics

Package directory roots are rebuilt from the current project instead of being
trusted from the stored header. Relevant files below those roots are compared
as a deterministic sorted set. The manifest also records a canonical semantic
digest, so an effective API version, namespace, remap, dependency, artifact,
shim, package-directory, or feature change cannot reuse the old harness.

## Source generations and the seal

A test run, a warm-up, and a daemon request each work on one **generation**:
the Apex source and `-meta.xml` companion bytes captured when the index was
built, with the SHA-256 of each file taken from those same bytes.

**Identity.** The content digests are the generation's identity. The runtime
key, the semantic result identity, and the startup-cache manifest are all
derived from them, so a cache entry can only be found by a request that holds
the same bytes. A file's stamp (device, inode, size, mtime, ctime) is not part
of the identity. It is evidence that a file still holds the captured bytes.

**Evidence.** A stamp is only evidence for a file that was already quiet when
it was read: any later write moves mtime or ctime past that read. A file
touched within two seconds of the read is *racy*. A same-size write inside one
timestamp tick can leave every stamp field unchanged, so for a racy file only
its bytes are evidence. No digest is ever reused for a racy file on the
strength of its stamp, in one request or across requests.

**Capture and consumers.** Compilation, semantic analysis, diagnostics, test
planning, and execution read only the captured bytes. Nothing after capture
reads a source from disk to compile, analyze, or plan it.

**The seal.** Each request keeps one seal for its generation
(`internal/apextest/generation_seal.go`). Every validation boundary observes
the files through it:

- a quiet file is read once, at its first boundary, unless a digest for its
  exact stamp is already trusted; later boundaries compare its stamp;
- a recently saved file that the filesystem clock has already ticked past is
  read once, at its first boundary, like a quiet file. The request measures
  the clock with a probe: it writes one byte to a file of its own on the same
  device (in the temporary or user cache directory, never in the project) and
  reads that file's ctime back. The process keeps the greatest fresh reading
  per device for up to one second of monotonic time. A detected wall clock
  rollback discards those readings. While the clock advances, a later write
  on the device gets a ctime no earlier than the probe's, so a file with a
  strictly earlier ctime cannot change again without its stamp moving. A
  missing, expired, or insufficient reading can be refreshed for the device.
  Requests can share a digest while its exact stamp and original probe
  both remain valid. If that probe expires or a rollback invalidates it,
  an open request reads the file again at the seal. Only digests verified
  independently of the probe can enter the Visualforce disk cache.
  A changed source with a proven stamp fails the request at its first
  boundary;
- a racy file, one still in the probe's own tick or on a device with no
  probe location, is accepted on its captured digest at every boundary
  without a read. A racy source whose size is not the captured size is the exception:
  it cannot hold the captured bytes, so the boundary reads it at once and the
  request fails before it compiles anything.

After its last boundary the request seals. The seal reads every racy file
once. A quiet file is decided by the stamp comparison of the last boundary,
which runs just before the seal. Each read must come from
the file the path still names when the read ends, under the stamp that file
had before its first byte was read. An editor's atomic save (write a temporary
file, rename it over the source) is therefore seen even while the old file is
still open. A file that is replaced under three reads in a row is
rejected.

Acceptance means each file matched its captured digest at that file's last
validation. The seal checks pending files in sequence. A file can change
after its check while the seal is still checking another file. The request
continues to use its captured bytes. The files may have matched those bytes
at different times.

An unchanged file normally needs at most one read per request. The seal
rereads a file if the hash did not establish trust, or if the original clock
proof expired or was revoked.

**Results.** A request reports nothing derived from its generation until the
seal has accepted it. That covers passes, failures, compile diagnostics, and
a warm-up's success. A rejected request reports a source snapshot mismatch
instead. The daemon then rebuilds the generation from disk and runs again.

**Publication.** Every write of generation-derived state to a shared cache
goes through the seal: the in-memory runtime, setup, test, and diagnostic
caches, the semantic result (memory and `.glade/semantic/`), and the
startup-cache runtime under `.glade/test/`. Before the seal the write is
queued. An accepted seal runs the queue in order. A rejected seal drops it. The
background disk writer is handed its write only at acceptance, so it never
holds a write for a generation that can still be rejected.

**Startup-cache lookups.** A source digest snapshot says what was compiled,
not what is on disk. A freshness decision uses a digest in place of reading a
file only when the caller's current-digest lookup returns it. The test runner
passes its seal as that lookup. Without a lookup, the file is read and hashed.

File systems without a trustworthy ctime (exFAT, network mounts) have no
stamps. There every boundary reads and hashes every file, as before.

## Cache boundaries

The exact manifest closes the former size/mtime and stored-file-list gaps.
Same-size edits with preserved mtimes are rejected by content hash. Relevant
file additions, deletions, renames, and branch-like directory replacements are
rejected by rebuilding the current set.

**Running test server after `clear-cache`.** `glade test clear-cache` removes
the project-local startup and semantic caches and resets caches in the current
CLI process. A separate `glade test serve` process that is already running
keeps its in-memory warm state until you restart it.

**Glade upgrades.** Cache version, manifest schema, runtime ABI, and platform ABI
changes are safe misses. An old cache is rebuilt rather than decoded as current.

**Read or load errors.** An unreadable input, incomplete manifest, project-load
error, or hash error is a cache miss. Glade rebuilds instead of accepting
partial freshness evidence.

If tests behave as if an old version of the project is still loaded — missing
new classes, stale org fields, or failures that disappear with `--no-cache` —
treat the cache as suspect.

## Commands

```bash
# Delete the project-local startup and semantic caches
glade test clear-cache --project .

# Bypass startup and semantic caches for one run (also skips test-server auto-connect)
glade test --project . --no-cache --class RefinementServiceTest

# Force a local harness build even if a test server is running
glade test --project . --no-serve --class RefinementServiceTest

# Persistent warm server (separate from the disk cache, but shares .glade/test/)
glade test serve --project .

# Inspect or stop the warm server
glade test daemon status --project .
glade test daemon stop --project .

# Print cache/server/next-command hints without running tests
glade test --project . --wizard
```

### When to clear or bypass

| Situation | Action |
| --------- | ------ |
| After `git pull`, branch switch, or large metadata import | `glade test clear-cache` |
| After upgrading Glade | `glade test clear-cache` |
| Harness looks stale; tests don't see new code | `--no-cache` once, then `clear-cache` |
| Debugging org inference or compile issues | `--no-cache` |
| `clear-cache` but serve still feels warm | `glade test daemon stop`, then start `glade test serve` again |

## Test server (`glade test serve`)

`glade test serve` warms the harness in a long-lived process and listens on
`.glade/test/serve.sock`. Later `glade test` runs auto-connect when the socket
is reachable.

With `--watch` (the default), the server watches project files. On Apex class or
trigger changes it reloads the index, drops in-process caches, and rebuilds the
warm runtime. That rebuild also writes a new split startup cache when the
harness completes. Use `--no-watch` to disable background watching.

`--warm` is enabled by default. `glade test serve --no-warm` skips the initial
warmup, so the first client run pays the cold cost. `--socket <path>` changes the
server's listening socket. CLI clients still discover the server through the
standard project socket.

Use `--connect` to require the server. Use `--no-serve` to force a local build
even when a server is running.

## Upgrading a test server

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

## In-process warm (`--daemon`)

`glade test --daemon --watch` keeps the index and reference graph warm inside
one CLI process. It does not replace the startup cache, semantic cache, or test
server. Use it for a single long watch session; use `glade test serve` when
separate terminal invocations should stay warm.

## Report a suspected stale cache

Send these, so the report can be reproduced:

- `glade version`
- the exact `glade test` command
- whether `glade test serve` or `--daemon` was running (`glade test daemon status --project .`)
- what changed since the last good run: branch switch, pull, Glade upgrade, edited metadata
- whether `--no-cache` changes the result, and whether it still does after `glade test clear-cache`

A different result with `--no-cache` is a lead, not proof of a cache bug.

## Related docs

- [LOCAL_TESTING.md](LOCAL_TESTING.md) — day-to-day test workflows
- [EDITOR.md](EDITOR.md) — editor tasks and DAP cache
