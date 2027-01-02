---
name: release-cut
description: Qualify an authorized Glade release candidate, verify hosted approvals and follow the tag and publication workflow.
disable-model-invocation: true
---

# Release cut

Follow [WORKFLOW.md section 3.11](../../../docs/WORKFLOW.md#311-release),
the [release policy](../../../docs/RELEASE_POLICY.md#release-gate) and the
[distribution workflow](../../../docs/DISTRIBUTION_WORKFLOW.md).
Use the release permissions specified for the task. Tag and publish only
with authorization.

1. Identify the product candidate and the corresponding Tools commit. Apply
   the [ABI rules](../../../docs/WORKFLOW.md#4-change-classes) once in the
   release PR. Record measured performance, real-project qualification,
   known issues and local checks required by the release policy. Reuse
   applicable results for the exact tree.
2. After merge, use the read-only preflight on the approved product and Tools
   commits. Keep its output with the release evidence.

       bash scripts/release-preflight.sh "$GLADE_SHA" "$TOOLS_SHA"

   Preflight verifies the candidate's `Required CI` authority and the
   trusted `Salesforce Correctness` approval for the bound Tools commit.
   The release policy defines the limited tree-attestation alternative to
   main-push CI. Check the separate Browser, Race and Security operator
   results for the same candidate.
3. When authorized, tag the approved product commit with the matching
   `Glade-Tools-SHA` trailer and follow the distribution workflow. Verify
   the published release and install and run `glade doctor` as documented.
4. Keep the required release evidence and current and rollback packages.
   Remove this task's temporary build, database and validation scratch.
