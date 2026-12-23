# API 68 query projections: Minimum Access user-mode TYPEOF order

Base: `campaign/rolling-050b` (050b), with the shared helpers of
`api68-query-proj--helpers`. Paths are relative to
`internal/apextest/testdata/conformance/`. The rule is stated on semantic
facts (security mode, profile, field metadata, grant, bind, frame, ownership,
API) and is derived only from native rows in committed `org.tsv` files.
Product code holds no fingerprint, fixture path, hash table or fixture
class name. A shape no native row shows keeps the 050b behavior and is
pinned by a test.

Citation format: `NATIVE <behavior> <path>/org.tsv:<line> <route> <api>`.
`istest` is a saved isolated Apex test.
`query_projection_typeof_restricted/org.tsv` holds the 171 restricted
TYPEOF rows (and the two capture controls) of the 2026-12-17 capture
(`capreq-api68-query-proj`); its Salesforce record ids are replaced by
stable `<id:Object:N>` placeholders.

## Which rows show order

`c11sharing_typeof_custom/org.tsv` serializes `getPopulatedFieldsAsMap`
into a map in key order. The run in its `RUN-FACTS.txt` (APIs 50.0-61.0 and
63.0-66.0) keeps that order: its rows read `What, WhatId, Id`, which is not
sorted. The 62.0, 67.0 and 68.0 rows (lines 2-13), and
`soql_security_q5_c14/org.tsv:4` (62.0), read `Id, What, WhatId` with What
keys `Allowed__c, Id`, which is sorted key order. They show the values but
not the order, so they do not decide T2.

## T2. Minimum Access user-mode TYPEOF order

050b ordered the user-mode Task TYPEOF row of a saved test under runAs
(dynamic `WITH USER_MODE` query, TYPEOF What after Id, no permission-set
override) only for System Administrator. Minimum Access now gets the same
order (Task `What, WhatId, Id`; What `<field>, Id`) only when all of these
hold, as in the cited rows:

- the class API is 50.0-61.0 or 63.0-66.0;
- the query runs in the `@IsTest` method itself (one call frame), not in a
  helper of the same class or in another class;
- `WHERE Id = :x` is the query's only bind and `x` is a local declared `Id`;
- the selected field is a declared Text field: not Email, URL, Phone,
  EncryptedText, AutoNumber, formula, long text, unique, external id or
  required;
- the reader holds read on the field through an active, unmanaged permission
  set assigned directly (no group), not owned by a profile and not a group's
  aggregate set, and visible to the runAs block;
- the reader owns the Task and the target and can read `Task.WhatId`.

The c11 captures use a `without sharing` entry, a private target and one
explicit assignment that includes EditTask. The assertion probes below
cover five variations at APIs 61.0, 63.0 and 66.0.

- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:16 istest 50.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:20 istest 51.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:24 istest 52.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:28 istest 53.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:32 istest 54.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:36 istest 55.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:40 istest 56.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:44 istest 57.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:48 istest 58.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:52 istest 59.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:56 istest 60.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:60 istest 61.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:64 istest 63.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:68 istest 64.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:72 istest 65.0
- NATIVE order-Minimum-Access c11sharing_typeof_custom/org.tsv:76 istest 66.0

Kept at 050b (no row shows the order):

- APIs 62.0, 67.0 and 68.0 (sorted rows above);
- Standard User (`query_projection_typeof_restricted/org.tsv:97-115`
  observe n=0);
- Email, URL and unique Text (`org.tsv:116-172` record
  `No such relation 'What'`); external id, EncryptedText and AutoNumber;
- a String bind (`org.tsv:59-77` record `No such relation 'What'`), a Task
  bind (`org.tsv:78-96` record `Invalid bind expression type of Task for
  column of type Id`) and a literal Id;
- a helper in the same class, a separate utility at the entry API or
  another API;
- a permission set group grant, and a profile-owned set, a group's
  aggregate set or an expired direct assignment beside a group grant;
- a target shared by another owner; any other profile.

### Lookup access

