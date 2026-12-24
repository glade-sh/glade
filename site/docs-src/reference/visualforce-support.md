---
description: Which Visualforce components, API versions and controller features work in the local preview.
pageType: reference
canonicalTask: /guide/workflows/visualforce-preview
---

# Visualforce support

Which Visualforce components and controller features work in the
[preview](/guide/workflows/visualforce-preview), and where they stop.

Glade supports Visualforce API 50.0-68.0. Page versions outside that window
are unsupported. A supported version does not mean a full copy of Salesforce.

Glade serves Visualforce previews for local development.
It does not promise Salesforce chrome, exact lifecycle timing, or byte-for-byte PDF output.
Use Salesforce for hosted rendering proof.

## See what your version supports {#inspect-the-running-implementation}

<!--@include: ../../../docs/LOCAL_TESTING.md#run-visualforce-pages-locally-->

### Read the response

The response is `{"components": [...]}`. Each entry has `name` and `status`,
and `reason` when the status is not `supported`. Status is `supported`,
`partial`, or `unsupported`. Trimmed output from this source build:

```json
{
  "components": [
    { "name": "panelGrid", "status": "supported" },
    {
      "name": "actionFunction",
      "status": "partial",
      "reason": "partial: missing full AJAX/action lifecycle parity, status timing, timeout/focus handling, parameter ordering, and partial-processing edge cases"
    },
    {
      "name": "analytics:reportChart",
      "status": "unsupported",
      "reason": "requires live Analytics chart service"
    }
  ]
}
```

This build lists 155 components: 5 `supported`, 66 `partial`, and 84
`unsupported`. Counts change between builds, so read the endpoint on the binary
you run. `reason` names the gap for a `partial` component. For an `unsupported` one it
names what is missing, such as a live service.

The local support JSON is an implementation inventory. It is not a Salesforce
rendering comparison. Record the binary version and the tested page when
reporting a mismatch.

## Run a preview as another user {#execution-user}

Pages render as the built-in local user. To use another local user, set
`GLADE_VISUALFORCE_HTML_USER_ID` to its ID before `glade dev vf`. A public
demo and `glade server` do not get the built-in user: without the variable,
`/apex` routes there return `Visualforce HTML execution user is not configured`.

```bash
glade db query --json "SELECT Id, Username FROM User"
```

## Open a preview from a script or another device {#scripts}

`glade dev vf --addr 127.0.0.1:0 --ready-file <path>` picks a free port and
writes where it is listening. The listener's
[owner credentials](/guide/local-api-server#owner-credentials) sign in scripts
and browsers that do not use the one-time link.

## Detailed source

[What works](/what-works) · [Preview Visualforce](/guide/workflows/visualforce-preview)
