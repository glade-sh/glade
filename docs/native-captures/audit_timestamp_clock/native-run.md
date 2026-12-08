# Audit clocks in named Apex tests

Salesforce ran all five methods at each Apex source API from 50.0 through 68.0 on December 2, 2026, between 07:03 and 07:05 UTC. The project used one newly created Developer scratch org with default settings. Its Dev Hub subsequently reported the scratch org as Deleted.

Each copy of the fixture class had the API major appended to its name and its class metadata set to that API. The 19 classes were deployed together. Each ran via the matching transport version using the following command in the fixture project.

    sf apex run test --class-names "TsProbe${major}" --synchronous --api-version "${major}.0" --result-format json --target-org "$scratch"

The message column in the [capture table](../../../internal/apextest/testdata/conformance/re_timestamps/clock_replay/org.tsv) preserves the full assertion text for each System.AssertException. In oneBatch the three inserted rows share one audit second. In updateSameTransaction the created time survives the update. In setCreatedDate the two requested creation times are truncated to the second and the second requested time survives the update. In twoStatements each backdated account retains its last-modified time from insertion. Native sometimes crosses a second boundary between writes within a single method.

The delayedSetCreatedDate control inserts two accounts together, waits 1.5 seconds and backdates one account. At all 19 APIs only the changed account takes the historical creation date and the current system modification stamp. Its last-modified time and all three timestamps of the untouched account retain their insertion values.

## Clock replay

Glade's test clock is deterministic. The clock_start and advance_before columns are replay inputs reconstructed from the whole seconds in the capture. The clock starts in the insertion second. For the delayed control, a fractional start of .000 or .750 reproduces the one- or two-second transition during the same 1.5-second wait. For the three original runs spanning two seconds, replay waits for the next second immediately before the indicated write. These inputs affect the clock only. The test compares the exception type and complete message, including every millisecond value, row name and delimiter.

Run the matrix locally with the following command.

    go test ./internal/apextest -run '^TestAuditTimestampClockReplay$' -count=1

With these clock inputs, the original implementation reproduced all oneBatch and updateSameTransaction messages. It missed a system modification stamp in twoStatements at APIs 50 and 63. The original setCreatedDate messages matched in this capture, including the ordinary update crossing a second at API 52. Delaying the setCreatedDate call exposed the stale system modification stamp in that same backdating operation at every API. The other account in the delayed control retained all three timestamps.

## Eligibility and deletion

On December 2, 2026, a fresh Developer scratch org ran three named test methods at each source API from 50.0 through 68.0. Salesforce reported the deployed class version at every API. The first class run started at 09:12:41 UTC and the last at 09:46:51 UTC.

Each method queried the record, waited 1.5 seconds, attempted to backdate it and queried it again. The intentional assertion recorded the caught exception and whether each timestamp retained its original value. The fixture replaces the supplied record ID with `<id>` in the exception message.

An inserted Account in a `SeeAllData=true` method raised `System.NoAccessException`. Both a soft-deleted Account queried with `ALL ROWS` and the running User in an isolated test raised `System.NoDataFoundException`. All 57 observations retained both `CreatedDate` and `SystemModstamp`. The [eligibility rows](../../../internal/apextest/testdata/conformance/re_timestamps/eligibility/org.tsv) preserve the full assertion messages.

The anonymous control called the method on the running User at each transport API from 50.0 through 68.0. All 19 runs compiled and raised `System.NoAccessException` with the message `Use Test.setCreatedDate() within tests.` The capture recorded zero residue for each run.

To reproduce the capture, place the eligibility fixture's `cases.tsv`, `existing_user.apex` and `project/force-app` tree together in a request directory. Run the capture harness in dry-run mode, then with `--go`. It deploys a versioned class per source API and runs the anonymous file at each requested transport version. After all 38 route/version runs, the harness deleted the scratch org and verified that its alias no longer resolved. The Dev Hub independently reported the scratch org as Deleted on December 2, 2026.

The API 67.0 local deletion-window regression queries `Database.getDeleted` before and after the backdating attempt. The broad window must return the same single Account and deletion time on both reads. A second window ends exactly at the original deletion time. The test requires zero rows in that window before and after the backdating attempt, matching the native API 67.0 rerun.

## Additional backdating probes

On December 3, 2026, a Developer scratch org ran four named test methods at every matching source and transport API from 50.0 through 68.0. A fifth method used source API 49.0 and transport API 68.0. The Dev Hub confirmed deletion after the tests. The observations are in [neighbor-probes.tsv](neighbor-probes.tsv).

Each method waited across a second boundary before calling `Test.setCreatedDate`. In the table, `call` means that the final `SystemModstamp` differed from its initial value and fell between the start and end of the call, measured in whole seconds. The repeated call reused the same requested date. The future date was seven days ahead. The implicit argument was an Apex `Date`.

The live Account appeared in the two-minute `Database.getUpdated` window starting one second after its insertion stamp. The deleted Account raised `System.NoDataFoundException`, and an `ALL ROWS` query returned its original stamp. The Contact, custom object and Account inserted by `@TestSetup` all took the call-time stamp. So did the Account under a different `runAs` user, the parent Account backdated from a Contact after-insert trigger, and the Account backdated by a future method drained at `Test.stopTest`. The future method read the stamp before performing any further DML. The API 49.0 class exercised the live Account only.
