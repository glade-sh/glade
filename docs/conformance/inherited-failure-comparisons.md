# Inherited native conformance comparisons

The routing base and starting commit for this review both resolve to
`76142bd7f618efed47f0b79480f661f4468c3025`. Earlier reviews used their own
merge bases. The historical comparisons below retain those revisions when
the archive identifies them. A neighboring control establishes only the
route and source it exercises.

## Heap and captured fixtures

- **G02684.** The original heap export at
  `a0b394d0d91072c5ae9b450d85b7d65d4788b6cc` has the same files as the
  routing base. `heap/cases.tsv` invokes `CapHeap68.runAsync()` once and
  `CapHeap67.runAsync()` once before `HEAP-READ`. The corresponding native
  observation has two `async68` rows and one `async67` row. The additional
  API 68 enqueue or initial record state is required to reproduce the archived
  count. The archive also records byte-level heap differences.
  [Capture plan](../../internal/apextest/testdata/conformance/api68_native/heap/cases.tsv)
  · [Native result](../../internal/apextest/testdata/conformance/api68_native/heap/org.tsv#L8)
- **G00101.** The recorded Enterprise Account comparison concerns committed
  `Industry` and `RecordTypeId` through serve, in-memory Tooling, SQLite
  exec/server, DAP and tests. The existing PublicSectorAccess Account capture
  explicitly uses Banking and a record type. The Enterprise insert source,
  profile/default assignments and post-insert query are needed to establish the
  two nulls for that setup.
  [Public-sector control](../../internal/apextest/testdata/conformance/standard_recordtype_picklist_default/org.tsv)
- **G02200, G02201.** The prior review reports three unchanged fixtures and
  36 matching assertion failures across APIs 62.0 and 67.0. The excerpt omits
  the fixture names and the per-API assertion list. The original fixture table
  and revision references are needed to bind this comparison.
- **G03762.** `TestGLADEFixtureReplaceModeClearsPreviousDataAndPersists`,
  `TestGLADEFixtureReplacePersistsAcrossSQLiteRestartAndExport` and
  `TestGLADEFixtureModeValidationUsesSalesforceErrorsAndDoesNotMutate`
  provide named fixture controls. `TestRESTAPIWindowUncapturedDifferential`
  records the API 61.0 ordinary-query 404.
  `TestSOAPApexExecuteAnonymousVersion60AcceptsSource` is the positive
  API 60.0 SOAP control. The exact rejected SOAP body and imported-label
  comparison are needed to bind the remaining results.
  [REST control](../../internal/server/rest_api_window_native_conformance_test.go#L206)

## Conformance baselines

- **G01727, G01992, G02295.** The excerpts omit the reverted failure list,
  the two 19-version probes, and the native fixture behind
  `TestExternalSaveResultNativeConformance`, respectively. The routing tree
  has no declaration of that SaveResult test. The original test bodies,
  assertion output and native rows are needed to reproduce those comparisons.
- **G02000, G03187.** The round-five comparison is recoverable at
  `4946a89e3f316b7f2aded4bcbdf13bf7e7472d05:internal/storage/testdata/whole_org_digest_facets/RUN-FACTS.txt`
  lines 66–71. It names the base and starting revisions, records 108 digest
  matches and identifies the fresh PU REST and Tooling gaps. Fresh PU omitted
  FinanceTransaction and returned REST 404 where native returned 200. At APIs
  62.0 and 67.0 the gated PU describe returned 18 of 55 fields. At API 62.0 the
  four PU Tooling queries returned 404. At APIs 67.0 and 68.0 they omitted six
  finance rows and projected the currencies without native nullability.
  The split follow-up at
  `3ae8f61a523849074f8c29367711132ab13f71a3:internal/storage/testdata/whole_org_digest_facets/RUN-FACTS.txt`
  lines 52–53 records the independent continuation and inventory controls.
  The pinned tree includes the approved REST adjustment
  `d44ea73667e03593fac3239de2e1e1b5602fb5db` and named FinanceTransaction and
  PU currency REST controls. The separate six-finding P0/PU/P11 comparison
  still needs its exact cold and loaded result table.
  [P0, PU and P11 native fixtures](../../internal/apextest/testdata/conformance/standard_describe_profiles)
  · [REST finance controls](../../internal/server/finance_catalog_capture_test.go)
- **G02646.** The original capture at `03c92aa45` supplies
  `PE-SCHEMA-65` and `PE-SCHEMA-66`. The saved API 65.0 class reports the
  event absent. The saved API 66.0 class reports 18 fields, with create and
  query disabled. API 67.0 and 68.0 already had the same event observation.
  The routing base reported the event absent at API 66.0. The restored
  test compares the complete saved-class result, including the other events
  in each row.
  [Native event descriptions](../../internal/apextest/testdata/conformance/api68_native/schema-pe/org.tsv)
- **G01645, G02604.** The matched host record identifies base
  `9326426a6066830ecba3253f7d311f67eb6f7d2b` and fallback
  `eb00ac22e3da7eb9a295ae632eb4a9d25605edf7`. It records 38 identical
  public-data diagnostics and lists the other failures observed on that
  pinned base. Host comparison: `archived-perf-audit/FOLLOWUP-native-test-wall.md:21`
  · pinned failures: `archived-perf-audit/FOLLOWUP-native-test-wall.md:55`

## Grid replays

- **G01177, G02026.** The archived queried custom DateTime comparison is
  `EvtTest.t`, APIs 50.0–66.0, probe
  `remaining-1f0907c3d9a1e40c8f5f4192`. The routing base includes
  `TestQueriedCustomDatetimeListConcatNativeConformance` for all 17 API
  versions. Any residual U0224 pairs need their independent probe/API mapping.
  Classified H3 pairs: `archived-advisor/oracle/grid-int6-families/h3-harness-classified.tsv:398`
- **G02400.** U0317 is the API 51.0
  `IspInventoryTest67.capture_matrix` carrier, ledger status `HARNESS`.
  Same-API native repeats show that CPU measurements alone can change the
  digest. Verification of the literal original digest needs its transaction
  measurements, including CPU and heap.
  [Ledger](../../internal/apextest/testdata/conformance/g3fix_ledger/g3fix-049.tsv#L4)
  · [Native repeat controls](../native-evidence/permission_set_inventory/native-run.md#L69)
- **G01516, G01847, G03474.** The U0077 cluster-to-probe inventory, wave2b
  selection table with the 28 missing native observations, and corpus-smoke
  revision with its Salesforce compilation control are needed to resolve
  these comparisons.

## Ledger and exclusion controls

- **G01971.** The review reports 72 matches and 80 failed callback rows,
  versus 152 HTTP 501s on its base. The 152 rows in
  `async_callback_validation/org.tsv` cover ordinary async Account validation.
  The historical parameterized HTTP fixture and callback replay are separate.
  The retained CLI native finalizer controls document the open Tooling GET
  difference. [Async validation](../../internal/apextest/testdata/conformance/async_callback_validation/org.tsv)
  · [Tooling finalizer split](v040-apiver-gaps.md#L75)
- **G00429.** The checked-in project role source fixture pins RS03 and six
  receipts. The generated-role DML fixture holds 18 shape observations at APIs
  62.0, 67.0 and 68.0. The historic 229-row project-group replay and the
  four-group legacy round trip require their original fixture and assertions.
  [Project role source](../../internal/apextest/testdata/conformance/project_role_source.json)
  · [Generated groups](../../internal/apextest/testdata/conformance/user_role_generated_groups.json)
- **G01814.** Case `R3G3-24_mixed_istest` records the owned Case update and
  `INSUFFICIENT_ACCESS_OR_READONLY` for the hidden Case in partial mode.
  Atomic mode saves neither Case and throws that status. Both rows feed
  `TestDeclaredPrivateCaseDatabaseUpdateNativeConformance`. The historical
  Glade comparison reports a SecurityException and saves neither Case in
  either mode. The routing base includes the fix
  `baf289edcc3223d90fd9c6371b9b5c4f19ae00d1`. Both APIs passed the named
  native comparison in this review.
  [Native partial and atomic results](../../internal/apextest/testdata/conformance/external_user_case_lead_sharing/private_database_update/org.tsv)
- **G01986, G01994.** The direct-ID fixture has Unicode controls at APIs
  50.0–53.0. The precise legacy spelling and operation matrix for ledger 579
  and the two original ledger 2742 items still need their source.
  [Native ID literal controls](../../internal/apextest/testdata/conformance/g2p_id_literals/org.tsv)
- **G02685, G02686.** Both sources are present at
  `2499172c82e77e8196a76f7950ff4de214f2c082` under
  `internal/apextest/testdata/conformance`. `g2p_rest_upsert_id/org.tsv`
  has six single-Account cases per API at 62.0–68.0 with HTTP response and
  before/after records. `g2p_setup_insert/org.tsv` has 495 captured rows.
  The 230 exclusions and 66 differences describe the reviewed selection.
  Test and implementation scope changed in
  `8e6a7bdec123700ecbaa06a1fd3c4ac1426dd88d`. The Account repair in
  `0e8826505` explicitly filters failed rows and publishes valid rows.
  The mixed-DML PermissionSet cases B005, B006 and B010 have a separate
  regression test on the routing base.
  [PermissionSet control](../../internal/vm/anonymous_permissionset_mixed_insert_native_test.go)

## Endpoint and launch controls

- **G00860.** The recorded Salesforce result for two independent transaction
  snapshots is `INVALID_ID_FIELD` across 19 APIs. The earlier replay shared
  an uncommitted tombstone and returned `ENTITY_IS_DELETED`. Reproducing the
  comparison requires the independent-snapshot request sequence and native
  transaction result for each API.
- **G01964.** The positive control is
  `TestApexRestAsyncWritesSurviveRestart` at
  `ef5e6b16a551bb593ddbf042c30f2a0fbb79afda`. The routing base contains
  persistence fix `8321cff9f19acc31a5083feb0c64a842200e25b8`. The original
  six-test list and the pin/base/revert logs are required to identify the
  other failures. [Restart control](../../internal/server/apex_call_async_drain_test.go#L134)
- **G00844.** Launch and attach dispatch through the same launch handler.
  `TestDAPAnonymousNativeAdmission/child-depth` covers API 50.0 depth
  rejection and absence of database creation on rejected launch.
  `TestDAPAnonymousRejectsMissingSQLiteField` covers the complete SQLite
  schema control. Successful dry run can create a database or refresh
  metadata under the documented local contract.
  [DAP admission tests](../../internal/gladecli/dap_anonymous_semantics_test.go)
  · [Dry-run contract](../LOCAL_TESTING.md#L825)
- **G00867.** The current Tooling GET admission window covers APIs 50.0–59.0
  directly. `TestToolingExecuteAnonymousExactChildAliasNativeConformance`
  verifies dispatch on those URLs using the native child-alias diagnostics.
  The saved-class callback observations in the historical review concern
  a different control. [Captured GET control](../../internal/apextest/testdata/conformance/subquery-parent-population/exact-child-alias/org.tsv)
- **G01692.** The source is `p1lfix-cap-apiver-gaps` at
  `74e1c619f462b6eae6262c5100ed36a4a70a311d`. Capture commit
  `18aa974ab40f873512411eb81c4764fa7da5d30c` separates Tooling method
  admission from four-level REST projections. Its rows are under
  `internal/server/testdata/conformance/{tooling-anonymous-method,rest-deep-projections}`.
  The implementation rewrites the Tooling POST route and test transports
  along with the projection behavior.

## Native assertion provenance

- **G01917.** `TestRunDBDescribeObjectJSONIncludesFields` cites the
  captured standard describe catalog and expects Account.OwnerId to reference
  `User`. The correction is
  `64d526dd7258d4a974cb939ddc48036b6e2d83e5`.
  [Account describe control](../../internal/gladecli/cli_test.go#L7388)
- **G03471, G03472, G03786.** The December Iterable fixture gives separate
  Tooling ApexClass creation and deployment controls. The October 9 compiler
  comparison needs its exact class and diagnostic on each route. The October
  9 anonymous FLS comparison needs the same source under both authenticated
  access profiles and the resulting diagnostic. The version gate review
  needs the original versioned construct, project shadow type and API pair.
