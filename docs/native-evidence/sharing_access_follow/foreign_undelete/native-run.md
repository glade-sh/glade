# User-mode undelete by the owner of a private custom record

The fixture creates a Standard User with the Sam_Access permission set and assigns the record to that user. A different user deletes it. The owner calls `Database.undelete(List<Id>, true, AccessLevel.USER_MODE)` in `System.runAs`. The fixture's SamFmt helper masks record IDs.

The source-version grid at `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01` retained the native named-test outcome for each class at each API from 50.0 through 68.0. Each row in `internal/apextest/testdata/conformance/sharing_access_follow/foreign_undelete/org.tsv` preserves the assertion payload after the fixture's `Assertion Failed: RESULT => ` prefix. The four classes produced identical observations at each version. Each source lists one outcome per version in ascending order.

| Class | Native grid file | Lines | Probe |
| --- | --- | --- | --- |
| SamFollow67 | `grid-retriage-int6/chunks/chunk-00.jsonl` | 2845–2863 | `methodfixture-6a9d1416e2245fd5bb90688a` |
| SamFollow68 | `grid-retriage-int6/chunks/chunk-03.jsonl` | 3060–3078 | `methodfixture-9b7313c03feeedb1812c608f` |
| SamFollow66 | `grid-retriage-int6/chunks/chunk-06.jsonl` | 3054–3072 | `methodfixture-9d421f8ad6d6668af60e4dfd` |
| SamFollow62 | `grid-retriage-int6/chunks/chunk-07.jsonl` | 2521–2539 | `methodfixture-05b6ab26878341955393d473` |