The saved tests in `query_projection_typeof_access` and
`query_projection_typeof_assertions` run `Database.query` inside
`System.runAs` in the isolated test entry. The Minimum Access reader
owns both records. The query selects Id and one TYPEOF What branch on Task
by a local Id with explicit `WITH USER_MODE`. The branch selects a plain
Text field on an activity-enabled custom object. A direct permission set
grants that field. No flow or trigger participates.

With an unreadable `Task.WhatId`, Salesforce raises `System.QueryException`
before returning a row. The observed entry declares `without sharing`, the
target has private sharing and the only explicit grant includes EditTask.
Glade checks the effective read permission
on the relationship's lookup. It uses the native error only in that context
at the six observed APIs. Other unreadable lookups keep the 050b result,
including the original field order.

- NATIVE inaccessible-What query_projection_typeof_access/org.tsv:14 istest 61.0
- NATIVE inaccessible-What query_projection_typeof_access/org.tsv:15 istest 62.0
- NATIVE inaccessible-What query_projection_typeof_access/org.tsv:16 istest 63.0
- NATIVE inaccessible-What query_projection_typeof_access/org.tsv:17 istest 66.0
- NATIVE inaccessible-What query_projection_typeof_access/org.tsv:18 istest 67.0
- NATIVE inaccessible-What query_projection_typeof_access/org.tsv:19 istest 68.0

At the same six APIs, the read-only probe grants read access to the
parent Text field and omits edit access. It catches the exception and
checks the full type and message. The missing lookup produces the
same error whether the parent field is editable or read-only.

- NATIVE LunarReadOnlyParent query_projection_typeof_assertions/org.tsv:2 istest 61.0
- NATIVE LunarReadOnlyParent query_projection_typeof_assertions/org.tsv:3 istest 62.0
- NATIVE LunarReadOnlyParent query_projection_typeof_assertions/org.tsv:4 istest 63.0
- NATIVE LunarReadOnlyParent query_projection_typeof_assertions/org.tsv:5 istest 66.0
- NATIVE LunarReadOnlyParent query_projection_typeof_assertions/org.tsv:6 istest 67.0
- NATIVE LunarReadOnlyParent query_projection_typeof_assertions/org.tsv:7 istest 68.0

### Readable lookup with different grants or sharing

The remaining tests grant read access to `Task.WhatId`. Each changes one
condition from the c11 setup. The earlier export records completion at
six APIs and omits the debug messages. At 61.0, 63.0 and 66.0, the saved
assertion probes check one returned Task and compare both key sequences
and the entire serialized map in Apex.

| Record | Populated field `keySet()` | JSON keys |
| --- | --- | --- |
| Task | `Id, WhatId, What` | `What, WhatId, Id` |
| What | `Id, Note__c` | `Note__c, Id` |

| Variation | Completion rows in `query_projection_typeof_access/org.tsv` | Assertion rows in `query_projection_typeof_assertions/org.tsv` |
| --- | --- | --- |
| Direct grant alongside a permission set group | 2–7 | 8–10 |
| Two direct field grants | 8–13 | 11–13 |
| No EditTask permission in the set | 20–25 | 14–16 |
| Entry declared with sharing | 26–31 | 17–19 |
| ReadWrite target | 32–37 | 20–22 |

These five variants keep the 050b order at all other APIs. Combined
changes also keep the 050b order.

- NATIVE LunarMixedGroup query_projection_typeof_assertions/org.tsv:8 istest 61.0
- NATIVE LunarMixedGroup query_projection_typeof_assertions/org.tsv:9 istest 63.0
- NATIVE LunarMixedGroup query_projection_typeof_assertions/org.tsv:10 istest 66.0
- NATIVE LunarTwoGrants query_projection_typeof_assertions/org.tsv:11 istest 61.0
- NATIVE LunarTwoGrants query_projection_typeof_assertions/org.tsv:12 istest 63.0
- NATIVE LunarTwoGrants query_projection_typeof_assertions/org.tsv:13 istest 66.0
- NATIVE LunarNoEditTask query_projection_typeof_assertions/org.tsv:14 istest 61.0
- NATIVE LunarNoEditTask query_projection_typeof_assertions/org.tsv:15 istest 63.0
- NATIVE LunarNoEditTask query_projection_typeof_assertions/org.tsv:16 istest 66.0
- NATIVE LunarWithSharing query_projection_typeof_assertions/org.tsv:17 istest 61.0
- NATIVE LunarWithSharing query_projection_typeof_assertions/org.tsv:18 istest 63.0
- NATIVE LunarWithSharing query_projection_typeof_assertions/org.tsv:19 istest 66.0
- NATIVE LunarPublic query_projection_typeof_assertions/org.tsv:20 istest 61.0
- NATIVE LunarPublic query_projection_typeof_assertions/org.tsv:21 istest 63.0
- NATIVE LunarPublic query_projection_typeof_assertions/org.tsv:22 istest 66.0

