# Rank 3. Strict heap checks of static describe maps

Rejected the cached contribution. `TestStrictStaticDescribeSamples` passed at the pinned base. The prototype passed the local member alias, same-reference detached holder and static rebind samples. After a synchronous write through a retained token’s exported `Fields`, it counted 14,585 bytes. `currentHeapSizeFullWalk` counted 14,578. A cap of 14,578 would therefore raise a premature heap exception.

The prototype admitted a registered generation-owned backing in ordinary strict checks. It replayed disjoint reference masks and fell back to traversal on overlaps, pointers and long strings. The token changed from a short name to a long span already reachable from a local. Both map identity and token identity survived the write. A cached traversal cannot reproduce that new sharing from identities alone. A separate instrumented run of the 761-method Describe suite observed 23,591 visits to static global describe maps, of which 23,591 carried the shared-entries flag and had a backing registered by the VM.

| Workload | Wall seconds | Allocated bytes | Allocations | Exit |
|---|---:|---:|---:|---:|
| Describe, base | 224.457 | 3,787,900,184 | 13,686,089 | 0 |
| Describe, prototype | 43.005 | 3,800,600,680 | 13,688,927 | 0 |

`BenchmarkStrictStaticDescribeWalk` ran ten alternating pairs with Go 1.27.4, cgo, GOMAXPROCS=1, and a frozen runtime generation. The base and candidate medians were 37.37 and 37.23 µs/op (-0.39%, benchstat p=0.529). Both medians were zero B/op and zero allocs/op. The baseline focused CPU profile attributed 7.47 of 9.65 sampled seconds to `staticHeapContainerSize` cumulatively.

The Describe runs had identical stderr. Raw stdout differed in elapsed durations. The TESTSPEED byte comparator removed only the checked numeric duration properties and matched all remaining bytes, including ordering, diagnostics and coverage (SHA-256 `090f1394b839008b5ecac821c9d00e00a77358f07673962d2c727272347b12b0`). Each workload time is one complete cold CLI run, including coverage and phase counters. Go memory statistics cover the process through exit. Build and verification work overlapped some wall captures. The full-walk mismatch decided rejection independently of timing.
