# API 68 lookup describe: ThreatDetectionFeedback.UserId name pointing

Paths are relative to `internal/apextest/testdata/conformance/`. Citation
format: `NATIVE <behavior> <path>/org.tsv:<line> <route> <api>`.

## Behavior

`Schema.DescribeFieldResult.isNamePointing()` for
ThreatDetectionFeedback.UserId returns true in Salesforce. The field has
one reference target, User. Glade returned false, because its catalog
derives name pointing from more than one target.

## Rule

Describe reports `namePointing` true for ThreatDetectionFeedback.UserId
when all of these hold:

1. the org is a plain Developer org with no features
   (`PlainDeveloperObjectShape`);
2. the source API is 50.0 to 68.0;
3. every saved frame on the call stack, and the anonymous block that
   started it, has that one source API.

Any other case keeps the catalog value, false. A project field
observation for the field still takes precedence.

The rule holds on every token route the rows show: the global describe
field map, `Schema.describeSObjects`, the compiled field token and
`Schema.SObjectType.<object>.fields`. It holds on every captured origin:
anonymous Apex, the test method, without-, with- and inherited-sharing
helpers, `System.runAs` of the running user and of a new Standard User, a
before-insert trigger, a queueable and an `@future` method.

    NATIVE name-pointing historical_lookup_debug/threat-feedback-user/org.tsv:2 istest 50-68
    NATIVE name-pointing threat_feedback_user_name_pointing/org.tsv:2-20 anonymous 50-68
    NATIVE name-pointing threat_feedback_user_name_pointing/org.tsv:21-39 anonymous 50-68
    NATIVE name-pointing threat_feedback_user_name_pointing/org.tsv:40-58 istest 50-68

## Merge-base boundaries

No row covers these, so they keep false. Tests in
`internal/apextest/threat_feedback_user_name_pointing_test.go` pin each:

- a saved chain that mixes APIs (68 to 60, 60 to 68, 68 to 60 to 68);
- anonymous Apex at 68 that calls a helper at 60;
- source API 49.0, saved and anonymous;
- a Developer org with features (PublicSectorAccess, RecordTypes).

Describe does not read records, so row count and null against omitted
values do not apply.

## Not in this rule

ThreatDetectionFeedback.ThreatDetectionEventId also differs from native in
the grid sweep. It is a separate key and is unchanged here. The REST
describe in `internal/server` is unchanged.
