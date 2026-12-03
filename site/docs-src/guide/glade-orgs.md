---
pageType: guide
canonicalTask: /guide/glade-orgs
---

# Use Glade as an sf target

`glade org` creates a local Salesforce-style target for tools that speak to
`sf`. It is a local Glade server and SQLite database. It is not a real scratch
org, and Salesforce remains the validation gate.

## Before you start

Use a Salesforce DX project for source and schema. The examples use the
bundled sample from the [Quickstart](/guide/quickstart#sample-project); run them
from `glade-sample/workspaces/default`. Install the Salesforce CLI only for the
sf integration steps. Choose a new local org name. Creating a local org does not
provision a Salesforce org.

## Create a local org

Create a local org from the project root:

```bash
glade org create refinement-local
```

The database holds local SObject rows. The project supplies Apex, schema, and
metadata shape. By default, Glade writes the database to
`.glade/orgs/refinement-local.sqlite` and picks the next loopback address starting
at `127.0.0.1:17911`.

Pass `--project` when creating the target from outside the project root:

```bash
glade org create refinement-local --project /path/to/apex-project
```

Use `--db` or `--addr` only when you want to pin the database path or local
server address:

```bash
glade org create refinement-local --db .glade/orgs/refinement-local.sqlite --addr 127.0.0.1:17911
```

## Seed and start the local org

Seed the local org's own database with the `data/file-rows.json` fixture from
[Run local Salesforce API routes](/guide/local-api-server#seed-serve-request):

```bash
glade db seed --db .glade/orgs/refinement-local.sqlite --project . data/file-rows.json
```

Start the local server from the saved local org. It runs in the foreground, so keep
it in its own terminal:

```bash
glade org start refinement-local --project .
```

In another terminal, check it and read the seeded row without `sf`:

```bash
glade org status refinement-local --project .
glade db query --db .glade/orgs/refinement-local.sqlite --project . --json "SELECT Name FROM Account"
```

The first command prints `refinement-local  running`. The local org uses Glade's
local Salesforce API routes. Keep it on loopback unless an authenticating
reverse proxy stands in front of it.

## Register it with sf

Write the local org into an `sf` config directory:

```bash
glade org auth refinement-local --project .
```

Use a temporary config when testing scripts. The local org must already exist and
be running. Run auth and the `sf` commands that need the alias in one subshell:

```bash
(
  export SF_CONFIG_DIR="$(mktemp -d)"
  glade org auth refinement-local --project .
  sf data query -o refinement-local -q "SELECT Id, Name, AccountNumber FROM Account"
)
```

A prefix such as `SF_CONFIG_DIR=... glade org auth` applies to that one command
only, so a later `sf` command would not see the alias. The subshell restores
your shell's configuration when it exits. The temporary directory stays on disk
until you delete it.

`glade org list`, `status`, `start`, and `auth` read the saved local org from the
project's `.glade/orgs` directory. Run them from the project root or pass
`--project <root>`.

`glade org auth` runs `sf org login access-token` against the local URL with a
token from the local server. No Salesforce login is involved. `sf` needs the
token as `<org-id>!<token>`, so Glade adds the org ID. `glade org token` prints
the bare token, which `curl` accepts as a bearer token. The local server also
accepts the prefixed form.

`glade org start` enrolls a loopback listener for the project and alias.
`glade org status`, `auth`, and `token` use that enrollment while the listener
is running. Glade keeps the enrollment in owner-only files and checks the
listener's TLS certificate before sending the capability. Salesforce CLI
receives an issued access token and uses the enrolled local API URL.

For an enrolled org, `glade org auth --print` prints a Glade command that
resolves the running listener when you execute it. A manually started org
prints a Salesforce CLI command that uses a token only if the instance URL
still matches.

To use `GLADE_SERVER_CAPABILITY` with a manually started local server, also
set `GLADE_SERVER_CAPABILITY_ADDR` when running org commands. Supply the
server's literal loopback IP and port, such as `127.0.0.1:17911` or
`[::1]:17911`. The saved org URL must match that HTTP origin. Capability
requests connect directly and decline redirects.

## Run sf data commands

Point `sf data` at the Glade alias:

```bash
sf data create record -o refinement-local -s Account -v "Name='Refine 02' AccountNumber='F-101'"
sf data query -o refinement-local -q "SELECT Id, Name FROM Account WHERE AccountNumber = 'F-101'"
```

Some installed `sf` versions use `-o`; some plugin commands still document
`-u`. Follow the target-org flag used by the installed command.

## Run sf apex

Run anonymous Apex against the local runtime. The sample ships `anonymous.apex`,
which calls `RefinementService.createFileRow`:

```bash
sf apex run -o refinement-local -f anonymous.apex
```

## Run manifest-based data imports

Manifest-based imports can target the same alias when their route needs stay
inside Glade's supported local API set. The sample has no import plan. Point
`-p` at your own `sf data import tree` plan file:

```bash
sf data import tree -p ./data/fileRowsImport.json -o refinement-local
```

The checked import fixture under `testdata/local-tests/glade-org-data-import`
covers ordered records, external-id references, and an ApexScript cleaner.

## Supported locally

- REST query and SObject create, read, update, delete, and external-id upsert.
- Tooling executeAnonymous for supported Apex runtime paths.
- SOAP Apex executeAnonymous for `sf apex run`.
- Partner SOAP describe and upsert routes used by local data import tools.
- Bulk API v1 CSV insert and upsert baseline when the local route set includes it.
- SQLite-backed local data that can be queried with `glade db query`.

## Not supported locally

- A local org is not a Salesforce scratch org.
- It does not deploy, retrieve, package, or provision Salesforce metadata.
- It does not provide full OAuth, hosted services, Streaming, Pub/Sub, GraphQL,
  or exact production governor accounting.
- It does not replace a final run in Salesforce before release.
