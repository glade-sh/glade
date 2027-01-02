---
name: capture-conformance
description: Find or capture native evidence for a Salesforce-observable change in Glade and encode it as a conformance test.
---

# Capture and conformance

Salesforce behavior comes from captured rows. Rows come before code.
For Glade-only behavior, follow [WORKFLOW.md section 3.3](../../../docs/WORKFLOW.md#33-evidence-behavior-changes-only)
for the local contract and regression test.

## 1. Find existing rows first

    git grep -n "<type or method>" -- 'internal/*/testdata/**/org.tsv'

A row already in the tree backs a fix when its route and API match your test.
Do not capture again what is already captured.

## 2. Write the case table

Directory: `internal/<pkg>/testdata/<family>/`. `<pkg>` is the package whose
test reads it: `apextest` (under `testdata/conformance/`) for runtime behavior,
`sema` for compile-time diagnostics, `visualforce`, `lwc`, `dml` for theirs.
Name `<family>` for the behavior, never for a ticket or review round.

`cases.tsv`: one row per case with `id`, `api`, `route`, the source, and the
expected result once captured.

For every rule you intend to implement, write three rows:

- one that accepts;
- one that rejects, with the exception type and message expected;
- one at the boundary.

Use the current and floor APIs specified in
[WORKFLOW.md section 3.3](../../../docs/WORKFLOW.md#33-evidence-behavior-changes-only),
including additional versions when that section calls for them. Add each applicable route:
anonymous Apex, an `@IsTest` class, the test runner, the server, the
Visualforce or LWC host. Apex quirks get their own rows: default access
modifiers, case-insensitive names, each overload.

## 3. Capture

For the Python Salesforce capture driver, use the following command from
the repository root. Supply a task-owned private output directory outside
the checkout, the driver,
an importable Python case module (`case_module.py`), the authorized target,
and the API versions. Use the module to supply the driver with the cases
described in `cases.tsv`.

    bash .claude/skills/capture-conformance/capture-run.sh "$private_dir" "$driver" "$case_module" "$target" "${apis[@]}"

For ordered transactions, pass `--steps` in the driver position and a TSV
in the case module position. The columns are `action`, `actor`, `observations`,
and `source`. The runner processes the rows in file order at each API.
A `deploy` row names an SFDX project directory relative to the table.
Use `${api}` in the project and class metadata for the current version.
An `anonymous` row names an Apex file. Each successful request commits before
the next starts. The `owner` actor uses TARGET. Other actors use authenticated
targets from `SF_CAPTURE_<ACTOR>` environment variables, in the same org.

A step can emit `BIND|name|recordId` in its debug log for later anonymous
steps to reference as `${name}`. The private run retains those bindings.
List the expected `OBS|name|value` names, space-separated, in the `observations` column.
Each must occur once. The TSV export accepts only boolean or small unsigned
integer observations. See `internal/vm/testdata/conformance/committed_account_share/steps.tsv`.

Each API gets a private run directory containing the observed rows, the
driver's raw `ORG-RUN.txt`, and a sanitized `RUN-FACTS.txt`. Export the
reviewed rows and public facts in the format their consumer expects. To
combine runs for a prose `RUN-FACTS.txt`, pass each private driver's raw
`ORG-RUN.txt` to the writer with a separate `--from-run` option.

For saved-class and trigger captures, run the bundled deploy driver:

    bash .claude/skills/capture-conformance/capture.sh "$private_dir" "$case_module" "$target" "${apis[@]}"

The Python case module defines `stage(package, api)`. It writes Salesforce
source-format files below the supplied private package directory and returns
the name of one saved test class. Explicit ApexClass and ApexTrigger sidecars
supply component-specific versions. Sources without sidecars use the run API.
The driver checks deployed versions and namespace through Tooling queries
before running the test. It uses the target org's namespace. Set
`REQUIRE_NAMESPACE = True` in a module that requires namespaced callers.
Review the private test outcomes and deploy diagnostics before exporting rows.

Use only an org the ticket or maintainer authorized. Create a fresh scratch
org, deploy only synthetic metadata you wrote, run every case at every API,
then delete the org created for this capture and verify the deletion. Arrange
that cleanup when creating the org so it also runs if the capture fails.

No org access: stop and ask (WORKFLOW.md section 5, item 1). Do not write code
from inference.

Two observations of the same input differ: keep both rows and assert only what
both share. Rows conflict: add a probe that isolates the one variable, capture
it at both APIs with repeats, and let the new rows decide. Never edit a
captured row; add a superseding row and cite both.

## 4. Write the outputs

- `org.tsv`: one row per observed outcome. Columns vary by family; copy the
  header of an `org.tsv` in the same package and keep the case ids of
  `cases.tsv`.
- Preserve the provenance format the fixture's consumer reads (WORKFLOW.md
  section 3.3). Mandatory standard-field policy inputs use
  `docs/native-captures/<family>/native-run.md`. Tooling anonymous
  system-fault conformance reads its Apex helper from `native-run.md` beside
  the TSV files. Custom-metadata owner namespace fixtures use JSON in
  `RUN-FACTS.txt`.
- For prose provenance, generate `RUN-FACTS.txt` beside `org.tsv` with source
  API versions and capture dates or UTC timestamps. Repeat the options for
  all observed values. Update structured plaintext such as `key=value`
  records in the format its consumer requires.

      python3 scripts/write-native-run.py "$family_dir" --api "$floor_api" --api "$current_api" --captured-at "$capture_date"

  For a follow-up capture, rerun the writer with the new observations'
  versions and dates. The writer appends to its own summaries. Use
  `--append-to-prose` when the existing summary is handwritten prose.
  Add any public route, setup or cleanup facts the replay needs.
  Keep `ORG-RUN.txt` and other raw run logs outside the checkout. After
  verifying the public export, preserve any raw evidence required for review
  or provenance in the private evidence location. Remove the task's
  disposable deploy projects, raw output and driver logs once they are no
  longer needed. Report retained evidence privately.

## 5. Scrub before the first commit

History is public. A later "normalize" commit does not remove a leak.

- Replace every 15 or 18 character record or org id (`001…`, `005…`, `00D…`).
- Remove usernames, org aliases, instance hosts, namespaces you do not own.
- Remove personal absolute paths and temp paths.
- Verify that `git diff --cached | grep -nE '00D[A-Za-z0-9]{12}|/(Users|home)/'`
  prints nothing. Include the repository guard in the applicable final checks.

## 6. Encode the rows

Copy the nearest `*_conformance_test.go` in that package: one data-driven Go
test that reads `cases.tsv` and `org.tsv`. CI runs it without credentials.

Commit fixture, `org.tsv`, public provenance and the test together, without the
fix. Run the test: it must fail. Then commit the fix.

Before the fix commit, write the table of what the fix admits or rejects and
match each line to a row:

    NATIVE <behavior> <path>/org.tsv:<line> <route> <api>

One line per row, in the commit message and the PR. A shape with no row is not
implemented: leave it at current behavior and list it in the PR as unproven.
Do not key a rule on a type name, field name or literal when the rows prove
only specific cases.

## Done when

- Every behavior change has a NATIVE line at a matching route and API.
- Each rule has accept, reject and boundary rows at the required APIs.
- The test fails at the test commit and passes at HEAD.
- The relevant final validation and artifact closeout are complete.
