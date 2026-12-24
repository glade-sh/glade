---
description: Point the Salesforce sf CLI at a local Glade org to import data and call its REST routes.
pageType: guide
canonicalTask: /guide/glade-orgs
---

# Use with the `sf` CLI

`glade org` makes a local Salesforce-style target for tools that talk to `sf`: a local Glade server and a SQLite database. It is not a scratch org and contacts no Salesforce org. You need the Salesforce CLI for the `sf` steps.

## Create, seed and start {#create}

From your project folder (or add `--project <path>`):

```bash
glade org create refinement-local
```

```text
created org refinement-local
Config    .glade/orgs/refinement-local/org.json
Database  .glade/orgs/refinement-local.sqlite
Address   http://127.0.0.1:17911
```

The address is the next free loopback port from `17911`. `--db` and `--addr` pin the database path or address. To start with data, save `data/cases.json` from [Work with local data](/guide/workflows/local-data#seed) and seed the org's own database. Then start the server, which stays in the foreground:

```bash
glade db seed --db .glade/orgs/refinement-local.sqlite data/cases.json
glade org start refinement-local
```

In another terminal, `glade org status refinement-local` prints `refinement-local  running`. Keep the org on loopback unless an authenticating reverse proxy is in front of it.

## Register it with `sf` {#register}

The local org must be running. To keep your real `sf` setup untouched, use a throwaway configuration and run everything that needs the alias in one subshell:

```bash
(
  export SF_CONFIG_DIR="$(mktemp -d)"
  glade org auth refinement-local
  sf data query -o refinement-local -q "SELECT Id, Status FROM Case"
)
```

A prefix such as `SF_CONFIG_DIR=... glade org auth` covers only that one command. The temporary directory stays until you delete it.

To keep the throwaway `sf` home for a whole terminal session (this also keeps the macOS Keychain out of it):

```bash
export GLADE_SF_HOME="$PWD/.glade/sf-home"
mkdir -p "$GLADE_SF_HOME"
export HOME="$GLADE_SF_HOME"
export SF_USE_GENERIC_UNIX_KEYCHAIN=true
export SFDX_USE_GENERIC_UNIX_KEYCHAIN=true
export SF_DISABLE_TELEMETRY=true
export SF_SKIP_NEW_VERSION_CHECK=true
glade org auth refinement-local
sf org list
```

`sf` reports `Successfully authorized`, and `sf org list` shows only the local target. If `sf` cannot find it, check that this same terminal still has `HOME` and the keychain setting.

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
records the enrolled instance URL. When you execute the command, it reads the
current enrollment and stops before contacting the listener or running `sf` if
the instance URL has changed. A manually started org
prints a Salesforce CLI command that uses a token only if the instance URL
still matches.

When `GLADE_SERVER_CAPABILITY` is set, org commands require enrollment with
`glade org start` before contacting the listener.

## Run `sf` commands {#run}

```bash
sf data create record -o refinement-local -s Case -v "Status='New'"
sf data query -o refinement-local -q "SELECT Id, Status FROM Case"
```

Some `sf` versions and plugins use `-u` in place of `-o`. To run anonymous Apex, put it in a file, here `anonymous.apex` with `CaseService.createCase('New');`:

```bash
sf apex run -o refinement-local -f anonymous.apex
```

## Import data {#import}

Save a plan and its data file under `import/`. The plan lists the data files; `saveRefs` and `resolveRefs` let later files point at earlier records:

```json
[
  { "sobject": "Account", "saveRefs": true, "resolveRefs": true, "files": ["rows.json"] }
]
```

```json
{
  "records": [
    { "attributes": { "type": "Account", "referenceId": "Row1" }, "Name": "Refine 01", "AccountNumber": "F-100" },
    { "attributes": { "type": "Account", "referenceId": "Row2" }, "Name": "Refine 02", "AccountNumber": "F-101" }
  ]
}
```

Name them `import/rows-plan.json` and `import/rows.json`, then run:

```bash
sf data import tree --plan import/rows-plan.json --target-org refinement-local
sf data query --query "SELECT Id, Name FROM Account" --target-org refinement-local
```

Manifest imports work when their routes are in the supported set below. The repository fixture `testdata/local-tests/glade-org-data-import` covers ordered records, external id references and an ApexScript cleaner.

## Stop and clean up {#stop-and-clean-up}

When you finish:

1. In the second terminal, run `exit` or close the window. That shell changed `HOME` and the `sf` settings, and `exit` discards them.
2. In the first terminal, press Ctrl-C to stop `glade org start`.
3. Remove the disposable `sf` home with `rm -rf .glade/sf-home`. It holds the local authorization.
4. To discard the local org and its data, delete `.glade/orgs/refinement-local.sqlite` and the `.glade/orgs/refinement-local` folder. Keep them if you want the rows next time.

Your normal Salesforce CLI home was never changed, so nothing else needs undoing.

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
