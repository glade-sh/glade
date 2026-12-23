# Class file name differs from the declared name

Capture paths are relative to `internal/apextest/testdata/conformance/`.

## Rule

A class file is rejected when all of these hold:

1. The file is a project `.cls` source with its `.cls-meta.xml` sidecar.
   Dependency, artifact, flow and DataWeave symbols are out of scope.
2. The file declares exactly one top-level type: a class, interface or enum.
   Visibility, sharing and `@IsTest` do not matter.
3. The declared name is not the file name, compared case-sensitively.
   `fnmcasecontrol.cls` declaring `FnmCaseControl` is rejected.
4. The sidecar declares an `apiVersion` from 49.0 through 68.0.
5. The file has no other compile error. A file with a body or syntax error
   reports only that error.

The error names the declared type and has no line or column:

    File name mismatch with class name: <declared name>

The message says "class name" for interfaces and enums too.

- NATIVE file-name-mismatch class_file_name/org.tsv:2 istest 49.0
- NATIVE file-name-mismatch class_file_name/org.tsv:4 istest 67.0
- NATIVE file-name-mismatch class_file_name/org.tsv:5 istest 68.0
- NATIVE file-name-mismatch-global class_file_name/org.tsv:6 istest 49.0
- NATIVE file-name-mismatch-istest class_file_name/org.tsv:12 istest 67.0
- NATIVE file-name-mismatch-interface class_file_name/org.tsv:16 istest 67.0
- NATIVE file-name-mismatch-enum class_file_name/org.tsv:20 istest 67.0
- NATIVE file-name-mismatch-case-only class_file_name/org.tsv:24 istest 67.0
- NATIVE file-name-mismatch-sharing class_file_name/org.tsv:29 istest 68.0
- NATIVE file-name-mismatch reference_only_names/deploy-org.tsv:6 deploy 50.0
- NATIVE file-name-mismatch reference_only_names/deploy-org.tsv:125 deploy 67.0
- NATIVE file-name-match-control reference_only_names/deploy-org.tsv:127 deploy 67.0
- NATIVE file-name-mismatch-body-error class_file_name_combined/org.tsv:2 istest 50.0
- NATIVE file-name-mismatch-body-error class_file_name_combined/org.tsv:3 istest 67.0
- NATIVE file-name-mismatch-body-error class_file_name_combined/org.tsv:4 istest 68.0
- NATIVE file-name-mismatch-syntax-error class_file_name_combined/org.tsv:6 istest 67.0
- NATIVE file-name-mismatch-namesake class_file_name_combined/org.tsv:9 istest 67.0
- NATIVE file-name-mismatch-dependent-compiles class_file_name_combined/deploy-phase.tsv:13 istest 67.0
- NATIVE file-name-mismatch-anonymous-use class_file_name_combined/org.tsv:24 anonymous 67.0

`class_file_name` is a fresh capture on 2026-12-19: seven synthetic probe
files at 49.0, 50.0, 67.0 and 68.0, all 28 rows rejected. The sources are in
`class_file_name/classes/`. `reference_only_names/deploy-org.tsv` holds the
earlier 50.0-68.0 rows for `shadow.cls` and the accepting
`ActivationTarget.cls` control.

`class_file_name_combined` is a second capture on 2026-12-19 at 50.0, 67.0
and 68.0. It deployed seven probe classes together. `deploy-phase.tsv`
lists each class's result in that deploy (`all-files`) and in the retry
without the failed files (`without-failed`):

- `FnmBodyErrFile` and `FnmSyntaxFile` report only their body or syntax
  error, never the mismatch.
- `FnmDupFile` declares `FnmDupTarget` beside a real `FnmDupTarget.cls` and
  is rejected with the mismatch.
- `FnmCallerUse` and `FnmCallerUseTest` call `FnmUsedDeclared`, the type
  that the rejected `FnmUsedFile.cls` declares. In the `all-files` deploy
  both compiled. Their `org.tsv` rows 17-22 ("Variable does not exist")
  come from the retry, where `FnmUsedFile.cls` was absent. So a dependent
  of a rejected file still resolves the declared type, and `glade check`
  reports no error for it.
