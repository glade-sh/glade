---
name: integration-train
description: Assemble an authorized Glade integration train from approved component branches and verify its hosted gate.
disable-model-invocation: true
---

# Integration train

Follow [WORKFLOW.md section 3.12](../../../docs/WORKFLOW.md#312-integration-trains-and-component-branches).
Use the branch, push, pull request and merge permissions specified for
the task.

1. Verify each component's review and `Required CI` on its current PR head.
2. Start a `train/*` branch from `origin/main`. Merge the approved component
   heads in dependency order. Leave their branches untouched. Record any
   non-trivial conflict resolutions in the train PR.
3. The train PR triggers one full `Required CI` run automatically.
   Verify the result on its current head and review the merge resolutions.
4. Reuse applicable evidence for the same product tree. A new head needs a
   fresh CI result and review of the changes. Preserve component evidence.
5. Merge only with authorization, successful CI and an approving resolution
   review. Follow the workflow's artifact and worktree closeout for resources
   created by the task.
