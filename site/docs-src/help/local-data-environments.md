---
pageType: guide
canonicalTask: /guide/workflows/local-data
---

# Work with local data environments

<div class="docs-intro">
  <p class="docs-intro-eyebrow">Task guide</p>
  <p>Create, switch, seed, inspect, reset, and export local SQLite-backed Glade environments, in the editor or the terminal.</p>
  <ul>
    <li>Use a named environment for the local DB.</li>
    <li>Open a browser record manager for create, edit, delete, and undelete.</li>
    <li>Clone an environment for a branch.</li>
    <li>Seed and inspect local data.</li>
  </ul>
</div>

For the main task path, use [the guide](/guide/workflows/local-data). This walkthrough keeps the
illustrated steps and recovery details for this interface.

## Before you start

- Glade is initialized in a Salesforce DX project.
- The [bundled Glade extension](/guide/editor) is installed for the editor steps; other extensions and themes can remain.
- These environments are local SQLite files. They do not copy Salesforce org data unless you import or seed data yourself.

The screenshots use a clean VS Code profile with Glade, Catppuccin Mocha,
and the Salesforce Apex extension, with unrelated extensions omitted for
capture. That records the illustrated environment; your normal profile and
theme can be used for this task.

## Steps

### 1. Inspect the active environment in VS Code {#select-environment}

Open the Glade side view. Use Data Environments and Data Browser to see the
active DB.

Run these from the Command Palette to manage environments: `Glade: Create Local Data Environment`, `Glade: Switch Local Data Environment`, `Glade: Clone Local Data Environment`, `Glade: Reset Local Data Environment`, `Glade: Export Local Data Environment` and `Glade: Delete Local Data Environment`.

![VS Code showing Glade local data environments](/help/screenshots/local-data-environments-01-sidebar.png)

### 2. Seed and inspect from a terminal

```bash
glade doctor --project .
glade db seed --project . <seed-file>
glade db inspect --project .
```

Expected: `doctor` shows the project local data environment, and `db inspect` reports local rows in the default project DB.

Use a named environment when you want a separate project DB:

```bash
glade db seed --project . --env qa <seed-file>
glade db inspect --project . --env qa
```

![Terminal showing local data seed and inspect output](/help/screenshots/local-data-environments-02-terminal.png)

The terminal equivalents, for an environment named `qa`:

| Action | Command |
| --- | --- |
| Create | Any `--env qa` command creates `.glade/envs/qa.sqlite` on first use, for example `glade db inspect --project . --env qa` |
| Switch | Add `--env qa` to each command. Without it, commands use `dev` |
| Reset | `glade db reset --project . --env qa` clears its data. The file stays |
| Export | `glade db export --project . --env qa > data/file-rows.json` |
| Re-seed | `glade db seed --project . --env qa data/file-rows.json` |

An export is a seed file. After `reset`, `db inspect` shows `Account: 0`; after seeding the export back, it shows `Account: 1`.

### 3. Open the browser record manager

```bash
glade db ui --project .
```

Expected: Glade opens `/db` for the default project DB. Use the object rail
to pick an object, then use Create, Save, Delete, and Undelete from the record
table and drawer.

Use a named project DB when you need a separate data set:

```bash
glade db ui --project . --env qa
```

For automation or smoke tests, avoid opening a browser and wait on a ready file:

```bash
glade db ui --project . --addr 127.0.0.1:0 --no-open --ready-file /tmp/glade-db-ui-ready.json
```

## Common wrong turn

Do not reuse a SQLite file from another project. Glade binds local DBs to the
project schema and stops early when the object or field shape does not match.

`Glade: Clone Local Data Environment` copies local SQLite state. It does not contact Salesforce or refresh data from an org.

## Next

- [Run changed tests before a PR](/help/changed-tests-before-pr)
- [VS Code Extension, LSP, and DAP](/guide/editor)
