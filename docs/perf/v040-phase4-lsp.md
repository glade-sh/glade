# Glade v0.40 phase 4 LSP and check performance

The baseline is `3c74e07a3c6989cfce82093fc70da502ece953a5` from
`origin/int6-fold11-trial`. Runs used Linux amd64 on AMD EPYC 9V74, Go 1.27.4,
CGO enabled, `GOMAXPROCS=1`, and one pinned benchmark CPU. The baseline
includes ten samples per workload. Patch comparisons use ten samples per side
in repeated base, candidate, candidate, base order, with benchstat's default
95% confidence level. The branch resumes with
`84922de3b5d2bdb5c0ef8d9adfefda5cfafc9ead`, whose commit ledger records
the earlier 1,000-class run. The rows below profile all three revisions with
the same 750-class fixture.

## Workloads

The fixture contains 750 Apex classes at API 67.0. Two classes provide a
small `calculate(Integer)` method. The other 748 declare a helper field, build
a list, and call the helper from an enhanced for loop. The LSP session edits
the leaf class that has no dependents.

| Workload | Timed operation |
| --- | --- |
| LSP open | Build the project index, open the file, publish diagnostics, and request completion. The harness disables the frontend disk cache. |
| LSP edit | Reuse the loader and handler, open the file, replace the return expression with a string using an incremental range edit, publish the semantic diagnostic, request completion, and close the file. |
| LSP completion | Request a case-insensitive prefix match against the warmed catalog for the open file. |
| Check, uncached | Run `glade check --no-cache --no-progress` through the CLI implementation. |
| Check, cached | Prime the frontend disk snapshot and process-local semantic cache, then run `glade check --no-progress` through the CLI implementation with the same project. |

The LSP measurements use the synchronous handler operations and the production
project loader. Fixture creation and check-cache priming are outside the
benchmark timer. The four-second Go pprof runs include setup and memory
sampling. The tables list flat CPU and `alloc_space` samples. Hotspot
percentages below are inclusive.

| Baseline workload | Time/op | B/op | Allocations/op |
| --- | ---: | ---: | ---: |
| LSP open | 759.2 ms | 79.21 MiB | 953.9k |
| LSP edit | 106.0 ms | 26.63 MiB | 163.4k |
| LSP completion | 243.9 µs | 123.9 KiB | 755 |
| Check, uncached | 666.9 ms | 77.37 MiB | 938.4k |
| Check, cached | 77.14 ms | 23.77 MiB | 88.16k |

## Hotspots

1. Catalog filtering accounted for 72.84% of CPU and 94.80% of allocated
   bytes on warm completion.
2. Semantic analysis accounted for 63.21% of CPU on warm editing. Method-body
   text checks accounted for 42.53% of CPU on open and 47.31% on uncached
   check. The incremental identity pass accounted for 6.79% of edit CPU.
3. Frontend restore and validation dominated cached check. Frontend cache
   load accounted for 36.41% of CPU, record decoding for 14.60% of CPU and
   18.86% of allocated bytes, and generation validation for 16.27% of CPU.

## Retained changes

| Change | Paired benchstat result | Profiles | Validation |
| --- | --- | --- | --- |
| Allocate a smaller incremental Apex type index. | The earlier 1,000-class editor cycle allocated 4.60% fewer bytes/op. An interleaved rerun confirmed −4.57% B/op (p < 0.001, n = 10). Editor and uncached check timing estimates were inconclusive. | LSP edit, baseline to type-index revision. | Earlier ledger records passing typesys tests, race, vet and gofmt, plus CLI editor, volatile-overlay and schema-reference NativeConformance tests. The typesys NativeConformance filter selected zero tests. |
| Match completion prefixes without allocating folded label copies. | 225.8 → 169.3 µs/op (−25.01%, p = 0.002), 123.9 → 112.2 KiB/op (−9.47%, p < 0.001), 755 → 4 allocs/op (−99.47%, p < 0.001), n = 10 per side. | LSP completion, type-index revision to final. | LSP `go test -p 2` and `-race` each passed 161 top-level tests. All 24 selected native-route tests passed. Vet and gofmt passed. |

The initial trial from the original base measured −20.20% completion time
(p < 0.001, n = 10). The table uses the paired confirmation against the
recovered commit. The equivalence test checks catalog order, capacity, the incomplete flag,
Unicode lowercase matching, malformed UTF-8, and independent result slices.

The LSP native-route run selected `Native|Conformance`. The exact
`NativeConformance` filter selects zero LSP tests. The full and race
runs each reported two existing Windows-only URI skips on Linux.

## Prototypes below the timing threshold

| Prototype | Target | Ten-sample paired timing result |
| --- | --- | --- |
| Decode frontend records directly from the snapshot buffer. | Cached check | 99.68 → 84.68 ms/op, p = 0.063. A longer confirmation run measured 97.70 → 108.61 ms/op, p = 0.315, with 6.39% fewer bytes/op. |
| Buffer incremental digest writes and reuse reflected field metadata. | LSP edit | 121.4 → 143.7 ms/op, p = 0.481. |
| Clone the compact semantic result type map on cache hits. | Cached check | 81.13 → 78.93 ms/op, p = 0.315. |