- Anonymous Apex that calls `FnmUsedDeclared` or `FnmDupTarget` fails to
  compile (rows 23-28), because the rejected files never reached the org.
  Glade fails too, but its message is the dependency gate's: it names the
  rejected file's error instead of "Variable does not exist".

## Implementation

`internal/sema/class_file_name.go` adds error `GLADESEMA_FILE_NAME` from the
declaration-contract pass. It sets `NativeLine` to 0 so compile-gate problems
carry no line. The editor range stays on the declaration.

Routes go through the existing dependency-scoped compile gate:

- `glade check` exits 1 with the error on the file.
- `glade test`: a rejected `@IsTest` class is a compile error with this
  message. A test that names the rejected type gets the gate's
  "Dependent class is invalid and needs recompilation" message. An
  unrelated test still runs.
- `glade exec`: anonymous Apex that names the rejected type fails.
  Anonymous Apex that does not name it runs.

Salesforce reports the mismatch on the component without a `lineNumber` or
`columnNumber`. In `glade check --json`, `diagnosticsJSON` omits `line` and
`column` when the diagnostic has a native message and an explicit
`NativeLine` of 0. It keeps the declaration's `range` for editors. A missing
`NativeLine` leaves the usual coordinates in place. The text, SARIF and
GitHub outputs still use the declaration's position.

- NATIVE file-name-mismatch-no-position class_file_name_position/org.tsv:2 deploy 49.0
- NATIVE file-name-mismatch-no-position class_file_name_position/org.tsv:9 deploy 50.0
- NATIVE file-name-mismatch-no-position class_file_name_position/org.tsv:16 deploy 67.0
- NATIVE file-name-mismatch-no-position class_file_name_position/org.tsv:23 deploy 68.0
- NATIVE file-name-mismatch-no-position reference_only_names/deploy-org.tsv:6 deploy 50.0
- NATIVE file-name-mismatch-no-position reference_only_names/deploy-org.tsv:132 deploy 68.0
- NATIVE other-error-has-position class_file_name_position/org.tsv:30 deploy 50.0

`class_file_name_position/org.tsv` records all 49 component failures from
the two captures. All 34 mismatches lack both coordinates. All 15 other
failures have both. See `RUN-FACTS.txt` for the source deployments.
`reference_only_names/deploy-org.tsv` pairs the rejected `shadow.cls` with
the same source under the correct name at every API from 50.0 through 68.0.

No row gives the position of a mismatch on a global, `@IsTest`, sharing,
interface, enum or case-only file at 51.0 through 66.0. The JSON formatter
preserves the branch's existing treatment of those cases. It adds no API
condition or declaration check.

Condition 5 is `classFileNameBesideOtherErrors`, applied at the end of
the sema diagnostics pass. It drops the mismatch error from any file that
has another error-severity diagnostic.

Tests: `TestClassFileNameRuleConditions`,
`TestClassFileNameRuleYieldsToOtherErrors` and
`TestClassFileNameRuleIgnoresTriggers` (`internal/sema`), plus
`TestClassFileNameMismatchNativeConformance`,
`TestClassFileNameReferenceOnlyCompanionNativeConformance`,
`TestClassFileNameMismatchGateRoutes`,
`TestClassFileNameCombinedNativeConformance`,
`TestClassFileNameCombinedRoutes`,
`TestClassFileNamePositionNativeConformance`,
`TestClassFileNameReferenceOnlyCompanionHasNoPosition`,
`TestClassFileNamePositionBoundaries` and
`TestDiagnosticsJSONPositionKeys` (`internal/gladecli`).

## Merge-base behavior with no native row

- A file with two or more top-level types.
- A `.cls` file without a sidecar. Most in-memory and unit-test projects
  have none.
- A sidecar with no `apiVersion`, or one below 49.0.
- Trigger files whose name differs from the trigger name.

## Separate behavior, not modeled here

`FnmDupTarget.cls` itself fails natively with "Type name already in use:
FnmDupTarget" (`class_file_name_combined/org.tsv:11-13`). Glade only warns
(`GLADETYPE001`), at merge base and on this branch. That belongs to a
follow-up branch.

Anonymous Apex that names a rejected type gets the gate's message, not the
org's "Variable does not exist". Both fail to compile.

A native deploy with any rejected file fails as a whole, so no test runs.
Glade's compile gate still runs tests that do not reference the rejected
class, as it does for every other compile error.
