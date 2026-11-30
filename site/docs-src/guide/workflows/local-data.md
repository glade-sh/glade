---
pageType: guide
canonicalTask: /guide/workflows/local-data
---

# Work with local data

Use a local org when tests, previews, or scripts need records without a
scratch org. Keep Salesforce as the validation gate for live org services.

This recipe seeds one record into one database. It then reads that record from
the command line, from the local REST API, and from the browser record manager.

## Before you start

Run from the root of the sample project from the
[Quickstart](/guide/quickstart#sample-project), `glade-sample/workspaces/default`.
Any Salesforce DX project works the same way.

Three things take part. Keep them apart:

| Concept | What it is | In this recipe |
| --- | --- | --- |
| Project files | Source, `glade.yml`, and fixtures you commit | `data/file-rows.json` |
| Named local org | A saved alias with a database path and port | `refinement-local` |
| Database file | The SQLite file that holds the records | `.glade/orgs/refinement-local.sqlite` |

`glade org create` picks the database path. Every command below passes that
same path with `--db`, so nothing reads or writes another database.

## 1. Write the fixture

Create `data/file-rows.json` with one Account:

```json
{
  "version": "glade.storage.v1",
  "objects": [
    {
      "name": "Account",
      "records": [
        {
          "id": "001000000000001",
          "fields": {
            "Name": { "kind": "string", "string": "Refine 01" },
            "AccountNumber": { "kind": "string", "string": "F-100" }
          }
        }
      ]
    }
  ]
}
```

To build a fixture from existing data, run `glade db export --db <path>`.

## 2. Create the local org

```bash
glade org create refinement-local --project .
```

Expected: the command prints `created org refinement-local`, the config
`.glade/orgs/refinement-local/org.json`, the database
`.glade/orgs/refinement-local.sqlite`, and the address
`http://127.0.0.1:17911`.

## 3. Seed and query

```bash
glade db seed --project . --db .glade/orgs/refinement-local.sqlite data/file-rows.json
glade db query --project . --db .glade/orgs/refinement-local.sqlite --json "SELECT Id, Name, AccountNumber FROM Account"
```

Expected: the seed prints the database counts. The query returns one record:

```json
"records": [
  { "AccountNumber": "F-100", "Id": "001000000000001", "Name": "Refine 01" }
]
```

## 4. Query through the local org

Start the org. It keeps running in this terminal:

```bash
glade org start refinement-local --project .
```

In a second terminal, run the query against its REST address. The header is
required for requests that do not come from a browser:

```bash
curl -H 'X-Glade-Client: 1' "http://127.0.0.1:17911/services/data/v65.0/query?q=SELECT+Id,Name,AccountNumber+FROM+Account"
```

Expected: `"totalSize":1` and the record `Refine 01`. Stop the org with `Ctrl-C`
in its terminal when you finish.

To query with the `sf` CLI, see [Use Glade as an sf target](/guide/glade-orgs).

## 5. Open the record

```bash
glade db ui --project . --db .glade/orgs/refinement-local.sqlite
```

On the first browser open, select **Continue** on the **Open local preview**
confirmation. Choose **Account** in the object list. It shows one record,
`Refine 01`, with account number `F-100`. The page can browse, create, edit,
delete, and undelete rows. Stop the server with `Ctrl-C`.

## Other recipes

**Project environment.** Without `--db`, project commands use the `dev`
environment at `.glade/envs/dev.sqlite`. Use `--env <name>` for another
project-local database. This is a separate file from the org database above.

```bash
glade db seed --project . --env refinement-review data/file-rows.json
glade db inspect --project . --env refinement-review
```

**Data board.** Open inspect, query, seed, reset, and export in one terminal
surface. In VS Code, use `Glade: Open Data TUI`.

```bash
glade db --ui --project .
```

**Org import.** The local org and your Salesforce org share no memory. Rows in
`refinement-local` never reach Salesforce. Rows in Salesforce reach it only when
you run `glade db import sf`. That command contacts the Salesforce org you name
through `sf`. Use an explicitly authorized org and a small data slice:

```bash
glade db import sf --target-org devhub --project . --object Account --fields Id,Name --limit 25 --json
```

## Common wrong turn

Do not use local data as proof of live auth, hosted sharing, external services,
or production data behavior. It is a deterministic local model.

Do not point a project at another project's SQLite file. Glade stores project
schema metadata in the database and rejects mismatches before local runtime
commands load the wrong object or field shape.

## Deeper reference

- [Local org and data](/guide/modules#local-org-and-data)
- [Use Glade as an sf target](/guide/glade-orgs)
- [Local API routes](/reference/local-api-routes)
