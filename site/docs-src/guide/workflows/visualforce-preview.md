---
pageType: guide
canonicalTask: /guide/workflows/visualforce-preview
---

# Preview Visualforce locally

Use the local server for Visualforce controller and page preview work. The local
server gives useful `/apex/<PageName>` previews. It does not promise exact
hosted Visualforce behavior.

## Before you start

Run from the project root. The sample project from the
[Quickstart](/guide/quickstart#sample-project) has no Visualforce page. Add one
that reuses its `RefinementService` and `FileRow` classes.

Pick a fixed port for manual browser work or an ephemeral address with a ready
file for scripts.

## Preview one page

Create `force-app/main/default/classes/FileRowPageController.cls`:

```apex
public class FileRowPageController {
  public String label { get; private set; }

  public FileRowPageController() {
    Account row = RefinementService.createFileRow('Refine 01', 'F-100');
    label = FileRow.label(row);
  }
}
```

Create `force-app/main/default/pages/FileRowPage.page`:

```html
<apex:page controller="FileRowPageController">
  <apex:pageBlock title="Refinement queue">
    <p>{!label}</p>
  </apex:pageBlock>
</apex:page>
```

Create `FileRowPage.page-meta.xml` in the same folder:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata">
  <apiVersion>67.0</apiVersion>
  <label>FileRowPage</label>
</ApexPage>
```

Rendering HTML needs an execution user. Name one with
`GLADE_VISUALFORCE_HTML_USER_ID`. Without it, `/apex` routes return
`Visualforce HTML execution user is not configured`. The local database ships
a system user. Look up its ID:

```bash
glade db query --project . --json "SELECT Id, Username FROM User WHERE Username = 'system@example.invalid'"
```

Expected: `Id` is `005000000000aBLAAY`. Start the server with that ID:

```bash
GLADE_VISUALFORCE_HTML_USER_ID=005000000000aBLAAY glade dev vf --project . --port 8080
```

Expected output:

```text
Visualforce dev server: http://127.0.0.1:8080
Pages: 1 available
  /apex/FileRowPage
```

Open `http://127.0.0.1:8080/apex/FileRowPage`. On the first browser open,
select **Continue** on the **Open local preview** confirmation. The page shows
the heading `Refinement queue` and the text `Refine 01 #F-100`. Stop the server with
`Ctrl-C`.

## More ways to start

Start on an available local port and write readiness data:

```bash
glade dev vf --project . --addr 127.0.0.1:0 --ready-file /tmp/glade-vf-ready.json
```

Check the local support endpoint on a running server:

```bash
curl -H 'X-Glade-Client: 1' http://127.0.0.1:8080/services/data/v65.0/glade/visualforce/support
```

## Expected output

Glade prints the bind address and serves `/apex/<PageName>` routes. The support
endpoint returns local Visualforce capability data for the running server.

## Common wrong turn

Do not treat local preview as exact hosted chrome, lifecycle timing, remoting,
PDF output, or every component edge. Use Salesforce for final hosted
Visualforce checks.

## Deeper reference

- [Visualforce preview](/guide/modules#visualforce-preview)
- [Visualforce support matrix](/reference/visualforce-support)
- [LWC preview](/guide/modules#lwc-preview)
- [What Glade runs locally](/guide/support-map)