## Profile top five

### CPU

| Workload | Baseline | After the type-index change | After completion filtering |
| --- | --- | --- | --- |
| LSP open | `internal/runtime/syscall/linux.Syscall6` 10.11%<br>`runtime.cgocall` 10.11%<br>`regexp.(*Regexp).tryBacktrack` 6.44%<br>`internal/runtime/maps.memHashAES` 3.22%<br>`crypto/internal/fips140/sha256.blockSHANI` 2.53% | `runtime.cgocall` 9.29%<br>`internal/runtime/syscall/linux.Syscall6` 7.30%<br>`regexp.(*Regexp).tryBacktrack` 7.08%<br>`crypto/internal/fips140/sha256.blockSHANI` 3.32%<br>`internal/runtime/maps.memHashAES` 3.10% | `internal/runtime/syscall/linux.Syscall6` 11.69%<br>`runtime.cgocall` 10.95%<br>`regexp.(*Regexp).tryBacktrack` 4.98%<br>`crypto/internal/fips140/sha256.blockSHANI` 3.73%<br>`internal/runtime/maps.ctrlGroup.matchH2` 3.23% |
| LSP edit | `internal/runtime/syscall/linux.Syscall6` 7.14%<br>`internal/runtime/maps.memHashAES` 5.89%<br>`runtime.memmove` 4.46%<br>`internal/runtime/maps.ctrlGroup.matchH2` 3.75%<br>`crypto/internal/fips140/sha256.blockSHANI` 3.21% | `internal/runtime/maps.memHashAES` 7.46%<br>`crypto/internal/fips140/sha256.blockSHANI` 4.02%<br>`runtime.tryDeferToSpanScan` 3.82%<br>`internal/runtime/syscall/linux.Syscall6` 3.63%<br>`internal/runtime/maps.ctrlGroup.matchH2` 3.44% | `internal/runtime/syscall/linux.Syscall6` 6.70%<br>`internal/runtime/maps.ctrlGroup.matchH2` 6.15%<br>`internal/runtime/maps.memHashAES` 5.03%<br>`runtime.tryDeferToSpanScan` 3.72%<br>`runtime.mapaccess2_faststr` 3.17% |
| LSP completion | `runtime.stringtoslicerune` 18.17%<br>`strings.ToLower` 14.19%<br>`lsp.completionSubsequence` 9.69%<br>`runtime.tryDeferToSpanScan` 5.02%<br>`runtime.scanObject` 3.81% | `runtime.stringtoslicerune` 16.70%<br>`strings.ToLower` 15.23%<br>`lsp.completionSubsequence` 9.36%<br>`runtime.memclrNoHeapPointers` 6.24%<br>`runtime.tryDeferToSpanScan` 6.24% | `lsp.completionSubsequence` 26.14%<br>`unicode.ToLower` 16.29%<br>`runtime.memclrNoHeapPointers` 7.95%<br>`runtime.tryDeferToSpanScan` 6.25%<br>`runtime.scanObject` 5.49% |
| Check, uncached | `runtime.cgocall` 9.87%<br>`internal/runtime/syscall/linux.Syscall6` 6.95%<br>`regexp.(*Regexp).tryBacktrack` 6.95%<br>`crypto/internal/fips140/sha256.blockSHANI` 3.36%<br>`regexp.(*bitState).shouldVisit` 2.91% | `runtime.cgocall` 10.13%<br>`internal/runtime/syscall/linux.Syscall6` 8.80%<br>`crypto/internal/fips140/sha256.blockSHANI` 4.00%<br>`regexp.(*bitState).shouldVisit` 3.20%<br>`sema.(*semaTypeMemberView).lookup` 2.67% | `runtime.cgocall` 11.45%<br>`internal/runtime/syscall/linux.Syscall6` 7.63%<br>`regexp.(*Regexp).tryBacktrack` 5.09%<br>`internal/runtime/maps.ctrlGroup.matchH2` 3.82%<br>`crypto/internal/fips140/sha256.blockSHANI` 3.31% |
| Check, cached | `internal/runtime/syscall/linux.Syscall6` 20.33%<br>`crypto/internal/fips140/sha256.blockSHANI` 4.81%<br>`runtime.memmove` 4.07%<br>`internal/runtime/maps.memHashAES` 3.88%<br>`runtime.scanObject` 3.51% | `internal/runtime/syscall/linux.Syscall6` 21.01%<br>`crypto/internal/fips140/sha256.blockSHANI` 7.37%<br>`runtime.memmove` 4.50%<br>`internal/runtime/maps.memHashAES` 4.37%<br>`runtime.tryDeferToSpanScan` 3.27% | `internal/runtime/syscall/linux.Syscall6` 18.74%<br>`crypto/internal/fips140/sha256.blockSHANI` 6.49%<br>`internal/runtime/maps.memHashAES` 5.77%<br>`runtime.memmove` 3.78%<br>`runtime.memclrNoHeapPointers` 2.70% |

