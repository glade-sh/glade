---
description: Create a local org database, load records and use it in tests and previews.
pageType: guide
canonicalTask: /guide/workflows/local-data
---

# Work with local data

Tests, previews and scripts can use records on your computer, with no scratch org. The data is a SQLite file in your project. Records here never reach Salesforce, and Salesforce records arrive only when you [import them](#import-from-salesforce). It does not show how live auth, sharing, external services or production data behave.

## Seed and query {#seed}

The examples use the [sample](/get-started#no-project-handy). Save this as `data/cases.json`:

```json
{
  "version": "glade.storage.v1",
  "objects": [
    {
      "name": "Case",
      "records": [
        { "id": "500000000000001", "fields": { "Status": { "kind": "string", "string": "New" } } }
      ]
    }
  ]
}
```

```bash
glade db seed data/cases.json
glade db query --json "SELECT Id, Status FROM Case"
```

`db seed` prints the object counts, including `Case: 1`. The query returns:

```json
"records": [
  {
    "Id": "500000000000001",
    "Status": "New"
  }
]
```

## Change, reset and export {#environments}

Without flags, commands use the `dev` environment, `.glade/envs/dev.sqlite`. `--env <name>` uses a separate database, created on first use.

| To | Run |
| --- | --- |
| Count records | `glade db inspect` |
| Use another data set | add `--env review` |
| Clear it (the file stays) | `glade db reset` |
| Save it as a seed file | `glade db export > data/cases.json` |
| Load that file again | `glade db seed data/cases.json` |
| Print the seed command before you run it | `glade db seed --wizard data/cases.json` |

`--db <path>` names a database file directly. Do not point a project at another project's database: Glade records the project's schema in it and stops when the shapes do not match. `glade db --ui` opens a terminal board for inspect, query, seed, reset and export.

`glade exec` keeps its changes only with `--project . --db <path>`; see [anonymous Apex](/guide/playground).

## Edit records in a browser {#browser}

```bash
glade db ui
```

It opens `/db`, already signed in (it also prints a one-time **Sign-in link**). Pick an object, then create, edit, delete or undelete rows. Press Ctrl-C to stop. For scripts, use `--no-open` with `--ready-file <path>`.

Browsers send a sign-in cookie to every port on 127.0.0.1, so while the data browser runs, do not open a local server that you do not trust in the same browser.

## In VS Code {#select-environment}

The Glade view has Data Environments and Data Browser. The Command Palette commands `Glade: Create`, `Switch`, `Clone`, `Reset`, `Export` and `Delete Local Data Environment` manage them; cloning copies the local file and never contacts Salesforce. `Glade: Open Data TUI` opens the board.

![VS Code showing Glade local data environments](/help/screenshots/local-data-environments-01-sidebar.png)

## A local org for other tools {#local-org}

A *local org* is a named database with a fixed local address, so that the `sf` CLI and REST clients can talk to it: see [Use with the `sf` CLI](/guide/glade-orgs) and the [local API server](/guide/local-api-server).

## Import from Salesforce {#import-from-salesforce}

This contacts the org you name, through `sf`. Use one you are allowed to read, and take a small slice:

```bash
glade db import sf --target-org devhub --object Account --fields Id,Name --limit 25 --json
glade db import sf --target-org devhub --list-objects --category custom --json
```

Without `--target-org`, the `sf` default org is used. Imports by `--object` default to 25 rows; use `--query` for your own SOQL.
