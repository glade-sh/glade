---
pageType: guide
canonicalTask: /guide/workflows/lwc-preview
---

# Preview LWC locally

Use the local shell for LWC routes, page targets, named contexts, and record
data. The local shell gives useful local preview routes. It does not replace
hosted Lightning Experience.

## Before you start

Packaged releases include the local toolchain. Run from the project root so Glade can find
source, `glade.lwc.json`, schema, labels, static resources, and local data.

Verify the bundled LWC toolchain:

```bash
glade toolchain status
```

Expected: the installed toolchain is available. A release user does not need
a Glade source checkout. If it is missing, repair the packaged installation;
source-copy installation belongs to the source-development workflow.

## Preview one component

The sample project from the [Examples guide](/guide/examples#refinement-service) has
no LWC. Add one. Create `force-app/main/default/lwc/fileRowCard/fileRowCard.html`:

```html
<template>
  <p class="label">File row: {label}</p>
</template>
```

Create `fileRowCard.js` in the same folder:

```js
import { LightningElement, api } from 'lwc';

export default class FileRowCard extends LightningElement {
  @api label = 'Refine 01';
}
```

Create `fileRowCard.js-meta.xml` in the same folder:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
  <apiVersion>67.0</apiVersion>
  <isExposed>true</isExposed>
  <targets>
    <target>lightning__AppPage</target>
  </targets>
</LightningComponentBundle>
```

Start the Workbench Console from the project root:

```bash
glade dev lwc --project . --open
```

Expected output, with your own port:

```text
LWC dev shell: http://127.0.0.1:<port>
Routes: 1 available
  /lwc/preview/component/c/fileRowCard
```

Sign in with the [owner credentials](/guide/local-api-server#owner-credentials).
Without `--open`, open the printed URL yourself. Go to
`/lwc/preview/component/c/fileRowCard`. The preview shows `File row: Refine 01`.
Stop the server with `Ctrl-C`.

The component needs no local data. The server also watches LWC, Apex, and
static resource files for changes.

## Use your own project

Everything below names things in your project, not in the sample. Replace the
context name, object, record ID, and page with values that exist in your project.

Use a seeded local database when record-page LWCs, LDS, Apex, or builder record
search need persisted rows. The database file and fixture path are yours; this page uses
`.glade/refinement-local.sqlite` and `data/file-rows.json`. See
[Work with local data](/guide/workflows/local-data) for the format:

```bash
glade db seed --db .glade/refinement-local.sqlite --project . data/file-rows.json
glade dev lwc --project . --db .glade/refinement-local.sqlite --open
```

Open a context you defined in `glade.lwc.json`:

```bash
glade dev lwc --project . --context accountRecord --open
```

Open an explicit record page target:

```bash
glade dev lwc --project . --target record-page --object Account --record 001000000000001 --page Account_Record_Page --open
```

## Try a local Account feed

From a Glade source checkout, start the sample record page with its seeded Account:

```bash
glade dev lwc --project testdata/local-tests/chatter-record-feed --context chatterRecord --port 8080 --open
```

After the local preview confirmation, open
`/lwc/preview/record/Account/001000000000001AAA?page=Account_Chatter`.
Enter a plain-text message and choose **Post**. Refresh the page to see the
same saved feed item. The sample uses Apex `ConnectApi.ChatterFeeds` for
both calls.

To keep demo data across server restarts, seed a local SQLite database and
start the shell with that database:

```bash
glade db seed --project testdata/local-tests/chatter-record-feed --db .glade/chatter-demo.sqlite testdata/local-tests/chatter-record-feed/data/accounts.json
glade dev lwc --project testdata/local-tests/chatter-record-feed --db .glade/chatter-demo.sqlite --context chatterRecord --port 8080 --open
```

## API versions

Explicit LWC bundle API versions must be whole versions from 59.0 through 68.0.
Unversioned bundles use compiler default 68.0; module availability follows the
effective bundle version. The supported window is Apex 62.0-68.0, LWC and Visualforce 59.0-67.0.
The compiler also accepts 68.0, which is outside the LWC preview window.
Source, bundle, and HTTP endpoint versions are independent; do not
upgrade metadata merely to hide an unsupported-version result.

## What the console shows

Glade prints a local URL and opens the Workbench Console when `--open` is set.
Component Lab filters exposed LWCs, reads target metadata and `@api`
properties, edits page context and preview properties, and switches form
factors. Page Workbench groups discovered routes. The debug dock records
Console, Apex, LDS Cache, Network, Events, Issues, and recent save or rebuild
runs. Builder record pages search the active local database, while app and home page
contexts stay record-free. Startup prints at most eight routes; use a ready file
or `/lightning/local/context.json` for the complete list.

## Common wrong turn

Do not use the local shell as final proof for Lightning Experience chrome,
hosted permission behavior, every base component edge, Flow Builder behavior, or
live streaming. Salesforce remains the gate for hosted behavior.

## Deeper reference

- [LWC preview](/guide/modules#lwc-preview)
- [LWC support matrix](/reference/lwc-support)
- [Local org and data](/guide/modules#local-org-and-data)
- [Local LWC shell details](/guide/lwc-local-shell), with the full context and route catalog
