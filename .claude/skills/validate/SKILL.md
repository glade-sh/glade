---
name: validate
description: Choose and run the smallest Glade validation that covers the changed surface.
---

# Validate a change

1. Find the changed surface in [AI_SETUP.md](../../../docs/AI_SETUP.md#validation-by-surface).
   Read its prerequisites and the matching package scripts or CI job.
2. Reuse the installed toolchain and lockfile-matched dependencies. Install
   missing prerequisites only for the selected check. Build a CLI only when the
   check needs one, and use task-owned scratch for temporary builds and outputs.
3. Run focused tests while iterating. Once the tree is ready for review, run
   the applicable checks from the guide and `pr-ready`. Reuse results for the
   same tree, inputs and toolchain.
4. Follow [the component and train workflow](../../../docs/WORKFLOW.md#312-integration-trains-and-component-branches)
   for CI. Use the full local release gates for release, or when the task calls
   for those specific suites. Report which checks ran, which skipped, and which
   failed. Confirm that required tests actually executed.
