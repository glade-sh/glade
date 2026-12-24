---
description: Open a Visualforce page in your browser with glade dev vf, with its Apex controller running.
pageType: guide
canonicalTask: /guide/workflows/visualforce-preview
---

# Preview Visualforce

From your project folder:

```bash
glade dev vf --open
```

It opens your first page in the browser, already signed in. Open other pages at `/apex/YourPage` in the same browser. Each page's Apex controller runs on your computer.

Browsers send a sign-in cookie to every port on 127.0.0.1, so while a preview runs, do not open a local server that you do not trust in the same browser.

In the [sample](/get-started#no-project-handy) it prints (link shortened):

```text
Visualforce dev server: http://127.0.0.1:8080
Pages: 1 available
  /apex/CaseStatus
Watching .../case-status for .page, .component, .cls, aura, lwc, and static resource changes.
Sign-in link       http://127.0.0.1:8080/glade/open/.../apex/CaseStatus
Owner credentials  .../.glade-listener-auth/listener-323785394.json
```

Click **Create case** on the page and it shows `Saved with status New.` Press Ctrl-C to stop.

## Good to know {#notes}

- The server watches pages, components, Apex, Aura, LWC and static resources, so edits show up as you work.
- Pages run as the built-in local user.
- The data is local. To preview against saved records, see [Work with local data](/guide/workflows/local-data).
- Layout, timing and PDF output can differ from Salesforce. Check the final result in an org. [Visualforce support](/reference/visualforce-support) lists each component.
