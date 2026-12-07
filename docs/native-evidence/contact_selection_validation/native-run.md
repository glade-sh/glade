# Contact selection in a before-insert trigger

On 2026-11-30 UTC, a fresh Developer Edition scratch org ran the named Apex
test `ContactSelectionTest.compareInserts`. The scratch definition requests
no optional features. The deployment contained the selector, the test class,
the active Case trigger and the English custom label
`Contact_Selection_Rejected` with value `Contact selection rejected`.

| Source and request API | Capture time (UTC) | Methods executed | Inserts observed |
| --- | --- | ---: | ---: |
| 62.0 | 13:35:03 | 1 | 4 |
| 67.0 | 13:35:10 | 1 | 4 |
| 68.0 | 13:35:16 | 1 | 4 |

For each capture, set the project, both classes and the trigger to the listed
API version. In the fixture project, run these commands with the scratch org
selected and `API` set to that version.

```sh
sf project deploy start --source-dir force-app --api-version "$API" --wait 10
sf apex run test --tests ContactSelectionTest.compareInserts --synchronous --api-version "$API" --json
```

Each deployment succeeded. The test inserted one Contact and used its ID for
four fresh Cases with identical fields. The selector queried that Contact on
every call. Immediately before evaluating `selection.eligible == false`, the
trigger recorded wrapper presence, Contact ID equality and the nullable Boolean.
Each `Database.insert(candidate, false)` supplied the success flag and the
complete list of error statuses, messages and fields.

Both false controls returned one record-level error with status
`FIELD_CUSTOM_VALIDATION_EXCEPTION` and the configured label text. The true
and null controls succeeded with empty error lists. The final test assertion
transported the four observations in one JSON object. Each key in the captured payload matches a case ID.
[Native rows](../../../internal/apextest/testdata/conformance/contact_selection_validation/org.tsv) · [Case table](../../../internal/apextest/testdata/conformance/contact_selection_validation/cases.tsv)

The pinned Glade runtime at `e15f33b0d4587649bac58b319829bd2ef8fb708f`
matched all 12 DML observations. The named runner test compares the complete
JSON payload for each API, including the pre-guard values and every error.

```sh
CGO_ENABLED=1 go test -p 2 -count=1 ./internal/apextest -run '^TestContactSelectionValidationNativeConformance$'
```

After capture, scratch-org deletion succeeded and the CLI confirmed removal
of the scratch-org alias.

## Configured label whitespace

On 2026-11-30 UTC, fresh Developer Edition scratch orgs ran the expanded
fixture at API 62.0, 67.0, and 68.0. The named test `comparePaddedLabel` and
`padded.apex` both read the configured custom label and attempted an insert
with `Database.insert(candidate, false)`. For each API, deploy the project as
above and run both routes.

```sh
sf apex run test --tests ContactSelectionTest --synchronous --api-version "$API" --json > "named-$API.json"
sf apex run --file ../padded.apex --api-version "$API" --json > "anonymous-$API.json"
```

Both routes trimmed the surrounding ASCII whitespace and em spaces. The
`System.Label` value and the record-level `FIELD_CUSTOM_VALIDATION_EXCEPTION`
message both retained U+0085, U+00A0, U+2007, and U+202F. An earlier capture
at the same versions placed U+00A0 and U+2007 at the retained edges and
confirmed that both characters were preserved there. The original four
inserts still matched at each API. Scratch org deletion succeeded after capture.

The replay on trial base `b19389e6e` used only the updated test and fixtures.
The six padded-label observations failed because Glade stripped the retained
characters from both the label and the error message. All 12 control observations
passed. The label loader fix matched all 18 observations. Runtime caches for
projects with custom labels rebuild their saved orgs with the corrected values.

[Named rows](../../../internal/apextest/testdata/conformance/contact_selection_validation/org.tsv) · [Anonymous rows](../../../internal/apextest/testdata/conformance/contact_selection_validation/anonymous.tsv)
