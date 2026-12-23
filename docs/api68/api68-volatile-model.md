# API 68 volatile replay model

The comparator consumes saved capture envelopes. The campaign fork is `399b57715c`.
The literal comparison contract comes from `2033c98b23`,
`grid-retriage-int6/tools/oracle-diff.py:29–32`. It compares structured
outcomes with sorted object keys and compares strings and list order literally.

**C** means `joins/complete.jsonl` in the complete API 50.0–68.0 oracle archive. Each C range
listed for a saved shape is one native row per API from 50.0 through 68.0,
in ascending order.
For the saved shapes below the grid stages the entry and any helper at the
row API. The source manifests specify no helper-version overrides or package
namespace for these shapes. The row API identifies the source version.
The REST transport version is independent. The manifest digest
binds the method, channel, source and dependencies. The scratch-definition
digest and org shape bind the fixture setup.

| Behavior | Exact native evidence and route | Shape and comparison rule | Behavior outside the shape |
| --- | --- | --- | --- |
| Untyped Integer postfix incident | C:18013–18031 and C:20293–20311, saved `@IsTest`, 50.0–68.0. internal/apextest/testdata/conformance/g3fix_ledger/g3fix-060-execution-values.tsv:12–29 includes independent local repetitions against the 60.0–68.0 native rows. | Two bound assertion-channel wrappers consume the postfix result of index literal `0` on a final local `List<Integer>`. No query, binds, helper, sObject fields, or async. The one untyped failed method omits debug and reports exactly two copies of `-224041831`. Ignore the incident number. | Literal outcome. |
| Untyped Integer array decrement incident | C:21813–21831 and C:25708–25726, saved `@IsTest`, 50.0–68.0. internal/apextest/testdata/conformance/g3fix_ledger/g3fix-060-execution-values.tsv:2–29 includes the named wrapper across all 19 APIs. | Same comparison for the bound wrappers that consume `a[0]--` on a final local `Integer[]`. Index is literal. No query, binds, helper, fields, or async. | Literal outcome. |
| Untyped Integer conditional postfix incident | C:15163–15181 and C:25746–25764, saved `@IsTest`, 50.0–68.0. Historical wrapper/control mapping in `docs/native-evidence/g3fix_ledger/g3fix-082.md:37,106`. | Same comparison for the bound wrappers that consume `a[0]++` in the selected branch of a conditional with literal `true` and fallback `0`, on a final local `List<Integer>`. No query, binds, helper, fields, or async. | Literal outcome. |
| Untyped Long direct prefix incident | C:17899–17917 and C:22288–22306, saved `@IsTest`, 50.0–68.0. | Two bound wrappers consume `++a[0]` on a final local `List<Long>`. No query, binds, helper, fields, or async. The one untyped failed method omits debug. The named wrapper reports two copies of `1451946182` and the generated wrapper reports two copies of `-224041831`. Match each wrapper against its own native cause and ignore the incident number. | Literal outcome. In the current replay the named wrapper still differs on the cause. |
| Untyped Long conditional prefix incident | C:15771–15789 and C:25290–25308, saved `@IsTest`, 50.0–68.0. | Same incident comparison for the bound wrappers that consume `++a[0]` in the selected branch of a conditional with literal `true` and fallback `0`, on a final local `List<Long>`. Both report two copies of `-224041831`. No query, binds, helper, fields, or async. | Literal outcome. |
| Untyped Decimal postfix incident | C:1–19, debug-channel saved `@IsTest`, 50.0–68.0. `50b81551f0b3a87be3a8116f7c071e4eeb19bca7:internal/apextest/testdata/conformance/increment_value_routes/saved_decimal/org.tsv:2–20` and `d3afcd116dcc7d2fd585d2fecd82dba9687cb904:internal/apextest/testdata/conformance/increment_value_routes/repeated_saved_fault/org.tsv:2–115` record independent saved wrappers for both causes. internal/apextest/testdata/conformance/g3fix_ledger/g3fix-082.tsv:2 assigns U0354. | Bound saved body consumes `values[0]++` on a non-final local `List<Decimal>` initialized with literal `2`. No query, binds, helper, fields, or async. The one untyped failed method has `debug: []`. Each execution must repeat `1451946182` or `-224041831` twice, and the two executions must agree on the cause. Ignore the incident number. | Literal outcome. Different causes and a missing or changed debug array remain differences. |
| Typed FeatureManagement incident | C:128935–128953 and internal/apextest/testdata/conformance/g3fix_ledger/g3fix-060-execution-values.tsv:68–86, saved `@IsTest`, 50.0–68.0. internal/apextest/testdata/conformance/feature_parameters/setter_routes/org.tsv:4,8,12 corroborates the exception type at 62.0, 67.0 and 50.0. | Bound synchronous setter call `setPackageIntegerValue(null, 7)`. First argument is the null name literal and second is the Integer literal. The dependency classes share the entry API. No query, binds, sObject fields, or async. The one failed method omits debug and reports `System.UnexpectedException`, the system-error text, and two copies of `1388168446`. Ignore the incident number. | Literal outcome. |
| Identity hashes in a saved assertion | C:19400–19418 and internal/apextest/testdata/conformance/g3fix_ledger/g3fix-060-execution-values.tsv:30–48, saved `@IsTest`, 50.0–68.0. internal/apextest/testdata/conformance/expression_identity_hash.json:444–484 has independent saved API 62.0 values. | The entry synchronously hashes two different plain object instances, calls twice on the first, and serializes three Apex Integer values in an assertion. The plain helper shares the entry API. No query, binds, fields, or async. The single failure omits debug. Match the exact assertion envelope and JSON member order and spelling. Integer tokens use canonical signed decimal in the signed 32-bit range. Require the two same-instance values to agree and the other instance's value to differ. Only the three integers vary. | Literal outcome, including negative zero, extra fields, reformatting, and changed relationships. |
| Identity hashes in a saved thrown exception | C:26449–26467, saved `@IsTest`, 50.0–68.0. internal/apextest/testdata/conformance/expression_identity_hash.json:402–440 is an anonymous 62.0 neighboring control, and internal/apextest/testdata/conformance/expression_identity_hash.json:444–484 is the saved assertion control. | Same synchronous three-call relation and exact integer grammar. The plain type is nested in the entry and uses its API. No query, binds, sObject fields, namespace, or async. The bound entry throws its own exception and omits debug. The full exception type is checked by digest, and the message has the hash payload without an assertion prefix. | Literal outcome. A different exception type or transport stays different. |
| Capture identity | Local replay contract. C:19, C:19418 and C:128953 show the API and binding on archived native inputs. | The key carries the exact API label. A declaration on either capture that disagrees with the key is incompatible. When both sides are observed, their route, org shape and valid source and scratch digests must agree. Both sides must explicitly declare the exact key API to use a saved matcher. | Captures without version declarations can compare literally. Incompatible pairs fail closed and can be counted as such in a report. |
| Coverage and API reporting | Local replay contract. C contains only keys emitted by the grid. It has no absent-on-both-sides roster. | Count equal, different, incompatible, missing-side, and unobserved pairs over the union of input keys. Group consecutive canonical whole API labels and preserve every fractional label and the earliest exact difference. | No missing-both count without a roster. |

