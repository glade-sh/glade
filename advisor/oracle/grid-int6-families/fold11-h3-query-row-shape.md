# Fold 11 H3 query row projection

Pinned base `3c74e07a3c6989cfce82093fc70da502ece953a5`.

The supplied two-column key list has SHA-256
`3af3d4acd6d4fa0afc7ae4da60909b351f74a8e146911bd83dd1a3c57ea4d68d`.
Its 183 probe and API pairs are the exact set in [h3b-soqlrow.tsv](h3b-soqlrow.tsv).
Each pair binds to a single archived native row and its original chunk manifest.

| Native archive | Exact keys |
| --- | ---: |
| [chunk 02](../../../grid-retriage-int6/chunks/chunk-02.jsonl) | 38 |
| [chunk 03](../../../grid-retriage-int6/chunks/chunk-03.jsonl) | 38 |
| [chunk 06](../../../grid-retriage-int6/chunks/chunk-06.jsonl) | 25 |
| [chunk 09](../../../grid-retriage-int6/chunks/chunk-09.jsonl) | 19 |
| [chunk 10](../../../grid-retriage-int6/chunks/chunk-10.jsonl) | 25 |
| [chunk 11](../../../grid-retriage-int6/chunks/chunk-11.jsonl) | 38 |

The exact join to [h3-harness-classified.tsv](h3-harness-classified.tsv)
returned zero rows. All 11 selected manifest entries declare an empty
normalization object.
The scope in [h3-normalization.md](h3-normalization.md) assigns no named
rule or independent clock or inventory evidence requirement to these H3b keys.

The fresh baseline reproduced 183 literal differences. Each side returned
the same selected method, status, exception type, and assertion prefix. A
diagnostic decode found matching projected members, row counts, non-ID values,
and within-run record relationships. Generated record IDs and seeded profile
ID values differ inside the assertion text. JSON property order differs in
the projected row and its `What` object on 171 TYPEOF keys, and in the nested
child row on 12 child projection keys. The fixtures serialize maps copied
from `getPopulatedFieldsAsMap()`. The decoded structure was used for
diagnosis only. The comparator keeps the full assertion text literal.

At the suspected projection entry point,
`internal/vm/soql_runtime.go:801`, the observed fields and relationships agree.
This ledger records all 183 exact differences as open.


## Replay

The pinned baseline and the candidate were built with
[`build-oracle-glade.py`](../../../grid-retriage-int6/tools/build-oracle-glade.py).
The two overlays were byte-identical. Each replay ran
[`oracle-glade-fast.py`](../../../grid-retriage-int6/tools/oracle-glade-fast.py)
for 114 chunk and API groups, with the original manifest, one exact API
version and an ID file generated solely from the supplied key list.

The campaign chunks store the selected native observations in compact form.
The comparison called
[`oracle-diff.py`](../../../grid-retriage-int6/tools/oracle-diff.py)'s
`compare` function on those observations and the fresh results, following
the [chunk replay](../../../grid-retriage-int6/replay_chunk.py) precedent
and requiring exact manifest coverage. The replay checked the selected
method, API version, fixture and runner bindings for each key.

## Results

| Exact probe/API pairs compared | Fixed | Still open |
| ---: | ---: | ---: |
| 183 | 0 | 183 |

Both runs returned 183 observations and 183 literal differences. The
aggregated exact diffs are byte-identical with SHA-256
`246e27c570d9c74ec6079f47f9a4195225e02e0f41c2b2eacc2e620b9121f3e7`.

Local evidence is under `/tmp/grid-f11-h3-query-row-shape/`.
The safe summaries are `baseline/diff.md`, `candidate/diff.md` and
`replay-audit.txt`. Each replay directory holds the exact captures in
`results.jsonl` and comparisons in `diff.jsonl`.

The 12 focused tests passed with `go test -p 1 -count=1` in
`internal/soql`, `internal/vm` and `internal/apextest`. The selection covered
TYPEOF and polymorphic relationship projection, child lookup and child
projection, and native SObject JSON behavior. See `focused-tests-summary.txt`
under the same evidence directory.
