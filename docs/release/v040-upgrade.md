# Upgrade from Glade v0.3.x to v0.4.0

The release baseline is v0.3.19. The local data upgrade has been checked from v0.3.16 and v0.3.19.

## Install

1. Stop any Glade servers and test daemons using the project. Run
   `glade test daemon stop --project .` if you use a test daemon. Close any
   editor sessions or other processes that write to the database.
2. Before the first v0.4.0 open, use SQLite’s backup operation to make a
   rollback copy of each database. For the default dev environment, run
   `sqlite3 -readonly .glade/envs/dev.sqlite ".backup 'dev-v03.sqlite'"`
   from the project root. Choose a fresh backup filename for each database.
   The backup includes committed rows still in the write-ahead log (WAL)
   while another connection holds a read snapshot.
3. Replace the binary and toolchain together. For a managed installation, run
   `GLADE_UPDATE_ALLOW_SHELL=1 glade update` and check `glade version`.
   For a source installation, run these commands from the v0.4.0 checkout.

   ```sh
   CGO_ENABLED=1 go build -ldflags '-X github.com/glade-sh/glade/internal/gladecli.Version=v0.4.0' -o bin/glade ./cmd/glade
   export PATH="$PWD/bin:$PATH"
   glade version
   npm ci --prefix third_party/lwc
   glade toolchain install --from .
   ```

   Check that `glade version` prints `glade v0.4.0`. Use the same shell for
   verification. For future sessions and any editor or service that launches
   Glade, configure the absolute path to the new `bin/glade`. If you share a
   toolchain through `GLADE_HOME` or `GLADE_ROOT`, update that location as well.
4. From the existing project, run `glade doctor --project .`,
   `glade check --project .`, and `glade test --project .`. For an LWC
   installation, run `glade toolchain status`. Restart any Glade servers,
   test daemons, or editor sessions that were running during the upgrade.

See [Install Glade](../INSTALL.md#update) for update and verification options.

## Project and local data

Keep your existing `glade.yml`, `sfdx-project.json`, and SQLite files. The
config format is unchanged. When v0.4.0 saves a project binding or an
explicitly seeded capability, it marks the database as requiring a v0.4.0
reader. The table schema remains at version 1. v0.3.x refuses to open that file. To roll back, open the SQLite
backup you made before upgrading. A writable database also gets a record
lookup index. Glade refreshes the project schema and carries forward locally
seeded data and capabilities. To verify an existing store, run `glade db inspect --project .`
and repeat a familiar `glade db query`. Pass the same `--env` or `--db` you used
before.

After upgrading to v0.4.1, the first save of a project-bound store, and any
save of local Tooling API metadata or a permanently purged record, marks the
database as requiring the v0.4.1 reader, and v0.4.0 refuses to open it. Keep
a fresh SQLite backup before that upgrade if you need to return to v0.4.0.

If you use `AddCustomApps`, run `glade db inspect` on the writable database
with the original project configuration before increasing the count. Older
databases did not store that count. The first upgraded open records the
configured count and preserves any app or menu rows you deleted. Later
increases seed the newly configured slots.

Glade rebuilds the frontend, semantic, Apex test-runtime, and debugger caches
as it needs them. The first run can take longer. Keep the rest of `.glade`
because it can contain databases and saved test results.

Projects with an Apex source API version below 50.0 keep their declared
version in the manifest. Glade reports an advisory and uses 50.0 behavior
locally. Run the project tests and review any behavior differences if you
depend on an older source version.