## Literal controls and outstanding evidence

The current comparison keeps these observations literal.

| Observation | Evidence checked and exact unresolved case |
| --- | --- |
| Profile inventory | C:54075–54093, saved `@IsTest`, 50.0–68.0. internal/apextest/testdata/conformance/standard_profile_account/ProfileProbe.cls:4–23 uses a literal Standard user type, bound Profile Id and owner Id list, Boolean grants, and an unbound anti-join plus a separate `LIMIT 1` selection. The entry is synchronous with no helper. internal/apextest/testdata/conformance/standard_profile_account/org.tsv:2–3 records individual grant rows. Laptop control `oracle-fast-anon/advisor/oracle/probes/unordered-profile-capture/org.tsv:2–9` covers the same inventory and an explicitly ordered twin at 50.0, 58.0, 62.0 and 68.0. The unordered twin repeats the archived order and selection at all four APIs. Explicit ordering changes the result. The comparator keeps row order, selection, and JSON bytes. A native run of the same unordered source and setup showing a different order would be needed to establish order variation. |
| Truncated Lead ID | C:28368–28386 and internal/apextest/testdata/conformance/g3fix_ledger/g3fix-060-execution-values.tsv:49–67, synchronous saved `@IsTest`, 50.0–68.0. Static `UserRecordAccess` with bound User and record Ids in a same-entry helper, Boolean read/edit fields, and DML in `runAs` on Case and Lead. The local control checks the inserted record. The archived outcomes only carry the first 12 characters of the Lead Id. A round trip must carry the inserted Id independently in both outcomes to distinguish the wrong Lead. |
| Anonymous access delimiter | The synchronous anonymous entry uses a saved helper at the row API. The access lookup uses static `UserRecordAccess`, bound User and Order Ids, five Boolean access fields and a String access level. At APIs 50.0–66.0, the saved assertion (C:894–910) reports `false,"Transfer"` and the anonymous capture (C:170013–170029) reports `true,"All"`. At APIs 67.0–68.0, both routes (C:911–912 and C:170030–170031) report `true,"All"`. internal/apextest/testdata/conformance/ura_direct_anonymous/native-route-grid.tsv:2–20 and internal/apextest/testdata/conformance/g3fix_ledger/g3fix-060-boundaries.tsv:2–20 give pre-escape assertion and raw debug twins. Raw Salesforce logs encode both literal pipes and literal entities as `&#124;`. The archived comparands need their own structured or pre-escape outputs to establish delimiter equality. |
| Decimal cause split | C:1–19 and the historical rows cited above establish both diagnostics for the consumed Decimal expression. The remaining exact comparison is the two different causes in the *same* saved binding. An instrumented repeat would need to distinguish the underlying failure conditions without changing the expression or using the incident number as a proxy. |
| Permission-inventory checksum | C:29166–29184 and C:37431–37449 are synchronous saved entry/helper sweeps at 50.0–68.0. internal/apextest/testdata/conformance/g3fix_ledger/g3fix-049.tsv:4 is U0317 at 51.0. `docs/native-evidence/permission_set_inventory/g3fix-079.md:30–37` documents the CPU-sensitive checksum. The same saved source, principal, org shape and REST API need complete inventory rows and separately recorded CPU/heap values. The opaque checksums cannot establish row equality. |
| Platform-event clock | Saved `@IsTest`. Publish and explicit test event delivery precede a static subscriber-record query with no bind. C:103703–103719 at APIs 50.0–66.0 emit the generated DateTime timestamp with a User lookup and Text field. C:103720–103721 at APIs 67.0–68.0 report `System.QueryException` with `debug: []`. The two literal matches in the replay are query failures. Clock samples for the timestamp-producing executions are absent. Retain the literal time differences. |

