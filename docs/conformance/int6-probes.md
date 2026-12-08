# INT6 neighbor probe conformance

Glade replayed the captured Salesforce operations against candidate `761a77253f5ec15e63ba0d44626e6fd08b963228`.
The captures are from `7ad7975c0a5a85175b8a460141e777f371c963cb` under `archived-advisor/oracle/neighbor-probes-int6/results/`.
Source fixtures came from the RV design at `d5b4d3b8a7ec44afbcc1ca76c99b27642d4a8c8a`, the advisor design at `a7c424a781119bb8c5fd504db16bccce7d5adf4d`, and the capture branch for the diagnostic and heap reruns.

Passing rows retain the matching `org.tsv` lines under `internal/gladecli/testdata/conformance/int6-probes/`. The aggregate tables identify the rows and the per-request captures identify the phase and outcome. Some aggregate `compile-error` labels represent successful anonymous execution or a runtime exception.
The fixture manifest records the source route and API. Some named probes captured only the test-method outcome. Deployment comparisons use the diagnostic observation recorded in the row. The residue column records scratch-org cleanup.

The Approval review rerun covers both generic SObject list overloads in saved Administrator tests at APIs 50.0 through 68.0 and in Execute Anonymous at APIs 50.0, 62.0, 67.0, and 68.0. Both routes report `System.TypeException` with `Unexpected list type: SObject` when the preference is unset. Six supplemental saved rows and eight anonymous rows sit outside the original capture totals below, along with six WhatId rows at APIs 58.0 and 59.0 and four trigger DML control rows.

| Area | Replayed | Imported | Matched on candidate | Fixed | Divergent |
| --- | ---: | ---: | ---: | ---: | ---: |
| Approval | 318 | 318 | 121 | 197 | 0 |
| Commerce | 19 | 19 | 19 | 0 | 0 |
| Diagnostics | 95 | 46 | 46 | 0 | 49 |
| Email | 304 | 285 | 209 | 76 | 19 |
| Events | 50 | 47 | 47 | 0 | 3 |
| Heap | 381 | 230 | 230 | 0 | 151 |
| Schema | 74 | 74 | 56 | 18 | 0 |
| Sharing | 12 | 12 | 12 | 0 | 0 |
| SOQL | 460 | 307 | 307 | 0 | 153 |
| **Total** | 1713 | 1338 | 1047 | 291 | 375 |

Skipped 16 Salesforce internal-error rows and one failed heap request at API 63. The RV and design README failures with no captured rows were also skipped.

## DIVERGENCES

Each API in the table identifies a replayed row. The owner locations are starting points for investigation.

### Diagnostics

| Capture | Probe | API versions | Difference | Suspected owner |
| --- | --- | --- | --- | --- |
| rv | `rv-cli-fileevent-dead-branch--anonymous-reject` | 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | Glade returns the diagnostic text without the captured compiler coordinates | `internal/gladecli/cli.go:2872` |
| rv | `rv-cli-list-add-dead-branch--anonymous-reject` | 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | Anonymous collection or method diagnostic differs | `internal/gladecli/cli.go:2872` |
| rv | `rv-cli-publish-precedence--direct-blocking-reject` | 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | Anonymous collection or method diagnostic differs | `internal/gladecli/cli.go:2872` |
| rv | `rv-cli-publish-precedence--direct-publish-reject` | 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | Glade returns the diagnostic text without the captured compiler coordinates | `internal/gladecli/cli.go:2872` |
| rv | `rv-vf-named-include-after-malformed-edit--missing-control--api-59` | 59.0 | Glade returns the diagnostic text without the captured compiler coordinates | `internal/gladecli/cli.go:2872` |
| rv | `rv-vf-named-include-after-malformed-edit--missing-control--api-67` | 67.0 | Glade returns the diagnostic text without the captured compiler coordinates | `internal/gladecli/cli.go:2872` |
| design-a7c424 | `int6-r4g1-guided-final-11--nested` | 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0, 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | Nested static Aura method diagnostics differ | `internal/sema/declaration_contracts.go:214` |
| design-a7c424 | `int6-rv-pfr5g8-04--enum-key-control` | 60.0, 61.0 | The Tooling response reports the enum-key diagnostic at a different position | `internal/server/composite_handlers.go:219` |
| diag66 | `int6-pfg2-guided-final-09` | 66.0, 67.0 | Saved compile diagnostic differs | `internal/sema/query_with_binds_diagnostic.go:19` |
| diag66 | `int6-pfg2-guided-final-10` | 66.0 | Override visibility diagnostics differ | `internal/sema/sema_checks.go:3591` |

