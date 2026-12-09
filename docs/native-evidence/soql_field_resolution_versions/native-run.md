# SOQL field resolution by source API

The Salesforce Apex test results were archived on 2026-11-27 in commit
`5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`. Each chunk reference in
`org.tsv` identifies consecutive native results in
`grid-retriage-int6/chunks/` at that revision. The manifests in
`grid-retriage-int6/oracle-root/manifest-chunk-*.jsonl` identify the class
and method for each probe. Each source API in an inclusive range has
its own captured row. Adjacent rows with identical assertion messages share
one line here. The assertion text retains JSON field order, exception details
and every sort result. The three environment-specific identity values use
typed placeholders.

`cases.tsv` points to the owned projects used for replay. The source API is
set on the project and Apex classes. Permission sets are deployed and the
test runner starts without an explicit permission set assignment. The C11
tests establish their restricted actors in their own setup. The existing
plain global describe capture includes a readable-field control for the
Contact sort at API 62 and 67. The per-version archive covers both
`nullOrder0` entry points at 67 and 68 and the other entry points at 50–68.

## Scratch capture for nullOrder0 at APIs 50–66

On 2026-12-02 at 07:40 UTC, both test entry points ran at every source
API from 50.0 through 66.0 in one fresh Developer scratch org. The
metadata came from `plain_global_describe/project`. Its permission set
was deployed without assignment. Each API had a copy of the helper and
both test classes with that API in their ApexClass metadata. The copies
used version suffixes on class names and references so they could
coexist. A Tooling API query confirmed all 51 class versions before
`sf apex run test` ran the 34 selected methods.

All 34 methods returned the same assertion payload, including the six
sort orders for each of eight fields. Rows 19 and 20 in `org.tsv` retain
the full message for each entry point. The Dev Hub confirmed deletion
of the scratch org.

## Independent scratch runs at APIs 50.0–68.0

On 2026-12-04 UTC, one fresh Developer scratch org received the shared
metadata from the projects in `cases.tsv`. Each source API had its own
copies of the selected test classes and their Apex dependencies. The class
names and references carried a version prefix. The Apex source literals
and metadata for objects, fields, flows and permission sets were preserved.
Both deployments compiled all 247 Apex classes. A Tooling API query
verified their source versions before each baseline pass.

Each baseline pass ran all 12 entry points without assigning a fixture
permission set to the test runner. After both passes, the runner received
`LaneHFields` and ran both `nullOrder2` entry points twice at every source
API. The control includes the readable custom Contact lookup and all seven
other fields from the baseline assertion.

Each row gives the UTC start times for four independent Apex test jobs.

| Source APIs | Baseline 1 | Baseline 2 | Readable control 1 | Readable control 2 |
| --- | --- | --- | --- | --- |
| 50.0–52.0 | 01:58:30 | 02:01:49 | 02:05:03 | 02:06:10 |
| 53.0–55.0 | 01:58:50 | 02:02:16 | 02:05:13 | 02:06:20 |
| 56.0–58.0 | 01:59:15 | 02:02:39 | 02:05:22 | 02:06:29 |
| 59.0–61.0 | 01:59:44 | 02:03:15 | 02:05:31 | 02:06:38 |
| 62.0–64.0 | 02:00:07 | 02:03:43 | 02:05:40 | 02:06:47 |
| 65.0–67.0 | 02:00:33 | 02:04:09 | 02:05:50 | 02:06:57 |
| 68.0 | 02:00:57 | 02:04:40 | 02:06:00 | 02:07:07 |

The 28 jobs returned 456 baseline results and 76 readable-control results.
For each entry, source API and permission assignment, both passes returned
identical assertion messages after the three identity values were replaced
with their typed placeholders.
The Dev Hub confirmed deletion of the scratch org.

## Readable Contact and Cedar controls at APIs 50.0–68.0

On 2026-12-04, both LaneH `nullOrder0` and both Cedar `grouped` entry points
ran on a fresh Developer scratch org. Tooling API verified all 152 class
versions. PermissionSetAssignment queries verified `LaneHFields` alone for
Contact and `Cedar_Probe_Access` alone for Cedar. Job submission times are UTC.

| Source APIs | Contact 1 | Contact 2 | Cedar 1 | Cedar 2 |
| --- | --- | --- | --- | --- |
| 50.0–56.0 | 03:22:36 | 03:23:36 | 03:24:17 | 03:25:27 |
| 57.0–63.0 | 03:22:55 | 03:23:51 | 03:24:40 | 03:25:42 |
| 64.0–68.0 | 03:23:13 | 03:24:02 | 03:25:07 | 03:25:56 |

All 76 assertion messages matched across both passes, including the six Contact
external ID sort orders and the Cedar groups. The Dev Hub confirmed deletion.

## C11 and AdminProbe admin controls at APIs 50.0–68.0

On 2026-12-04 UTC, a fresh Enterprise scratch org compiled version-prefixed copies of the fixture classes. Tooling API verified all 95 source versions. The C11 fixtures assigned their test-local admins the fixture permission sets. Both passes returned the same 95 assertion payloads after identity scrubbing. The semi-join and TYPEOF rows use distinct placeholders for each returned record and preserve repeated references.

| Source APIs | C11 pass 1 (UTC) | C11 pass 2 (UTC) | CapFls pass 1 (UTC) | CapFls pass 2 (UTC) |
| --- | --- | --- | --- | --- |
| 50.0–55.0 | 04:21:16 | 04:22:39 | 04:23:41 | 04:24:41 |
| 56.0–61.0 | 04:21:37 | 04:22:56 | 04:24:04 | 04:24:46 |
| 62.0–67.0 | 04:22:00 | 04:23:11 | 04:24:20 | 04:24:52 |
| 68.0 | 04:22:20 | 04:23:28 | 04:24:36 | 04:24:59 |

A PermissionSetAssignment query confirmed CapFls on the executing user for both AdminProbe passes. WITH USER_MODE returned three records at every version. WITH SECURITY_ENFORCED returned three records through API 66.0 and raised its removal error at 67.0 and 68.0. The Dev Hub confirmed scratch org deletion.