### Allocation bytes

| Workload | Baseline | After the type-index change | After completion filtering |
| --- | --- | --- | --- |
| LSP open | `tree-sitter.newNode` 4.96%<br>`maps.clone` 3.93%<br>`encoding/json/jsontext.(*decoderState).fetch` 3.10%<br>`vm.(*parser).parseProgram` 3.09%<br>`sema.(*Analyzer).exportKnownTypes` 3.01% | `maps.clone` 6.20%<br>`tree-sitter.newNode` 4.49%<br>`slices.Grow[go.shape.[]uint8,go.shape.uint8]` 3.88%<br>`vm.(*parser).parseProgram` 3.24%<br>`sema.(*Analyzer).addKnown` 2.99% | `maps.clone` 4.20%<br>`tree-sitter.newNode` 4.13%<br>`encoding/json/jsontext.(*decoderState).fetch` 3.51%<br>`sema.(*Analyzer).addKnown` 3.18%<br>`slices.Grow[go.shape.[]uint8,go.shape.uint8]` 2.84% |
| LSP edit | `sema.(*Analyzer).addKnown` 8.01%<br>`sema.(*Analyzer).exportKnownTypes` 6.65%<br>`sema.buildTypeMemberLayerWithSources` 5.82%<br>`typesys.(*WorkspaceSources).adopt` 5.40%<br>`maps.clone` 4.22% | `sema.(*Analyzer).addKnown` 7.90%<br>`sema.(*Analyzer).exportKnownTypes` 7.76%<br>`sema.buildTypeMemberLayerWithSources` 6.30%<br>`typesys.(*WorkspaceSources).adopt` 4.40%<br>`maps.clone` 3.67% | `sema.(*Analyzer).addKnown` 8.78%<br>`sema.(*Analyzer).exportKnownTypes` 7.62%<br>`sema.buildTypeMemberLayerWithSources` 5.86%<br>`typesys.(*WorkspaceSources).adopt` 5.73%<br>`maps.clone` 4.33% |
| LSP completion | `lsp.filterCompletionCatalog` 85.37%<br>`internal/bytealg.MakeNoZero` 9.61%<br>`encoding/json/jsontext.(*decoderState).fetch` 0.56%<br>`typesys.buildGatedStandardPlatformSymbols` 0.057%<br>`storage.initKnownStandardObjectCache.func1` 0.017% | `lsp.filterCompletionCatalog` 84.30%<br>`internal/bytealg.MakeNoZero` 9.53%<br>`encoding/json/jsontext.(*decoderState).fetch` 0.6%<br>`typesys.buildGatedStandardPlatformSymbols` 0.068%<br>`storage.KnownStandardObjectNames` 0.041% | `lsp.filterCompletionCatalog` 94.17%<br>`encoding/json/jsontext.(*decoderState).fetch` 0.52%<br>`typesys.buildGatedStandardPlatformSymbols` 0.1%<br>`typesys.projectSymbolFileFromPath` 0.066%<br>`storage.initKnownStandardObjectCache.func1` 0.034% |
| Check, uncached | `tree-sitter.newNode` 5.09%<br>`maps.clone` 4.49%<br>`vm.(*parser).parseProgram` 3.80%<br>`sema.(*Analyzer).addKnown` 3.28%<br>`vm.lexWithAnnotations` 3.16% | `tree-sitter.newNode` 5.46%<br>`maps.clone` 3.64%<br>`vm.(*parser).parseProgram` 3.61%<br>`encoding/json/jsontext.(*decoderState).fetch` 3.49%<br>`sema.(*Analyzer).addKnown` 3.05% | `tree-sitter.newNode` 4.86%<br>`vm.(*parser).parseProgram` 3.84%<br>`maps.clone` 3.44%<br>`vm.lexWithAnnotations` 3.19%<br>`encoding/json/jsontext.(*decoderState).fetch` 2.99% |
| Check, cached | `encoding/json/v2.makeStructArshaler.func2` 16.45%<br>`sema.cloneResult` 8.55%<br>`typesys.readFrontendRecords` 5.77%<br>`typesys.readFrontendRecord` 5.72%<br>`frontendcache.read` 5.22% | `encoding/json/v2.makeStructArshaler.func2` 16.14%<br>`sema.cloneResult` 8.91%<br>`typesys.readFrontendRecord` 5.90%<br>`typesys.readFrontendRecords` 5.89%<br>`frontendcache.read` 5.30% | `encoding/json/v2.makeStructArshaler.func2` 16.49%<br>`sema.cloneResult` 8.53%<br>`typesys.readFrontendRecords` 6.78%<br>`frontendcache.read` 5.46%<br>`typesys.readFrontendRecord` 4.81% |
