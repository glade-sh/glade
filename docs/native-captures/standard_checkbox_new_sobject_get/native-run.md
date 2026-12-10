# Unsaved Product2 checkbox clones

The fixture is `internal/apextest/testdata/conformance/standard_checkbox_new_sobject_get`. Its saved Apex method `StdCheckboxProbeTest.clone` reads `IsActive` from a cloned, unsaved Product2 by dot access and by `SObject.get`. It also reads the field by `get` on a clone constructed through `Schema.SObjectType.newSObject`.

The first 16 observations in `clone/org.tsv` retain the complete named-test outcomes from `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`, `grid-retriage-int6/chunks/chunk-09.jsonl`, lines 2909–2924. They cover APIs 50–61 and 63–66.

The original named-test captures at APIs 62 and 67 preserve the ordered JSON payload in the fixture's `org.tsv`, lines 9 and 23. The two rows added to `clone/org.tsv` use those payloads verbatim. Their saved-test envelopes use the method's literal `OBSERVED|clone|` assertion and the failure status, exception type and prefix observed in the full captures.

On December 3, 2026 UTC, a fresh Developer scratch org received the two repository Apex classes at API 68.0. A Tooling API query verified the saved bodies and API versions. Salesforce ran the named test through the version oracle's `run_test` routine. The complete API 68.0 assertion in `clone/org.tsv` records false for the dotted read and null for both dynamic reads. The scratch org was deleted and its Dev Hub reported its status as Deleted.
