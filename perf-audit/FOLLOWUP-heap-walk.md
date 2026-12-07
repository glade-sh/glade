# Rank 1. Exact VM heap walk

Workload B took longer with the candidate, so the recursive walker stays at the base implementation. The focused benchmark favored the candidate, but the required 5% workload gain did not materialize.

The base was `9d77076758377cf45f1b860faf714e849daa2991`. Both Go 1.27.4 binaries used cgo, one Go processor, and the same source tree. Each complete suite ran in a fresh process with the TESTSPEED audit's pinned project, empty incoming history, coverage, JSON, performance counters, and disabled persistent caches. The allocation columns come from process-wide Go memory statistics at exit. Each workload row is one base/candidate pair.

| Workload | Wall seconds, base / candidate | Change | Allocated bytes, base / candidate | Allocations, base / candidate | Exit, both |
|---|---:|---:|---:|---:|---:|
| B | 191.122 / 207.427 | +8.53% | 5,741,834,696 / 5,736,835,944 | 49,209,290 / 49,205,551 | 100 |
| Describe | 104.587 / 119.648 | +14.40% | 3,788,136,384 / 3,789,399,888 | 13,677,872 / 13,684,202 | 0 |

The projection benchmark walked 512 EntityDefinition records with four FieldDefinition children each. Each child had a string, a Boolean and a null. Holding pointers to map-range locals through recursion took 2.583 ms per walk against 0.532 ms, allocated 2,293,760 bytes in 7,168 allocations against zero, and failed the focused gate (ten samples per binary, p < 0.001).

The second prototype passed range values by value, visited nonzero container references directly, and priced short, independently charged strings, Booleans and nulls at the record field. Alternating ten 250 ms samples per binary gave 517.8 µs and 448.2 µs, a 13.45% reduction (benchstat p = 0.029), with zero bytes and allocations per walk in both. A separate baseline CPU profile attributed 2.64 of 2.67 sampled seconds to `approxHeapContainer` cumulatively and 2.45 seconds flat.

`TestStrictHeapPricedDifferential` passed on the base. The second prototype passed `TestExactHeapWalkMutatingGraph` and `TestExactHeapRecordLeavesMatchScalarWalk`, including cycles, aliases with and without reference IDs, distinct spans sharing a backing, a detached field-map holder, native string accounting and the first over-cap sample. The complete ordered outcome and coverage bytes matched for both suites after the audit's checked removal of elapsed durations. Raw stdout differed in elapsed times. Both stderr streams matched byte for byte.