### Email

| Capture | Probe | API versions | Difference | Suspected owner |
| --- | --- | --- | --- | --- |
| design-a7c424 | `int6-rv-r4g1s1-last-17--generic-user-list` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0, 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | The native method passed. Glade reports the EmailHeader overload for a generic user list as unsupported. | `internal/vm/dml_runtime.go:824` |

### Events

| Capture | Probe | API versions | Difference | Suspected owner |
| --- | --- | --- | --- | --- |
| rv | `rv-pe07-order--control-filteredStop--api-68` | 68.0 | The native method passed. Glade reported missing ElementLog__c.Phase__c when the test queried delivery markers. | `internal/vm/async_platform_runtime.go:40` |
| rv | `rv-pe07-order--main--api-68` | 68.0 | The native method passed. Glade reported missing ElementLog__c.Phase__c when the test queried delivery markers. | `internal/vm/async_platform_runtime.go:40` |
| rv | `rv-pe07-order--pe07Deliver--api-68` | 68.0 | The native method passed. Glade reported missing ElementLog__c.Phase__c when the test queried delivery markers. | `internal/vm/async_platform_runtime.go:40` |

### Heap

| Capture | Probe | API versions | Difference | Suspected owner |
| --- | --- | --- | --- | --- |
| heap-rerun | `int6-cxx-heap-asyncblob-03` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0, 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | Heap or PDF observation differs. At API 50.0 Salesforce logged `12;958` and Glade logged `24;950`. | `internal/vm/control_flow.go:328` |
| heap-rerun | `int6-cxx-heap-asyncblob-04` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0, 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | Heap or PDF observation differs. At API 50.0 Salesforce logged `(12, 12, 958, 958)` and Glade logged `(22, 20, 950, 950)`. | `internal/vm/control_flow.go:328` |
| heap-rerun | `int6-cxx-heap-asyncblob-05` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0, 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | Heap or PDF observation differs. At API 50.0 Salesforce logged `(12, 958);(0, 969);(0, 789)` and Glade logged `(24, 950);(24, 956);(24, 803)`. | `internal/vm/control_flow.go:328` |
| heap-rerun | `int6-cxx-heap-hosted-01` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0, 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | Heap or PDF observation differs. At API 50.0 Salesforce logged `(20, 20, 1, 1)` and Glade logged `(58, 62, 1, 1)`. | `internal/vm/control_flow.go:328` |
| heap-rerun | `int6-cxx-heap-hosted-03` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0, 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | Heap or PDF observation differs. At API 50.0 Salesforce logged `(991, 1050, 1058, 1066)` and Glade logged `(8, 204, 202, 50)`. | `internal/vm/control_flow.go:328` |
| heap-rerun | `int6-cxx-heap-hosted-05` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0, 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | Heap or PDF observation differs. At API 50.0 Salesforce logged `(12, 8);true` and Glade logged `(33, 38);true`. | `internal/vm/control_flow.go:328` |
| heap-rerun | `int6-cxx-heap-hosted-06` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0, 62.0, 64.0, 65.0, 66.0, 67.0, 68.0 | Heap or PDF observation differs. At API 50.0 Salesforce logged `(127, 379);START_OBJECT` and Glade logged `(1017, 61);START_OBJECT`. | `internal/vm/control_flow.go:328` |
| heap-rerun | `int6-cxx-heap-hosted-07` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0, 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | Heap or PDF observation differs. At API 50.0 Salesforce logged `(1023, 8, 1031);true;(1024, -1023, 1);true;(1025, -1024, 1);true` and Glade logged `(1023, 1041, 1045);true;(1024, 1042, 1046);true;(1025, 1043, 1047);true`. | `internal/vm/control_flow.go:328` |

