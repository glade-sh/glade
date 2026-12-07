# CLI performance, phase 4

Base commit `3c74e07a3c6989cfce82093fc70da502ece953a5`. Linux amd64, Go 1.27.4, CGO enabled, `GOMAXPROCS=1`.

## End-to-end results

| Change | 600 tests with coverage | Anonymous Apex |
| --- | ---: | ---: |
| Merge consecutive singleton parent rows from the standard relationship catalog in one pass | 1.294 → 1.219 s, −5.84%, p=0.002 | 505.8 → 486.8 ms, −3.76%, p=0.011 |

Both commands used fresh standalone processes and API 67.0 SFDX projects. The suite used the `BenchmarkRunTestSuite` fixture shape with one MathUtil class and 600 single-method test classes. Class `i` asserted that `MathUtil.add(i, i+1)` returned `2*i+1`. The anonymous workload used the empty project and query from `BenchmarkExecProjectOrgStartup/exec`.

```sh
glade test --project "$suite" --no-cache --no-serve --no-progress --json --code-coverage
glade exec --project "$empty_project" --json 'Integer n = [SELECT COUNT() FROM Account];'
```

The initial ten standalone observations had medians of 1.559 s and 582.1 ms respectively. For the retained change, each benchstat input contains ten samples. Each sample averages six subprocess wall times on the same fixed CPU, including startup and JSON output. Base-first and candidate-first pairs alternated. Every invocation completed successfully. All 600 tests passed each time, and the anonymous query returned zero using one SOQL query.

## Baseline hotspots

| Operation | Profile evidence | Decision |
| --- | --- | --- |
| Resolve field names during standard schema preparation | `storage.ResolveFieldName` used 9.70% of suite CPU and 23.12% of anonymous CPU, inclusive. Most of the time went to scanning fields on misses. | Dropped a per-pass folded lookup. Ten alternating single-process pairs gave 1.310 → 1.273 s for the suite and 563.2 → 537.5 ms for anonymous Apex. Both p=0.123. |
| Decode standard describe metadata | Reading packed V2 members used 14.55% of suite CPU and 12.56% of anonymous CPU, inclusive. The separate feature-describe JSON decoder's input buffer accounted for 8.94% of anonymous allocations. | Measured only. |
| Merge polymorphic reference targets | `storage.mergeStandardReferenceTargets` used 11.84% of suite allocated bytes and 7.09% of suite CPU, inclusive. Successive singleton catalog rows copied and deduplicated the growing target list. | Grouped long runs with a stable destination. Reference-target merging fell to 0.74% of suite CPU. |

## Profiles

A profiling build of the same CLI started Go CPU profiling at entry to `main`, stopped it after `gladecli.Run`, forced GC, and wrote a heap profile. Each column combines three fresh-process profiles. Values are flat shares from pprof, using `cpu` and `alloc_space`. Package initialization precedes the CPU sampler. Go allocation sampling includes startup. All wall-time measurements used ordinary builds. Across the three profiled processes, sampled allocation totals fell from 1,112.64 to 1,004.51 MiB for the suite and from 533.43 to 497.78 MiB for anonymous Apex.

### 600-test suite · CPU

| Rank | Before | After |
| ---: | --- | --- |
| 1 | `strings.EqualFold` 6.90% | `crypto/internal/fips140/sha256.blockSHANI` 11.11% |
| 2 | `runtime.memmove` 6.53% | `strings.EqualFold` 7.16% |
| 3 | `runtime.memclrNoHeapPointers` 5.41% | `runtime.memmove` 5.68% |
| 4 | `crypto/internal/fips140/sha256.blockSHANI` 3.54% | `internal/runtime/syscall/linux.Syscall6` 3.70% |
| 5 | `internal/runtime/syscall/linux.Syscall6` 3.36% | `internal/runtime/maps.(*Iter).Next` 2.96% |

### 600-test suite · Allocated bytes

