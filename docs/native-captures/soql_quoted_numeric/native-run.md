# SOSL filter access

The fixture and observation tables are in `internal/apextest/testdata/conformance/soql_quoted_numeric/`.

The named test `QuotedNumericProbeTest.short_textarea_quoted_sosl` searches Account with a quoted equality filter on the fixture’s optional TextArea field. It sets no fixed search results.

`default-access.tsv` preserves the native method, status, exception type and full assertion message from the default-org captures at source APIs 67.0 and 68.0. The original rows are in commit `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`, file `grid-retriage-int6/chunks/chunk-11.jsonl`, lines 3610 and 3611. The capture records 67.0–68.0 as the differing range.

The original permission-granted capture records a count of zero at APIs 62.0 and 67.0 in `org.tsv`, lines 77 and 221. The capture assignment is documented in `internal/apextest/captured_fixture_org_test.go`; `QuotedNumericAccess` grants read and edit on the custom field.

On 2026-12-02 UTC, a fresh Developer scratch org received the fixture field and permission set plus named test classes pinned individually at API 50.0 through 68.0. The control queries in `FilterProbe.cls.tmpl` used the default mode at every version and explicit user and system mode suffixes at 57.0 through 68.0. The capture also ran the fixture method at both 67.0 and 68.0 with matching versions on its companion class.

`filter-access.tsv` records the first run and the repeat after assigning `QuotedNumericAccess` to the same user. Without the grant, the default filter first raised the missing-column exception at 67.0. The readable filter and the projection alone returned zero throughout. With the grant, every query returned zero. At both 67.0 and 68.0 the original fixture method reproduced the default-access message without the grant and returned zero with it.

The scratch org was deleted after the repeat. Its Dev Hub reported the corresponding ScratchOrgInfo status as Deleted.
