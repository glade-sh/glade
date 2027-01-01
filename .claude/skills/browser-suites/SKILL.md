---
name: browser-suites
description: Validate Glade LWC browser runtime, shell, L08 or Visualforce conformance when the changed behavior requires a browser.
---

# Browser suites

Use the setup and focused commands in
[AI_SETUP.md](../../../docs/AI_SETUP.md#browser-suites).

- Pick the routes reached by the change. The LWC runtime Go wrapper runs the
  npm browser suite. Run it once through either entry point for the same tree.
- Reuse lockfile-matched tooling and the matching Playwright Chromium. Install
  only missing dependencies or browsers needed by the selected suite.
- Keep screenshots and traces for the failure you are investigating. Stop
  servers started by this run and remove disposable output after verification.
- Confirm that the named tests executed and report any skips or missing
  prerequisites. A skipped browser test leaves browser behavior unverified.
