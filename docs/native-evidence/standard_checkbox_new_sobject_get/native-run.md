# Standard checkbox reads in saved Apex tests

Both Apex classes in the version grid have identical Git blobs to the classes under `project/`. Each grid row records the selected method, failure status, exception type and complete assertion message. The archive is `grid-retriage-int6/chunks/` at commit `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`.

Each range below contains one Salesforce observation per API, in order from 50.0 through 61.0 and 63.0 through 66.0. Every message matches the corresponding saved-test payload in `org.tsv` byte for byte. The two fixture columns give the original native line numbers.

| Method | Archive file | Archive lines | org.tsv at 62.0 | org.tsv at 67.0 |
| --- | --- | ---: | ---: | ---: |
| `ctor` | `chunk-08.jsonl` | 2873–2888 | 10 | 24 |
| `clone` | `chunk-09.jsonl` | 2909–2924 | 9 | 23 |
| `inserted` | `chunk-07.jsonl` | 2967–2982 | 12 | 26 |
| `schemaNew` | `chunk-10.jsonl` | 2995–3010 | 14 | 28 |
| `schemaNewToken` | `chunk-10.jsonl` | 3288–3303 | 15 | 29 |
| `dot` | `chunk-07.jsonl` | 3078–3093 | 11 | 25 |

The archive lists differences only at API 50.0–61.0 and 63.0–66.0 for these methods.

The `put` control uses the saved-test captures at `org.tsv` lines 13 and 27. The version-matrix test replays it alongside the six reads at each source API.

The [per-version matrix](../../../internal/apextest/testdata/conformance/standard_checkbox_new_sobject_get/saved/org.tsv) retains the exact JSON for all five reported methods at every source API.
Glade at `481bd978734143cf23a5b74ae4d25d65e2d151eb` differed on all five
at the 16 archived versions. The dotted-read and explicit-assignment controls
retained their reference payloads across all 19 APIs.

On 2026-12-02 at 06:05 UTC, a fresh Developer Edition scratch org ran the
unchanged fixture at 68.0. The project and both ApexClass metadata files
specified 68.0. After deploying the classes, the capture used
`sf apex run test --class-names StdCheckboxProbeTest --synchronous` and
`sf apex run`, both with `--api-version 68.0`. All seven saved assertions
and seven anonymous debug observations matched the corresponding 67.0
payloads byte for byte. The Dev Hub confirmed deletion of the scratch org
and returned zero matching active scratch orgs.

With the VM fix, the same CLI replay matched all 95 captured assertion
messages exactly (five methods at 19 source APIs). The two control methods
also retained their reference payloads at all 19 APIs.

[Fixture source and native observations](../../../internal/apextest/testdata/conformance/standard_checkbox_new_sobject_get/)
