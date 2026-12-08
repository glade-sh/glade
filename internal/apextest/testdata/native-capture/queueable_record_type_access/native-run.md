# Work entry record type access

Captured on November 30, 2026 UTC in a fresh Enterprise scratch org, with no
additional features, permission-set grants, record-triggered automation, or
Account record types. Both WorkEntry record types were active. After deployment,
a Metadata API retrieve of the object and Standard User profile confirmed
create access and these assignments.

| Developer name | Visible | Default |
| --- | --- | --- |
| SampleOpen | true | true |
| SampleRestricted | false | false |

Both saved Apex classes were compiled at the source API in each row.
The named test was run with `sf apex run test -t WorkEntryProbeTest.capture -y`.
At each API, one method passed and emitted six rows.

| Apex API | Test start (UTC) |
| --- | --- |
| 62.0 | 2026-11-30T16:05:50.778Z |
| 66.0 | 2026-11-30T16:07:05.052Z |
| 67.0 | 2026-11-30T16:06:33.041Z |
| 68.0 | 2026-11-30T16:06:42.617Z |

The test compared the running user ID to the new Standard User and original
test caller in memory.
All six observations identified the Standard User. All three queueables wrote
an Account with Name and Description only. The test read the three Accounts
after `Test.stopTest()`.

The insert uses a developer-name describe lookup and the two-argument scalar
`Database.insert(child, false)`. The omitted case sets only Name. For each
successful insert the probe requeried the stored type. The errors column lists
each SaveResult status code followed by its field list in brackets. Zero errors
produce an empty column. [Native rows](../../conformance/queueable_record_type_access/org.tsv) The exported debug lines retain only role, metadata
labels, booleans, counts, error codes and field names.

On Glade commit `e15f33b0d4587649bac58b319829bd2ef8fb708f`, all rows matched
at 62.0 and 66.0. At 67.0 and 68.0, Glade also reported the restricted type unavailable, but accepted and stored
it in both execution routes. All assigned and omitted controls matched.

## Different administrator and Standard User defaults

On December 1, 2026 UTC, a fresh Developer scratch org reproduced all 24
original observations. The split-default overlay then made SampleRestricted
the administrator default while leaving both types visible to that profile.
The Standard User kept SampleOpen as its default and SampleRestricted hidden.

The same named test passed at each source API and emitted six rows. Inline
and Queueable omission both persisted SampleOpen. Explicit SampleRestricted
succeeded at 62.0 and 66.0 and returned
`INVALID_CROSS_REFERENCE_KEY[RecordTypeId]` at 67.0 and 68.0.

| Apex API | Test start (UTC) |
| --- | --- |
| 62.0 | 2026-12-01T00:14:56.096Z |
| 66.0 | 2026-12-01T00:14:48.229Z |
| 67.0 | 2026-12-01T00:14:40.144Z |
| 68.0 | 2026-12-01T00:14:32.273Z |

The omitted-record-type anonymous script ran at each of the same API versions
under both authenticated scratch principals. All eight inserts succeeded. The
administrator stored SampleRestricted and the Standard User stored SampleOpen.
The scratch org was deleted after capture.

At pinned Glade commit `bd3dcd1070fcb6a9828d3fc610d47ec13bd44ac7`,
the split-default 67.0 and 68.0 named tests reported
`INVALID_CROSS_REFERENCE_KEY[RecordTypeId]` for both omitted rows.

## API 50.0 through 68.0

On December 4, 2026, between 03:19 and 03:30 UTC, one fresh Enterprise
scratch org ran all 14 cases twice at each of the 19 API versions. The org
used the checked-in scratch definition and Standard User profile. After all
standard-default tests, the split-default overlay changed the administrator's
record type default in the same org.

For each setup and version, both saved classes compiled at the requested
source API, verified by querying `ApexClass.ApiVersion`. Two independent
synchronous invocations of `WorkEntryProbeTest.capture` each passed and emitted
six rows in separate test logs. With the split defaults in place, the
administrator and Standard User each executed `omitted-record-type.apex` twice
through the anonymous Apex API at each version.

Both runs agreed on every field and reproduced all 56 archived observations.
Inline and Queueable inserts with an explicit `SampleRestricted` succeeded
through 66.0. At 67.0 and 68.0 both returned one
`INVALID_CROSS_REFERENCE_KEY[RecordTypeId]` error. Explicit `SampleOpen` and
omitted inserts stored `SampleOpen` under the Standard User at every version.
Anonymous omission stored `SampleRestricted` for the administrator and
`SampleOpen` for the Standard User.

The first 56 observations in `org.tsv` are the original capture. Lines 58–323
hold the first fresh observation of each case in `cases.tsv` order. Lines
324–589 hold the independent repeats in the same order. After capture, the
org was deleted and a Dev Hub query confirmed its absence from `ActiveScratchOrg`.
