# Post-launch API version recapture

The selection uses the conformance fixtures at commit `52f94eacf4a1f11157ae78ca13367deae4ae75e3`. The candidates were the 702 original tables without an API-version column. Each Go test counts once per original file it cites, including shared fixture readers and comments that identify a specific table or row. Reading project metadata alone does not cite an observation table. Files with equal counts are ordered by repository path.

The capture range is Salesforce API 50.0 through 68.0, inclusive. Each observation records its API. A metadata deployment rejection records the Salesforce diagnostics for that API.

The selection manifest names every citing test and identifies the versioned evidence. [Selection manifest](../native-captures/post-cap-noversion/selection.tsv)

| Go tests | Original fixture |
| ---: | --- |
| 10 | [internal/apextest/testdata/conformance/scale_zero_number/native/api62/anonymous/org.tsv](../../internal/apextest/testdata/conformance/scale_zero_number/native/api62/anonymous/org.tsv) |
| 10 | [internal/apextest/testdata/conformance/scale_zero_number/native/api62/istest/org.tsv](../../internal/apextest/testdata/conformance/scale_zero_number/native/api62/istest/org.tsv) |
| 10 | [internal/apextest/testdata/conformance/scale_zero_number/native/api67/anonymous/org.tsv](../../internal/apextest/testdata/conformance/scale_zero_number/native/api67/anonymous/org.tsv) |
| 10 | [internal/apextest/testdata/conformance/scale_zero_number/native/api67/istest/org.tsv](../../internal/apextest/testdata/conformance/scale_zero_number/native/api67/istest/org.tsv) |
| 10 | [internal/apextest/testdata/conformance/scale_zero_number/native/api68/anonymous/org.tsv](../../internal/apextest/testdata/conformance/scale_zero_number/native/api68/anonymous/org.tsv) |
| 10 | [internal/apextest/testdata/conformance/scale_zero_number/native/api68/istest/org.tsv](../../internal/apextest/testdata/conformance/scale_zero_number/native/api68/istest/org.tsv) |
| 8 | [internal/dml/testdata/conformance/flow_value_boundaries/api67/org.tsv](../../internal/dml/testdata/conformance/flow_value_boundaries/api67/org.tsv) |
| 7 | [internal/apextest/testdata/conformance/callout_uncommitted_work/native/api62/anonymous/org.tsv](../../internal/apextest/testdata/conformance/callout_uncommitted_work/native/api62/anonymous/org.tsv) |
| 7 | [internal/apextest/testdata/conformance/callout_uncommitted_work/native/api67/anonymous/org.tsv](../../internal/apextest/testdata/conformance/callout_uncommitted_work/native/api67/anonymous/org.tsv) |
| 6 | [internal/apextest/testdata/conformance/callout_uncommitted_work/native/api62/istest/org.tsv](../../internal/apextest/testdata/conformance/callout_uncommitted_work/native/api62/istest/org.tsv) |
| 6 | [internal/apextest/testdata/conformance/callout_uncommitted_work/native/api67/istest/org.tsv](../../internal/apextest/testdata/conformance/callout_uncommitted_work/native/api67/istest/org.tsv) |
| 6 | [internal/apextest/testdata/conformance/custom_metadata_namespace/native/api62/org.tsv](../../internal/apextest/testdata/conformance/custom_metadata_namespace/native/api62/org.tsv) |
| 6 | [internal/apextest/testdata/conformance/custom_metadata_namespace/native/api67/org.tsv](../../internal/apextest/testdata/conformance/custom_metadata_namespace/native/api67/org.tsv) |
| 6 | [internal/apextest/testdata/conformance/org_commerce_family/org.tsv](../../internal/apextest/testdata/conformance/org_commerce_family/org.tsv) |
| 6 | [internal/dml/testdata/conformance/flow_text_email/api62/org.tsv](../../internal/dml/testdata/conformance/flow_text_email/api62/org.tsv) |
| 6 | [internal/dml/testdata/conformance/flow_text_email/api67/org.tsv](../../internal/dml/testdata/conformance/flow_text_email/api67/org.tsv) |
| 6 | [internal/dml/testdata/conformance/flow_value_boundaries/api62/org.tsv](../../internal/dml/testdata/conformance/flow_value_boundaries/api62/org.tsv) |
| 6 | [internal/dml/testdata/conformance/flow_value_boundaries/integer_errors/api67/org.tsv](../../internal/dml/testdata/conformance/flow_value_boundaries/integer_errors/api67/org.tsv) |
| 5 | [internal/apextest/testdata/conformance/custom_metadata_namespace/native/api68/org.tsv](../../internal/apextest/testdata/conformance/custom_metadata_namespace/native/api68/org.tsv) |
| 5 | [internal/apextest/testdata/conformance/platform_event_flow_elements/native/api62/org.tsv](../../internal/apextest/testdata/conformance/platform_event_flow_elements/native/api62/org.tsv) |
| 5 | [internal/apextest/testdata/conformance/platform_event_flow_elements/native/api67/org.tsv](../../internal/apextest/testdata/conformance/platform_event_flow_elements/native/api67/org.tsv) |
| 5 | [internal/apextest/testdata/conformance/platform_transaction_paths/cdc/api62/native/anonymous/org.tsv](../../internal/apextest/testdata/conformance/platform_transaction_paths/cdc/api62/native/anonymous/org.tsv) |
| 5 | [internal/apextest/testdata/conformance/platform_transaction_paths/cdc/api62/native/istest/org.tsv](../../internal/apextest/testdata/conformance/platform_transaction_paths/cdc/api62/native/istest/org.tsv) |
| 5 | [internal/apextest/testdata/conformance/platform_transaction_paths/cdc/api67/native/anonymous/org.tsv](../../internal/apextest/testdata/conformance/platform_transaction_paths/cdc/api67/native/anonymous/org.tsv) |
| 5 | [internal/apextest/testdata/conformance/platform_transaction_paths/cdc/api67/native/istest/org.tsv](../../internal/apextest/testdata/conformance/platform_transaction_paths/cdc/api67/native/istest/org.tsv) |
| 5 | [internal/apextest/testdata/conformance/upsert_duplicate_native/api62/istest/org.tsv](../../internal/apextest/testdata/conformance/upsert_duplicate_native/api62/istest/org.tsv) |
| 5 | [internal/apextest/testdata/conformance/upsert_duplicate_native/api67/istest/org.tsv](../../internal/apextest/testdata/conformance/upsert_duplicate_native/api67/istest/org.tsv) |
| 5 | [internal/vm/testdata/conformance/cpu_time/native/api62/org.tsv](../../internal/vm/testdata/conformance/cpu_time/native/api62/org.tsv) |
| 5 | [internal/vm/testdata/conformance/cpu_time/native/api67/org.tsv](../../internal/vm/testdata/conformance/cpu_time/native/api67/org.tsv) |
| 4 | [internal/apextest/testdata/conformance/callout_uncommitted_work/boundaries/native/api62/istest/org.tsv](../../internal/apextest/testdata/conformance/callout_uncommitted_work/boundaries/native/api62/istest/org.tsv) |
| 4 | [internal/apextest/testdata/conformance/callout_uncommitted_work/boundaries/native/api67/istest/org.tsv](../../internal/apextest/testdata/conformance/callout_uncommitted_work/boundaries/native/api67/istest/org.tsv) |
| 4 | [internal/apextest/testdata/conformance/change_event_describe/native/api62/anonymous/org.tsv](../../internal/apextest/testdata/conformance/change_event_describe/native/api62/anonymous/org.tsv) |
| 4 | [internal/apextest/testdata/conformance/change_event_describe/native/api67/anonymous/org.tsv](../../internal/apextest/testdata/conformance/change_event_describe/native/api67/anonymous/org.tsv) |
| 4 | [internal/apextest/testdata/conformance/change_event_objects/native/api62/istest/org.tsv](../../internal/apextest/testdata/conformance/change_event_objects/native/api62/istest/org.tsv) |
| 4 | [internal/apextest/testdata/conformance/change_event_objects/native/api67/istest/org.tsv](../../internal/apextest/testdata/conformance/change_event_objects/native/api67/istest/org.tsv) |
| 4 | [internal/apextest/testdata/conformance/dml_policies/native/api62/istest/org.tsv](../../internal/apextest/testdata/conformance/dml_policies/native/api62/istest/org.tsv) |
| 4 | [internal/apextest/testdata/conformance/dml_policies/native/api67/istest/org.tsv](../../internal/apextest/testdata/conformance/dml_policies/native/api67/istest/org.tsv) |
| 4 | [internal/apextest/testdata/conformance/platform_transaction_paths/assignment_rules/api62/native/anonymous/org.tsv](../../internal/apextest/testdata/conformance/platform_transaction_paths/assignment_rules/api62/native/anonymous/org.tsv) |
| 4 | [internal/apextest/testdata/conformance/platform_transaction_paths/assignment_rules/api62/native/istest/org.tsv](../../internal/apextest/testdata/conformance/platform_transaction_paths/assignment_rules/api62/native/istest/org.tsv) |
| 4 | [internal/apextest/testdata/conformance/platform_transaction_paths/assignment_rules/api67/native/anonymous/org.tsv](../../internal/apextest/testdata/conformance/platform_transaction_paths/assignment_rules/api67/native/anonymous/org.tsv) |

## Open items

- W06 has distinct named-test and Metadata API 68.0 validation outcomes. The Developer + CDC named-test route returns HTTP 204 through API 59.0. Validation with matching test and helper source versions 50.0 or 59.0 reports pending work. The validation executor remains open. [Native controls](../../internal/apextest/testdata/conformance/callout_uncommitted_work/native/rollback_controls/observations.tsv)
