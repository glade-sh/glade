---
description: Preview a Lightning Web Component in your browser with glade dev lwc. Needs Node.js.
pageType: guide
canonicalTask: /guide/workflows/lwc-preview
---

# Preview LWC

You need Node.js 22 or 24. From your project folder:

```bash
glade dev lwc --open
```

Pick a component. Click through it, change its properties, and edit the code. Saved changes show up as you work.

Do not see your component? Set `isExposed` to `true` in its `.js-meta.xml` file.

This is a preview, not Lightning Experience. Check the final result in an org.

## Try the sample {#sample}

The [sample](/get-started#no-project-handy) has a `caseStatus` component. In the `case-status` folder, `glade dev lwc` prints (link shortened):

```text
LWC dev shell: http://127.0.0.1:8080
Routes: 1 available
  /lwc/preview/component/c/caseStatus
Watching .../case-status for lwc, flexipage, tab, Visualforce, Apex, and static resource changes.
Sign-in link       http://127.0.0.1:8080/glade/open/.../lwc
Owner credentials  .../.glade-listener-auth/listener-1152054755.json
```

The **Sign-in link** opens the preview already signed in; it works once. `--open` does that for you. Select `caseStatus`, click **Create case**, and it shows `Saved with status New.` Press Ctrl-C to stop.

Browsers send a sign-in cookie to every port on 127.0.0.1, so while a preview runs, do not open a local server that you do not trust in the same browser.

## Components that need records {#records}

Record pages, `getRecord` and the record picker read your local data. `data/records.json` below is your own file, not part of the sample; see [the file format](/guide/workflows/local-data#seed):

```bash
glade db seed --db .glade/local.sqlite data/records.json
glade dev lwc --db .glade/local.sqlite --open
```

## If it does not start {#toolchain}

Without Node.js, `glade dev lwc` starts but shows no previews. The terminal says `LWC previews cannot compile: Node.js not found`, and the browser says `LWC preview needs Node.js`. Check that `node --version` shows 22 or 24. Set `GLADE_NODE` to the full path of `node` if Glade cannot find it.

`glade toolchain status` should report the LWC toolchain as `ok`. A release install includes it; if it is missing, reinstall. It says `ok` even when Node.js is missing.

Record pages, app pages, Flow screens, actions and saved contexts are in [LWC preview options](/guide/lwc-local-shell). [LWC support](/reference/lwc-support) lists API versions and modules.