### SOQL

| Capture | Probe | API versions | Difference | Suspected owner |
| --- | --- | --- | --- | --- |
| design-a7c424 | `int6-pfg2-guided-final-14--child-only-anonymous` | 50.0 | SOQL compiler excerpt, caret, or position differs | `internal/sema/sema_checks.go:1641` |
| design-a7c424 | `int6-pfg2-guided-final-14--child-only-trigger` | 50.0 | SOQL compiler excerpt, caret, or position differs | `internal/sema/sema_checks.go:1641` |
| design-a7c424 | `int6-r4g1-guided-final-16--child-projection-saved` | 50.0 | SOQL compiler excerpt, caret, or position differs | `internal/sema/sema_checks.go:1641` |
| design-a7c424 | `int6-r4g1-guided-final-16--later-root-line-saved` | 50.0 | SOQL compiler excerpt, caret, or position differs | `internal/sema/sema_checks.go:1641` |
| design-a7c424 | `int6-rv-pfr5g7-10--dynamic-anonymous` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 63.0, 64.0, 65.0, 66.0 | SOQL access-mode, projection, or runtime marker differs | `internal/vm/soql_runtime.go:188` |
| design-a7c424 | `int6-rv-pfr5g7-10--inline-saved` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 63.0, 64.0, 65.0, 66.0 | SOQL access-mode, projection, or runtime marker differs | `internal/vm/soql_runtime.go:188` |
| design-a7c424 | `int6-rv-pfr5g7-11--getQueryLocatorWithBinds-SYSTEM_MODE-anonymous` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | SOQL access-mode, projection, or runtime marker differs | `internal/vm/soql_runtime.go:188` |
| design-a7c424 | `int6-rv-pfr5g7-11--getQueryLocatorWithBinds-USER_MODE-anonymous` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | SOQL access-mode, projection, or runtime marker differs | `internal/vm/soql_runtime.go:188` |
| design-a7c424 | `int6-rv-pfr5g7-11--queryWithBinds-USER_MODE-anonymous` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 62.0, 63.0, 64.0, 65.0, 66.0, 67.0, 68.0 | SOQL access-mode, projection, or runtime marker differs | `internal/vm/soql_runtime.go:188` |
| design-a7c424 | `int6-rv-pfr5g8-10--other-alias` | 67.0, 68.0 | Tooling response fields or compiler position differ | `internal/server/composite_handlers.go:219` |
| design-a7c424 | `int6-rv-pfr5g8-10--other-field` | 67.0, 68.0 | Tooling response fields or compiler position differ | `internal/server/composite_handlers.go:219` |
| design-a7c424 | `int6-rv-pfr5g8-10--other-relationship--api-67` | 67.0 | Tooling response fields or compiler position differ | `internal/server/composite_handlers.go:219` |
| design-a7c424 | `int6-rv-pfr5g8-10--system-mode` | 67.0, 68.0 | Tooling response fields or compiler position differ | `internal/server/composite_handlers.go:219` |
| design-a7c424 | `int6-rv-r4g1s1-last-10--Case-missing-anonymous` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0 | Polymorphic Owner deserialization or JSON marker differs | `internal/vm/json_runtime.go:3066` |
| design-a7c424 | `int6-rv-r4g1s1-last-10--Case-missing-saved` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0 | Polymorphic Owner deserialization or JSON marker differs | `internal/vm/json_runtime.go:3066` |
| design-a7c424 | `int6-rv-r4g1s1-last-10--Task-Account-anonymous` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0 | Polymorphic Owner deserialization or JSON marker differs | `internal/vm/json_runtime.go:3066` |
| design-a7c424 | `int6-rv-r4g1s1-last-10--Task-missing-anonymous` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0 | Polymorphic Owner deserialization or JSON marker differs | `internal/vm/json_runtime.go:3066` |
| design-a7c424 | `int6-rv-r4g1s1-last-10--Task-missing-saved` | 50.0, 51.0, 52.0, 53.0, 54.0, 55.0, 56.0, 57.0, 58.0, 59.0, 60.0, 61.0 | Polymorphic Owner deserialization or JSON marker differs | `internal/vm/json_runtime.go:3066` |
