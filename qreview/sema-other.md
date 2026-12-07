# Semantic analysis P1 follow-up on fold25

Base commit `481bd978734143cf23a5b74ae4d25d65e2d151eb`. The regression tests and pending-capture probes ran against this base before the fixes. Seven fixes were carried forward from `f9dbbe734db02ce2e901948a988d05f4b6bf62a4`.

| P1 row | Outcome |
| --- | --- |
| 1 | FIXED (`TestChangeEventAnalysisPreservesSharingReasons`). Merging case-insensitive object definitions preserves the caller's sharing-reason array. |
| 2 | FIXED (`TestExecHistoricalFieldGateUsesCapturedSource`, `TestExecHistoricalFieldGateUsesCapturedDependencyChain`). Both diagnostics and transitive class references use the generation loaded for execution. |
| 3 | NOT-REPRODUCED. On fold25, `TestProjectSymbolFilesWithManySiblingProjects` passed in 1.02 s against its 30 s deadline. The base already reuses its namespace resolver in both source-selection passes. |
| 5 | FIXED (`TestObjectPermissionsHistoricalFieldVisibility`). Static field tokens and inline SOQL reject `PermissionsViewAllFields` before its API 63 introduction. |
| 10 | NEEDS-CAPTURE. At API 62 the direct return passed. The local, argument and cast failed. Existing tests require rejection of the method argument and direct initialization. The exact probes below cover the disputed conversions. |
| 11 | FIXED (`TestTriggerKnowledgeDataCategoryGroup`). The project query check now resolves missing groups in trigger sources as well as classes. |
| 12 | FIXED (`TestSavedIterableInstanceofPlatformQualification`). The qualified platform interface gets the saved-class diagnostic. The bare name respects project and nested type shadowing. |
| 13 | FIXED (`TestCollatorSortInSavedTestHelper`, `TestCollatorSortSavedTestHelper`). The captured API 59 saved-test sort compiles and runs in a helper in the same component. |
| 15 | FIXED (`TestHistoricalSiteURLAssignmentWithComments`). Comments preserve the API 29 Site URL assignment's compilation result. The existing historical scope tests still apply. |
| 16 | NEEDS-CAPTURE. Both the API 62 parameterized method and the API 56 zero-argument method compiled on the base. Existing semantic and CLI assertions explicitly require those results. |

## Pending Salesforce probes

The row 5 test checks the unqualified query's error code and field span, and compares its saved-class metadata presentation with the missing-column message. The integrated field gate also rejects object-qualified projections. Raw semantic diagnostics at APIs 50 and 55 use the local unknown-field wording. Extending API 62's exact excerpt and caret handling to earlier versions would require a change to the protected `internal/sema/sema_checks.go`.

For row 13, `TestCollatorSortKeepsBaselineAcrossVersions` and `TestCollatorSortUncapturedSavedCallsKeepBaseline` constrain other versions and receiver types. For row 15, `TestHistoricalSiteURLUncapturedNeighbors` requires the standalone call and the static owner method to be rejected at API 29. The regression covers comments in the captured assignment.

For row 10, deploy each of these method bodies independently in the API 62.0 class below. Record the compilation outcome and diagnostic for each. The checked-in payment flow capture covers response identity in a saved test. `TestPaymentFlowUncapturedUseShapes` requires the method argument to fail in a saved test, and `TestPaymentFlowUncapturedInitializerAndContextShapes` requires direct initialization to fail. A shared interface relationship affects both assertions.

```apex
public class Probe {
    public static commercepayments.GatewayResponse identity(commercepayments.GatewayResponse g) {
        return g;
    }
    public static commercepayments.GatewayResponse run(commercepayments.SaleResponse r) {
        return r;
    }
}
```

| Body of `run` | Base result |
| --- | --- |
| `return r;` | Compiled |
| `commercepayments.GatewayResponse g = r; return g;` | GLADESEMA018 |
| `return identity(r);` | GLADESEMA009 |
| `return (commercepayments.GatewayResponse)r;` | GLADESEMA019 |

Also deploy the two saved-test controls at API 62.0, one method body per deployment.

```apex
@IsTest private class Probe {
    static void take(commercepayments.GatewayResponse g) {}
    @IsTest static void run() {
        commercepayments.SaleResponse r = new commercepayments.SaleResponse();
        take(r);
    }
}
```

The second body is `commercepayments.GatewayResponse g = new commercepayments.SaleResponse();`.

For row 16, deploy this saved class at API 62.0 and record the diagnostic and its position. `TestAuraEnabledScopeOnlyWithMethodParametersRetainsBase` expressly forbids the annotation error on this source. The checked-in scope-only native rows cover zero-argument methods.

```apex
public class Probe {
    @AuraEnabled(scope='global') public static Integer echo(Integer value) { return value; }
}
```

Separately deploy this class at API 56.0. `TestAuraScopeUncapturedMethodRetainsBase` requires the CLI check to succeed on this source. It failed when the scope-only rule was extended to API 56.

```apex
public class Probe {
    @AuraEnabled(scope='global') public static String probe() { return 'ok'; }
}
```

## Fold25 verification

The merged code at `2c45da9d2bed6e9157ecc68d726e66fe4b22a7e6` includes the seven concurrent fold25 regression tests from `9071087c52319829cb3a8c04aa7564604d0b2878`. All seven test bodies were preserved. The focused run passed across sema, apextest, gladecli, and vm under Go 1.27.4 with CGO enabled. The three protected source files match the pinned base.

- `gofmt -l` on the changed Go files, `git diff --check`, `go build -p 2 ./...`, and `go vet -p 2` on the five touched packages passed.
- The full uncached sObject and sema suites passed. They covered all 35 and 1,760 registered tests respectively, including all 55 sema NativeConformance tests.
- The full uncached CLI suite ran all 1,115 registered tests. All 76 NativeConformance tests passed. One test skipped. Three failed: `TestDocumentedApexExamples` on two org-dependent documentation examples, and `TestTestJSONRowsCapNativeResultMessage` and `TestDevTestAndReportShowKeepFullFailureMessage` on exit code 100 versus 1.
- Repoguard passed 113 of 114 tests. `TestPublicReleaseData` flagged two files whose blobs match the pinned base.
- The full uncached VM suite ran 5,163 tests with the timeout disabled. All 95 NativeConformance tests passed. Eight tests skipped. Four failed: `TestChildRelationshipFilterFeatureListIsComplete`, `TestGlobalDescribeNeighborMatchesBase`, `TestJSONParserDiskCachePayloadIdentity`, and `TestValuePersistedCacheMatchesParent`.
- All eight failures listed above reproduced in focused uncached runs on the pinned base and candidate. The four VM tests produced identical failure output on both checkouts. Repoguard reported the same files and lines. The documented Apex examples failed on the same two rows with the same diagnostics, and both CLI message tests returned 100 where they expected 1.
- The full uncached apextest suite ran with `-p 2 -count=1 -timeout=0` in 16 serial groups. Terminal results matched all 4,112 registered tests exactly once. There were 4,096 passes, 15 skips requiring the optional DataWeave toolchain, and one failure.
- `TestSurfNativeConformance` failed only at `async_options/62.0/as03` and `async_options/67.0/as03`. Both produced a queueable limit exception. The native rows record a duplicate-signature exception and child stack-depth exceptions. Focused, uncached reruns on the pinned base and candidate produced identical output at each API version.
- Across the five touched packages, 1,730 of 1,731 registered NativeConformance tests passed. The single failing test is the SURF test above. The eight VM skips require DataWeave. The CLI skip requires a filesystem with case-equivalent paths. All nine top-level verification failures reproduced on the pinned base.