| Rank | Before | After |
| ---: | --- | --- |
| 1 | `storage.(*foldSeen).add` 6.70% | `reflect.mapassign0` 5.23% |
| 2 | `storage.mergeStandardReferenceTargets` 5.19% | `encoding/json/jsontext.(*decoderState).fetch` 4.83% |
| 3 | `encoding/json/jsontext.(*decoderState).fetch` 4.40% | `storage.ObjectDefinition.Clone` 3.69% |
| 4 | `reflect.mapassign0` 4.05% | `storage.(*describeJSONDecoder).narrowFields` 3.02% |
| 5 | `storage.ObjectDefinition.Clone` 2.88% | `internal/bytealg.MakeNoZero` 2.79% |

### Anonymous Apex · CPU

| Rank | Before | After |
| ---: | --- | --- |
| 1 | `strings.EqualFold` 15.58% | `strings.EqualFold` 20.99% |
| 2 | `runtime.memmove` 7.54% | `internal/runtime/maps.ctrlGroup.matchH2` 4.32% |
| 3 | `internal/runtime/maps.(*Iter).Next` 5.03% | `crypto/internal/fips140/sha256.blockSHANI` 3.70% |
| 4 | `runtime.heapSetTypeSmallHeader` 5.03% | `internal/runtime/maps.(*Iter).Next` 3.70% |
| 5 | `internal/runtime/maps.memHashAES` 3.02% | `runtime.heapSetTypeSmallHeader` 3.09% |

### Anonymous Apex · Allocated bytes

| Rank | Before | After |
| ---: | --- | --- |
| 1 | `encoding/json/jsontext.(*decoderState).fetch` 8.94% | `encoding/json/jsontext.(*decoderState).fetch` 9.97% |
| 2 | `typesys.buildGatedPlatformStubDirectory` 5.09% | `typesys.buildGatedPlatformStubDirectory` 6.00% |
| 3 | `typesys.standardPlatformSymbolSpecList` 4.92% | `typesys.standardPlatformSymbolSpecList` 5.02% |
| 4 | `storage.mergeStandardFields` 4.32% | `storage.mergeStandardFields` 4.43% |
| 5 | `storage.ObjectDefinition.Clone` 3.94% | `typesys.standardSymbolsFromSpecs` 3.12% |

## Equivalence and validation

The differential test compares grouped and sequential merges for new, existing, and competing destinations, including earlier unnamed children, case-variant duplicates, non-ASCII targets, later rows with different metadata, and mutations of the returned parents. The CLI comparisons matched exit codes, stderr, ordered JSON test cases, per-test and aggregate coverage, query results, trace events, and limit counters. These comparisons excluded elapsed durations, trace timestamps, and measured CPU time.

A separate catalog-wide comparison applied all 5,377 relationship rows across 883 objects with and without Person Account filtering. Both first application and reapplication produced identical relationship slices. CLI checks also matched the ordered describe debug output for `ContentDocumentLink.LinkedEntityId`, the assertion-failure exit and message, and the strict SOQL-limit exit and message.

The focused equivalence test and all four storage NativeConformance tests passed. The full `go test -p 2 -count=1 ./internal/storage` run reported three failures. All three reproduced on the pinned base, with identical messages and the same observed digest.

| Pre-existing storage failure | Observation on both versions |
| --- | --- |
| `TestSpreadSuppressionRestoresLegacyPicklistFingerprint` | Loading a legacy picklist exposed a suppressed object. |
| `TestSpreadSuppressionRestoresPinnedPicklistFingerprint` | Load, JSON save, and gob save exposed a suppressed object. |
| `TestSpreadReleaseNeighborDigest` | Observed SHA-256 `50b4c3f5ccd95f3fd8109e0568c7e854ddb1c112a4981064e12472c487a781fa`. |

The race-enabled package run reported the same three assertions and no data-race diagnostics. Its 90-minute process timeout interrupted test 791 of 848. A second race-enabled run started at that test and included every remaining test. All 58 passed. Together the two runs exercised the full package under `-race`.

Package vet (`go vet -p 2 ./internal/storage`), gofmt on both changed Go files, and `git diff --check` passed.
