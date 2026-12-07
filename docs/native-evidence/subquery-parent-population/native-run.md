# Native child query observations

The original capture on 2026-11-24 used saved Apex at APIs 50.0, 58.0,
62.0, and 68.0, with the anonymous routes specified in the captured rows.
The original and Base64 debug transports recorded the same populated-field
map checks. The original transport HTML-escaped the debug pipe.
[Original rows](../../../internal/apextest/testdata/conformance/subquery-parent-population/org.tsv)

The supplementary capture on 2026-11-25 used a fresh Developer scratch org
with default features and settings. The original Base64 probe was deployed
in 15 classes that differed only by the `ApiNN` class-name suffix and the
saved class API version in the metadata. The Tooling API verified each saved
class version. The selected methods ran with `sf apex run test`, and the
Tooling API log for each method was used to attribute its `USER_DEBUG` lines.
Scratch org deletion was verified. The original and supplementary Base64
rows together cover every API from 50.0 through 68.0 and showed the same
populated-field behavior. The saved test covers an explicit user-mode query
with projected `AccountId` on Contact and Opportunity child rows.
[Supplementary rows](../../../internal/apextest/testdata/conformance/subquery-parent-population/org-supplement.tsv)

On 2026-11-25, `StaleChildUpdateTest` passed as a selected saved test at API
68.0 in a fresh Developer scratch org. The same body passed in Execute
Anonymous at API 68.0. The implicit Contact `AccountId` appeared in the
populated fields map. Updating the stale child restored its original Account
after a separate update had reparented it. The `LastName` update persisted.
A fresh scratch org reproduced the result on both routes on 2026-11-26.
A control that explicitly assigned the original `AccountId` before saving
the child also passed on both routes. The scratch orgs were deleted.
[Stale update rows](../../../internal/apextest/testdata/conformance/subquery-parent-population/stale-child-update/org.tsv)

On 2026-11-26, the stale child alias probe ran as saved tests and in Execute
Anonymous at APIs 67.0 and 68.0 in a fresh Developer scratch org. Both
spellings passed to `SObject.get` returned the label. DML rejected the
lowercase alias with `INVALID_FIELD_FOR_INSERT_UPDATE`, including after
explicit `AccountId` assignment on the stale row. The destination
`AccountId` and original `LastName` persisted in storage. Scratch org
deletion was verified.
[Stale alias rows](../../../internal/apextest/testdata/conformance/subquery-parent-population/stale-child-alias/org.tsv)

At API 61.0, the mixed-case Opportunity alias probe recorded
`PROJECTION_PROBE_RESULT|true|true|3` in a default Developer scratch org
on both the saved `@IsTest` and Execute Anonymous routes. The parent ID and
mixed-case alias coexisted, and the omitted-alias control exposed the parent
ID on both routes. On 2026-11-26, both routes were rerun in Developer scratch
orgs. Across 128 populated-map reads, both exact keys were present and the
map returned the parent ID, child ID, and Prospecting in that order with
either SELECT column order. The reversed SELECT rendered native SObject
text in the order `AccountId`, `Id`, `aCcOuNtId`. This order was confirmed
again on both routes. Scratch org deletion was verified after each run.
[Mixed alias rows](../../../internal/apextest/testdata/conformance/subquery-parent-population/mixed-child-alias/org.tsv)

The exact-case Contact probe on 2026-11-26 selected `toLabel(LeadSource)`
as `AccountId` in the Contacts child query. SOAP Execute Anonymous
returned an internal fault. The anonymous rows in the linked TSV are
from Tooling REST. Tooling also failed when the probe checked only
`Contacts.size()` without reading the alias, and the API 68.0 replay
confirmed HTTP 500 `UNKNOWN_EXCEPTION`. In the captured Tooling and
saved `@IsTest` cases, `catch (Exception)` did not run.

The API 61.0 exact `AccountId` alias on Opportunity was also rerun in a fresh
Developer scratch org. The selected saved tests reported Internal Salesforce
Error. Tooling Execute Anonymous returned HTTP 500 `UNKNOWN_EXCEPTION`
with the message “An unexpected error occurred.” Both routes produced the
same outcome when the query was inside `try/catch (Exception)`. The probe
asserted if the query returned or the catch block ran. Scratch org deletion
was verified.
[Exact alias rows](../../../internal/apextest/testdata/conformance/subquery-parent-population/exact-child-alias/org.tsv)

[Remaining native probes and lookup assignment conditions](PROBES.md)
