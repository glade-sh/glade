# TESTSPEED rank 7 · Virtual schema tables

Dropped the candidate at base `9d77076758377cf45f1b860faf714e849daa2991`. The focused query improved, but Workload B missed the 5% wall-time gate and a catalog FLS callback produced different rows.

## Reproduction and measurements

Workload B used Apex Recipes at `eda6167c5126a34daf66d9e1371ff6957ae223bd`. Both Go 1.27.4 binaries ran serially on Linux/amd64 with CGO enabled and GOMAXPROCS=1. Each fresh process used the same project path, an empty incoming duration history, coverage, phase counters and `--no-serve --no-cache --json --no-progress`. The audit used four effective workers. The rank-7 profile attributed CPU samples only to Workload B.

The trial built a private view for the nested query below, with all entity rows and only calculated field rows. It checked scalar reads, generated ID uniqueness, the resolved child relationship and the active callbacks. Explicit virtual rows and uncertain shapes took the original path.

```sql
SELECT QualifiedApiName,
       (SELECT DeveloperName, DataType FROM Fields WHERE IsCalculated = TRUE)
FROM EntityDefinition
```

| Measurement | Base | Trial |
| --- | ---: | ---: |
| Complete 322-method suite, unprofiled wall | 217.425 s | 232.416 s |
| Complete suite, profiled wall (trial ran first) | 301.233 s | 264.550 s |
| Complete suite, sampled lifetime allocation | 5,374.93 MiB | 5,119.95 MiB |
| Complete suite, estimated allocated objects | 37,566,599 | 38,465,637 |
| Isolated formula-field method, profiled wall | 105.882 s | 118.623 s |
| Isolated method, sampled lifetime allocation | 1,992.19 MiB | 1,207.16 MiB |
| Isolated method, estimated allocated objects | 9,398,378 | 7,711,787 |
| Focused query, median wall per execution | 14.805 ms | 1.539 ms |
| Focused query, median bytes per execution | 7,871.4 KiB | 393.2 KiB |
| Focused query, median allocations per execution | 20,581 | 2,370 |

`BenchmarkCalculatedCatalogFields` executed the parsed query against a stamped schema with 15 standard objects and an added calculated Account field. Every iteration used a fresh execution cache. Ten pairs of 300 ms benchmark samples alternated binary order. Benchstat (`4febdb082b2c`) measured −89.60% time, −95.01% bytes and −88.48% allocation count, each p < 0.001. The full suite took 6.9% longer in the unprofiled pair. The profiled pair ran 12.2% faster with the order reversed. These single pairs do not establish a significant suite speedup.

In the suite, cumulative allocation at `virtualEntityParticleRecord` fell from 184.84 MiB to zero samples. Cumulative allocation at `virtualFieldDefinitionRecord` went from 242.58 to 248.64 MiB across all queries. In the isolated method, CPU pprof attributed 3.01 s to full hydration on the base and 1.99 s to preparing the sparse view in the trial. Apex heap accounting consumed 91.78 s and 103.00 s respectively. Allocation profiles attributed 184.33 MiB then zero sampled bytes to `virtualEntityParticleRecord`, and 249.09 MiB then 2.92 MiB cumulatively to `virtualFieldDefinitionRecord`.

## Equivalence

`TestVirtualSchemaCalculatedFieldsMatchFullHydration` passed all six subtests, including ordered result bytes, projection state, errors and callback sequences. Cases covered explicit overrides, same-field-count shape changes, FLS denial, an aliased and ordered child query, a shadowed relationship and a later unfiltered read.

`TestCalculatedCatalogPredicateMutationMatchesFullHydration` exposed the difference. Create a calculated field A followed by a stored field B on the same object. In the catalog FLS callback for A, change the caller's child predicate value from true to false and permit A. The executor still holds that condition pointer. Full hydration returned A and B in order. The trial returned only A. The callback ran synchronously on one goroutine. The report is the only retained change.

The complete suite returned exit 100 on both binaries with 301 passed, 5 failed and 16 unsupported. The isolated method passed on both. Raw stderr matched for each pair. Following the audit's byte comparison, deleting only numeric report duration properties produced identical ordered outputs, including failure details and coverage. The SHA-256 digests were `d32901f4a304b380a9ecb67cecaaba6b582cb38161cf807edd557f53ee7dfc19` for the suite and `02d8136656065129673d098b28d44d588deef80231ab829cd0959ae19e4d32e8` for the method.

A separate trace of `MetadataCatalogRecipes_Tests.testFindAllFormulaFieldsPositive` matched byte for byte after zeroing the three elapsed span durations. Both traces had 5,834 events, including all 16 counters in the limits event. Method coverage matched. An identical runner overlay captured the raw VM debug messages and structured debug events after draining asynchronous work. Both lists were empty on both builds. The traced CLI reports differed only in elapsed times and the profile durations derived from them.

## Verification

The predicate-mutation regression passed on the restored base. `gofmt -l internal/soql` listed no files. The full `go build -p 2 ./...`, SOQL package vet, uncached ordinary and race SOQL tests, and all six SOQL `NativeConformance` tests passed.

The full `go test -p 2 ./internal/repoguard -count=1` gate failed. `TestPublicCampaignData` reported two findings and `TestPublicReleaseData` reported five. Rerunning those tests in a clean checkout of the base produced the same seven diagnostic lines byte for byte. All seven concern existing files.