The rule counts grants and does not read what an extra grant contains or
whether the parent field is editable. Three saved probes in
`query_projection_typeof_grants` confirm the ordered projection for grant
contents the earlier rows did not vary:

| Variation | Rows in `query_projection_typeof_grants/org.tsv` |
| --- | --- |
| One direct set with a read-only `Note__c` | 2–5 (50.0, 61.0, 63.0, 66.0) |
| Added group whose only member grants nothing | 6–8 |
| Second direct set with only `Note__c` and object read | 9–11 |

- NATIVE LunarReadOnlyOrder query_projection_typeof_grants/org.tsv:2 istest 50.0
- NATIVE LunarReadOnlyOrder query_projection_typeof_grants/org.tsv:3 istest 61.0
- NATIVE LunarReadOnlyOrder query_projection_typeof_grants/org.tsv:4 istest 63.0
- NATIVE LunarReadOnlyOrder query_projection_typeof_grants/org.tsv:5 istest 66.0
- NATIVE LunarHollowGroup query_projection_typeof_grants/org.tsv:6 istest 61.0
- NATIVE LunarHollowGroup query_projection_typeof_grants/org.tsv:7 istest 63.0
- NATIVE LunarHollowGroup query_projection_typeof_grants/org.tsv:8 istest 66.0
- NATIVE LunarPlainSecond query_projection_typeof_grants/org.tsv:9 istest 61.0
- NATIVE LunarPlainSecond query_projection_typeof_grants/org.tsv:10 istest 63.0
- NATIVE LunarPlainSecond query_projection_typeof_grants/org.tsv:11 istest 66.0

## Not decided by the captures

| Question | Deciding capture |
| --- | --- |
| Order at APIs 62.0, 67.0 and 68.0 | the c11 restricted `typeofAllowed` row with serialized key order kept |
| Order for Standard User | the T2 profile row with one visible Task |
| Order through a helper or utility | `typeof-helper` |
| Order with String or SObject binds | `typeof-string`, `typeof-record` with a fixture whose baseline returns the Task |

## Regression coverage

| Test (`internal/apextest`) | Rule |
| --- | --- |
| `TestRestrictedTypeofProjectionOrder` | T2 native reader at 50.0, 61.0, 63.0 and 66.0; boundaries at 62.0, 67.0, 68.0, field types, profile, grants, ownership, binds and frames |
| `TestC11CustomTypeofAPI68` | T2 serialized order equals the order-preserving native rows byte for byte |
| `TestRestrictedTypeofAccessNativeConformance` | All 36 saved outcomes and the local order of successful queries |
| `TestRestrictedTypeofAssertionsNativeConformance` | Six full lookup diagnostics and fifteen assertions of row count, key iteration and JSON order |
| `TestRestrictedTypeofGrantContentsNativeConformance` | Ten assertions with a read-only parent field, an empty group member or a field-only second set |
| `TestRestrictedTypeofAccessRenamedEntry` | Same denial with changed casing, names, comments and project layout |
| `TestRestrictedTypeofAccessBoundaries` | Unreadable lookup outside the captured APIs, query route, bind, frame or sharing context |
| `TestRestrictedTypeofGrantAPIBoundaries` | Five readable variants at APIs 60.0, 64.0 and 65.0 |
| `TestRestrictedTypeofGrantContextBoundaries` | Typed SOQL with a group, inherited sharing, combined changes and a third direct grant |

Capture requests: `docs/api68/api68-query-proj-typeof-min-access-capture-requests.tsv`.
