# Community Lead count by license profile

Capture paths are relative to `internal/apextest/testdata/conformance/`.

## Rule

`Database.countQuery` on Lead returns 0, instead of throwing, when all of
these hold:

1. The query runs inside `System.runAs` in an `@IsTest` method, outside a
   trigger.
2. The route is dynamic `Database.countQuery` with no access level argument.
3. The count is unfiltered, or filtered only by `Id`.
4. Lead and Case both use the `Read` internal sharing model, and neither sets
   an external sharing model.
5. The running user's profile is `Customer Community User`,
   `Customer Community Login User` or `Customer Community Plus User`, and the
   profile holds that profile's own license (`PID_Customer_Community`,
   `PID_Customer_Community_Login` or `PID_Customer_Community_Plus`).
6. The class API version is 50.0 through 66.0.

For `Customer Community Login User` and `Customer Community Plus User` the
0 is the record sharing filter: the user sees none of the administrator's
Leads. Code that runs without sharing counts every Lead instead:

- a `without sharing` class called inside `System.runAs` counts 1, also with
  a bound Id, when a `with sharing` class calls it, and as the caller of an
  `inherited sharing` class;
- a Queueable `execute` or an `@future` method with no sharing keyword,
  enqueued inside `System.runAs` and run at `Test.stopTest()`, counts 1, also
  through an `inherited sharing` class;
- a `with sharing` or `inherited sharing` class, or a class with no keyword
  called from the test, counts 0, with 0 or 3 Leads, and with the Id given as
  a literal or a bind. A `with sharing` class counts 0 when a `without
  sharing` class or an async job calls it;
- a statement of the `System.runAs` block itself counts 0 at every API, even
  in a `without sharing` test class.

At 67.0 and 68.0 the same count throws. In the probe it prints `E`. The Case
counts in the same probe return 0 at every API.

- NATIVE community-lead-count community_lead_count_license_profiles/org.tsv:2 istest 50.0
- NATIVE community-lead-count community_lead_count_license_profiles/org.tsv:3 istest 56.0
- NATIVE community-lead-count community_lead_count_license_profiles/org.tsv:4 istest 62.0
- NATIVE community-lead-count community_lead_count_license_profiles/org.tsv:5 istest 65.0
- NATIVE community-lead-count community_lead_count_license_profiles/org.tsv:6 istest 66.0
- NATIVE community-lead-count community_lead_count_license_profiles/org.tsv:7 istest 67.0
- NATIVE community-lead-count community_lead_count_license_profiles/org.tsv:8 istest 68.0
- NATIVE community-lead-count-sharing community_lead_count_sharing_origin/org.tsv:2-5 istest 50.0-66.0 (WxShareProbe)
- NATIVE community-lead-count-sharing community_lead_count_sharing_origin/org.tsv:6-9 istest 50.0-66.0 (WxRowsProbe)
- NATIVE community-lead-count-sharing community_lead_count_sharing_origin/org.tsv:10-13 istest 50.0-66.0 (WxOriginProbe)
- NATIVE community-lead-count-sharing community_lead_count_sharing_relay/org.tsv:2-5 istest 50.0-66.0 (WyRelayProbe)
- NATIVE community-lead-count-sharing community_lead_count_sharing_relay/org.tsv:6-9 istest 50.0-66.0 (WyAsyncProbe)
- NATIVE community-lead-count-sharing community_lead_count_sharing_relay/org.tsv:10-12 istest 50.0-61.0 (WyHelperProbe)
- NATIVE community-lead-count-sharing community_lead_count_sharing_relay/org.tsv:13-14 istest 62.0-66.0 (WyHelperLateProbe)

## Status

`communityLeadCountAccess` (`internal/vm/soql_runtime.go`) already returned
0 for `Customer Community User`. This branch admits the Login and Plus
profiles when both Lead and Case use `Read`. For those two profiles the
license check is skipped and, when the running code is `without sharing`
and the statement is not in the `System.runAs` block itself, the ordinary
query runs with no sharing filter. Otherwise the count is 0. The
rule for Lead on `ReadWriteTransfer` is unchanged.

`TestCommunityLeadCountLicenseProfilesNative` and
`TestCommunityLeadCountSharingOriginNative` (`internal/apextest`) replay
every row.

## Merge-base behavior with no native row

`TestCommunityLeadCountLicenseProfilesMergeBasePins` pins each of these:

- `Customer Community Plus Login User` keeps its merge-base count (1).
- Lead on `ReadWriteTransfer` keeps the older rule: Plus throws, and Login
  throws on the unfiltered count.
- Case on `ReadWrite` with Lead on `Read` throws for Login and Plus.
- Typed static `[SELECT count() FROM Lead ...]` throws.

`TestCommunityLeadCountSharingOriginMergeBasePins` pins these:

- `Customer Community User` keeps 0 in a `without sharing` class and in a
  Queueable or `@future` job. Only Login and Plus were captured there.
- At 67.0 the `without sharing` and async routes throw for every profile.

Anonymous Apex cannot reach the rule because it needs `System.runAs`.