## Unassigned BusinessLicenseApplication record type

Captured shape: a Developer scratch definition with the `RecordTypes` feature,
no deployed profile, and a BusinessLicenseApplication record type that no
assigned permission set grants. In that shape, at Apex APIs 50.0–68.0, the
record type is not the running user's. Project setup marks such record types
(`scratchUngrantedRecordTypes` object metadata). The rule has three parts:

- Describe, the SOQL formula reader and the omitted-RecordTypeId default treat
  them as unavailable when any Apex in the running chain is at 50.0–68.0: the
  anonymous entry, a saved caller on the stack, or the current code. A 49.0
  Queueable run by `Test.stopTest()` in a 68.0 test is inside that chain.
- Once a describe in a transaction has reported them unavailable, later
  describes in that transaction do too, even from an all-49.0 chain. Only a
  describe sets this.
- An insert or update that names one checks it as unavailable only when every
  Apex in the chain is at 50.0–68.0. A 68.0 class called from 49.0 anonymous
  Apex inserts and updates with it.

Native rows:

| Route | Evidence | Explicit RecordTypeId | Omitted RecordTypeId |
| --- | --- | --- | --- |
| Anonymous Apex calling a class, 50.0–68.0 | internal/apextest/testdata/conformance/standard_recordtype_unassigned/org.tsv | `Category=License` at 50.0–66.0; INVALID_CROSS_REFERENCE_KEY on RecordTypeId at 67.0–68.0 | REQUIRED_FIELD_MISSING [Category] |
| Top-level anonymous, 50.0–68.0 (insert, `Database.insert(b)`, `Database.insert(b, false)`, `insert as user`, explicit Category) | internal/apextest/testdata/conformance/standard_recordtype_routes/org.tsv | INVALID_CROSS_REFERENCE_KEY at every API | REQUIRED_FIELD_MISSING [Category]; with Category given, RecordTypeId stays null |
| `@IsTest` and an Account after-insert trigger, 50.0–68.0 | same | `Category=License` at 50.0–66.0; INVALID_CROSS_REFERENCE_KEY at 67.0–68.0 (`insert as user`: every API) | REQUIRED_FIELD_MISSING [Category]; with Category given, RecordTypeId stays null and `$RecordType.DeveloperName` is empty |
| Update of an application to RT | same | top-level anonymous (every API) and `@IsTest` at 67.0–68.0: INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY, invalid record type; `@IsTest` at 50.0–66.0: updated | — |
| `Schema.RecordTypeInfo` | same | RT `isAvailable()` false, Master the default, on both routes at every API | — |
| Mixed versions: anonymous 68.0 calling a 49.0 and a 68.0 class (both orders); anonymous 49.0 calling a 68.0 class | internal/apextest/testdata/conformance/standard_recordtype_mixed_api/org.tsv | `isAvailable()` false in both classes, either order | REQUIRED_FIELD_MISSING [Category] |
| Anonymous 49.0 calling a 68.0 class: insert with RT, update to RT, describe in the 68.0 class then the 49.0 class | same | `Category=License`; `updated`; `isAvailable()` false\|false | — |
| `@IsTest` 68.0 enqueuing a 49.0 Queueable, run by `Test.stopTest()` | same | `isAvailable()` false in the job | — |
| `@IsTest` 49.0: describe in the 68.0 class, then the 49.0 class; or then a 49.0 Queueable run by `Test.stopTest()` | same | `isAvailable()` false\|false; false in the job | — |
| Explicit null RecordTypeId, anonymous 68.0 calling a 68.0 class | same | RecordTypeId stays null; the `RtDev__c` read fails with "No such column" (FLS, not modeled) | — |

Not captured, so kept at the merge-base behavior: anonymous 68.0 calling a
49.0 class that inserts or updates with RT (accepted); anonymous 49.0 calling
the 49.0 class before the 68.0 class (the 49.0 describe stays available); a
later omitted-RecordTypeId insert or formula read from an all-49.0 chain after
a 68.0 describe; a chain entirely below 50.0, another
edition, a scratch definition without `RecordTypes`, any deployed profile
(visible or hidden), upsert, REST and Flow. An assigned permission set that
grants RT makes it available (standard_recordtype_picklist_default rows).
The formula and FLS differences on `RtDev__c` (a field no profile grants) are
not modeled; see the conformance test.

## Search coverage

Searched the repository's conformance `org.tsv` rows and their historical
native controls, the complete C file at all 19 APIs, the working host's
captures and evidence index, the mirrored capture-host rows and replays,
and the laptop's mirrored coordination and gate artifacts. The local gate
replay files were also searched. Direct SSH to both remote capture hosts and
the laptop denied authentication. One remote capture host had no accessible
mirror. The cases above describe evidence absent from the accessible stores.
The missing fold25 assignment roster for U0408 and the second U0077 key is a
coordination input rather than a native capture.
