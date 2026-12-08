# v0.40 phase 4 persistence

Base `3c74e07a3c6989cfce82093fc70da502ece953a5`. All measurements used Go 1.27.4 on Linux amd64, CGO enabled and GOMAXPROCS=1. Benchmarks ran serially on one pinned logical CPU. Each benchstat input has ten samples. The reported time is the median, and p-values use benchstat's two-sided Mann–Whitney test.

The anonymous Apex command at this revision is `glade exec --db`. Its first commit uses `SaveIfChanged`, and later async commits use `SaveDelta`. The test command persists its org and compiled runtime through the split startup cache.

## Baseline

| Workload | Fixture and timed work | Median |
| --- | --- | ---: |
| SQLite delta | Alternate two detached 5,000-row snapshots, updating one row per transaction | 28.78 ms |
| Cold reopen | Open a fresh SQLite handle, load 5,000 rows with `LoadForSave`, check the count and close. The OS page cache stays warm | 36.21 ms |
| Persisted anonymous Apex | Reopen the database and run an unchanged anonymous block through the CLI | 213.5 ms |
| Test-cache write | Persist 350 object definitions with 24 fields each and a 1,200-class runtime | 22.51 ms |
| Test-cache read | Read and validate that same fixture from disk | 51.37 ms |
| Cached Apex test | Invoke `glade test` against a warmed 1,500-class project and check the passing test output | 342.5 ms |

## Profile-guided candidates

1. **Detached record comparison.** On a one-row delta, `reflect.deepValueEqual` accounted for 56.61% of CPU inclusively. Boxing records in `sqliteValueEqual` accounted for 72.28% of allocation bytes directly.
2. **Record decoding and verification.** On cold reopen, JSON unmarshal used 25.88% of CPU and canonical record verification used 27.81%. Boxing the record for verification and allocating its decode destination accounted for 11.12% and 11.01% of allocation bytes at the two call sites.
3. **Capturing describe flags.** Filtering the split-cache profile to test-cache writes, `captureZeroFieldFlags` used 22.19% of CPU inclusively and 38.75% of allocation bytes directly. The loop supplied a fresh addressable field to the same read-only accessors on each iteration.

The ranking reflects work removable while preserving the existing JSON and gob formats, file validation, transaction boundaries and error paths. Full test-cache reads also spent memory hashing source files. In the combined read/write allocation profile, `io.copyBuffer` accounted for 37.44% of bytes.

## Results

Each retained change cleared a 3% median time improvement and benchstat's 0.05 significance threshold against its immediate parent.

| Retained change | Time/op | Bytes/op | Allocations/op | Equivalence test |
| --- | ---: | ---: | ---: | --- |
| Compare detached SQLite scalar records directly | 28.784 → 9.377 ms, −67.42% (p < 0.001) | −99.64% | −99.46% | `TestSQLiteRecordEqualMatchesPersistedComparison` compares decisions against the previous reflection and persisted-JSON comparison. |
| Reuse the field copy while capturing test-cache zero flags | 23.06 → 20.38 ms, −11.63% (p = 0.007) | −39.71% | −29.30% | `TestCaptureZeroFieldFlagsMatchesStoredMasks` checks encoded bit positions, field and object identity, omissions and independence from later source mutations. |

The SQLite comparator accepts a fast match only for plain records with identical ID, object, system fields and scalar field payloads. Every other case uses the existing comparator, including normalized JSON, relationships and transient DML provenance. The cache change reuses one local `storage.Field` while the accessors read its flag values. The serialized side table still holds independently captured names and masks.

**Dropped cold-reopen trial.** Zeroing and reusing the record decode destination across rows cut allocated bytes by 34.39% and allocations by 16.56%. The time moved from 36.62 to 34.61 ms (p = 0.353, n = 10). The trial passed the sparse-row, JSON null and nested row-isolation checks. The timing result did not clear the retention threshold.

## End-to-end checks

The first and last measurement blocks were separated by the storage race suite. Those blocks showed 16.50% slower persisted anonymous execution (p = 0.009) and 19.12% slower test-cache reads (p < 0.001). To control for changes in host speed, a second comparison ran the original base and final binaries consecutively for each workload, alternating which binary ran first across ten pairs. Here are the medians from that comparison.

| Workload | Base | Final | Benchstat |
| --- | ---: | ---: | --- |
| Test-cache write | 24.59 ms | 20.72 ms | −15.74%, p < 0.001 |
| Test-cache read | 56.44 ms | 57.45 ms | No significant difference, p = 0.315 |
| Persisted anonymous Apex | 241.2 ms | 240.0 ms | No significant difference, p = 0.912 |
| Cached Apex test | 337.0 ms | 317.8 ms | No significant difference, p = 0.579 |

The alternating comparison used a 1.5-second benchmark duration for cache writes, cache reads and persisted anonymous execution, and two iterations per sample for the cached Apex test. The unchanged cold-reopen workload on the retained storage code measured 36.62 ms against 36.21 ms at base (p = 0.529). Neither retained change alters the SQLite row decoder.

## Top five profile entries

Entries are ordered by flat sample share. The two test-cache write rows filter to the write benchmark and renormalize the percentages. Generic type arguments are abbreviated. The retained storage binary supplies the final delta and cold-reopen measurements.

| Workload and revision | CPU | Allocated bytes |
| --- | --- | --- |
| SQLite delta, base | `reflect.Value.Field` 8.19%, `reflect.deepValueEqual` 8.05%, `maps.(*Iter).Next` 7.90%, `storage.saveSQLiteRecordDelta` 6.61%, `internal/abi.Name.IsExported` 4.31% | `storage.sqliteValueEqual[…]` 72.28%, `reflect.unsafe_New` 24.85%, `storage.sqliteBenchmarkRecord` 0.79%, `storage.Record.Clone` 0.59%, `storage.(*sqliteRecordBatch).add` 0.36% |
| SQLite delta, retained change | `reflect.Value.IsZero` 10.49%, `reflect.Value.Field` 10.29%, `storage.saveSQLiteRecordDelta` 8.64%, `internal/abi.Name.IsExported` 6.38%, `maps.(*Iter).Next` 6.38% | `storage.sqliteBenchmarkRecord` 22.69%, `storage.Record.Clone` 19.78%, `reflect.unsafe_New` 11.63%, `storage.(*sqliteRecordBatch).add` 7.56%, `storage.sqliteBenchmarkOrg` 6.41% |
| Cold reopen, base | `maps.memHashAES` 4.59%, `encoding/json/v2.makeStructArshaler.func2` 4.35%, `runtime.memclrNoHeapPointers` 3.63%, `runtime.tryDeferToSpanScan` 3.39%, `storage.digestSQLiteRecords` 2.54% | `reflect.mapassign_faststr0` 33.36%, `reflect.unsafe_New` 19.45%, `storage.(*ObjectState).PutRecord` 14.85%, `storage.(*SQLiteStore).LoadForSave.func2` 11.12%, `storage.loadSQLiteOrg` 11.01% |
| Cold reopen, retained storage code | `maps.memHashAES` 5.06%, `runtime.tryDeferToSpanScan` 4.34%, `encoding/json/v2.makeStructArshaler.func2` 3.13%, `runtime.scanObject` 2.89%, `runtime.memclrNoHeapPointers` 2.77% | `reflect.mapassign_faststr0` 33.25%, `reflect.unsafe_New` 19.48%, `storage.(*ObjectState).PutRecord` 13.71%, `storage.(*SQLiteStore).LoadForSave.func2` 11.74%, `storage.loadSQLiteOrg` 11.69% |
| Cold reopen, dropped trial | `maps.memHashAES` 5.46%, `maps.(*Iter).Next` 3.47%, `storage.digestSQLiteRecords` 3.35%, `encoding/json/v2.makeStructArshaler.func2` 3.23%, `runtime.tryDeferToSpanScan` 3.23% | `reflect.mapassign_faststr0` 49.33%, `storage.(*ObjectState).PutRecord` 21.75%, `reflect.unsafe_New` 12.55%, `sqlite.(*conn).columnBlob` 6.39%, `sqlite.(*rows).Next` 2.55% |
| Test-cache read/write, base | `linux.Syscall6` 14.82%, `runtime.scanObject` 6.87%, `runtime.tryDeferToSpanScan` 5.53%, `encoding/gob.(*Encoder).encodeStruct` 4.86%, `runtime.memmove` 4.86% | `io.copyBuffer` 37.44%, `reflect.unsafe_New` 21.97%, `startupcache.captureZeroFieldFlags` 19.49%, `reflect.mapassign0` 6.26%, `encoding/gob.(*encBuffer).WriteString` 4.01% |
| Test-cache write, parent | `linux.Syscall6` 14.56%, `runtime.memmove` 10.88%, `runtime.scanObject` 6.53%, `startupcache.captureZeroFieldFlags` 6.26%, `encoding/gob.(*Encoder).encodeStruct` 5.17% | `reflect.unsafe_New` 42.80%, `startupcache.captureZeroFieldFlags` 37.88%, `encoding/gob.(*encBuffer).WriteString` 8.04%, `encoding/gob.(*encBuffer).writeByte` 5.73%, `io.copyBuffer` 2.54% |
| Test-cache write, retained change | `linux.Syscall6` 14.90%, `runtime.memmove` 10.45%, `encoding/gob.(*Encoder).encodeStruct` 6.96%, `startupcache.captureZeroFieldFlags` 6.13%, `reflect.Value.Field` 5.99% | `reflect.unsafe_New` 70.75%, `encoding/gob.(*encBuffer).WriteString` 11.91%, `encoding/gob.(*encBuffer).writeByte` 9.00%, `io.copyBuffer` 4.00%, `startupcache.marshalTestCacheHeader` 2.62% |
| Test-cache read/write, final | `linux.Syscall6` 25.91%, `runtime.scanObject` 6.09%, `runtime.memmove` 5.13%, `runtime.memclrNoHeapPointers` 3.88%, `runtime.tryDeferToSpanScan` 3.88% | `io.copyBuffer` 54.62%, `reflect.unsafe_New` 19.19%, `reflect.mapassign0` 9.02%, `encoding/gob.(*encBuffer).WriteString` 3.14%, `encoding/gob.(*encBuffer).writeByte` 2.40% |
| Persisted anonymous Apex, base | `strings.EqualFold` 16.32%, `runtime.tryDeferToSpanScan` 5.20%, `runtime.memmove` 5.09%, `maps.(*Iter).Next` 4.37%, `runtime.scanObject` 4.37% | `bytes.Clone` 13.50%, `encoding/json/v2.makeStructArshaler.func2` 8.71%, `sqlite.(*conn).columnBlob` 8.49%, `reflect.unsafe_New` 7.49%, `reflect.mapassign0` 6.52% |
| Persisted anonymous Apex, final | `strings.EqualFold` 15.61%, `maps.(*Iter).Next` 5.84%, `runtime.scanObject` 4.70%, `runtime.tryDeferToSpanScan` 4.44%, `runtime.memmove` 4.31% | `bytes.Clone` 12.50%, `encoding/json/v2.makeStructArshaler.func2` 8.63%, `reflect.unsafe_New` 7.72%, `sqlite.(*conn).columnBlob` 7.25%, `reflect.mapassign0` 6.54% |
| Cached Apex test, base | `linux.Syscall6` 18.30%, `runtime.tryDeferToSpanScan` 5.66%, `crypto/internal/fips140/sha256.blockSHANI` 4.14%, `runtime.memmove` 4.14%, `runtime.memclrNoHeapPointers` 3.70% | `io.copyBuffer` 8.18%, `encoding/gob.(*encBuffer).WriteString` 5.77%, `reflect.unsafe_New` 5.52%, `slices.Grow[…]` 3.59%, `reflect.mapassign0` 3.56% |
| Cached Apex test, final | `linux.Syscall6` 24.39%, `crypto/internal/fips140/sha256.blockSHANI` 4.71%, `runtime.scanObject` 4.30%, `runtime.memmove` 3.28%, `runtime.tryDeferToSpanScan` 3.07% | `io.copyBuffer` 6.72%, `reflect.unsafe_New` 5.25%, `encoding/gob.(*encBuffer).WriteString` 5.18%, `slices.Grow[…]` 3.80%, `reflect.mapassign0` 3.57% |

## Validation

| Change and package | Full package | NativeConformance selection | Race | Vet and gofmt |
| --- | --- | --- | --- | --- |
| Scalar record comparison, `internal/storage` | 846 passed, 3 failed | All 4 passed | 846 passed, the same 3 failed, no race reports | Passed |
| Field reuse, `internal/startupcache` | All 81 passed | No matching tests in this package | All 81 passed | Passed |

Storage's three failures also reproduced on the unmodified pinned base. `TestSpreadSuppressionRestoresLegacyPicklistFingerprint` and `TestSpreadSuppressionRestoresPinnedPicklistFingerprint` exposed a suppressed object when loading their pinned inputs. `TestSpreadReleaseNeighborDigest` reported a different serialized-neighbor digest. Full normal and race runs of the retained change completed every case. No test assertion, digest or native expected output was edited.

Each package ran with `go test -count=1 -p 2`, a separate `-run NativeConformance` selection, `-race`, and `go vet -p 2`. Storage's initial normal run reached Go's default ten-minute timeout. The complete normal and race runs used 90- and 120-minute deadlines respectively. The startup-cache package includes the split-cache round-trip and pointer-flag coverage tests. Eight permission-preservation tests initially failed under the cloud shell's 077 umask, which also reproduced on the parent. Full startup-cache validation used umask 022 so the Unix permissions requested by those fixtures were present before each write.

## Reproduction

Use separate base and candidate checkouts with the same Go toolchain, environment and CPU affinity. Build the package benchmark binary with `go test -p 2 -c -o <binary> ./internal/<package>` and run it from that package's directory. For the cold workload, use the benchmark source below in each checkout's storage test package. The measurements supplied it to the unmodified base with a Go test overlay. Run each selection with the following options.

```sh
taskset -c "$cpu" "$binary" -test.run '^$' -test.bench "$selection" \
  -test.benchmem -test.benchtime "$duration" -test.count 10 > samples.txt
taskset -c "$cpu" "$binary" -test.run '^$' -test.bench "$selection" \
  -test.benchtime "$profile_duration" -test.cpuprofile cpu.pprof -test.memprofile mem.pprof
benchstat before.txt after.txt
go tool pprof -top -nodecount=5 cpu.pprof
go tool pprof -alloc_space -top -nodecount=5 mem.pprof
```

| Package | Selection | Sample duration | Profile duration |
| --- | --- | ---: | ---: |
| storage | `^BenchmarkSQLiteSaveDeltaOneRecord$` | 500ms | 4s |
| storage | `^BenchmarkSQLiteColdReopen$` | 500ms | 4s |
| gladecli | `^BenchmarkExecDBReadOnly$` | 350ms | 4s |
| gladecli | `^BenchmarkRedirectedTestWithStartupCache$` | 1x | 4x |
| startupcache | `^BenchmarkTestCache(Write\|ReadFresh)$` | 350ms | 4s each |

Profile percentages are flat shares of sampled CPU or allocated bytes unless identified as inclusive. The profiles include benchmark setup and calibration, whose allocations can dominate after an optimization. Benchstat uses the timed region only.

<details>
<summary>Cold-reopen benchmark source</summary>

```go
package storage

import (
	"path/filepath"
	"testing"
)

// Each iteration opens a fresh SQLite connection to the same seeded file.
func BenchmarkSQLiteColdReopen(b *testing.B) {
	const size = 5000
	path := filepath.Join(b.TempDir(), "org.db")
	seed, err := OpenSQLite(path)
	if err != nil {
		b.Fatal(err)
	}
	if err := seed.Save(sqliteBenchmarkOrg(size)); err != nil {
		_ = seed.Close()
		b.Fatal(err)
	}
	if err := seed.Close(); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		store, err := OpenSQLite(path)
		if err != nil {
			b.Fatal(err)
		}
		org, err := store.LoadForSave()
		closeErr := store.Close()
		if err != nil {
			b.Fatal(err)
		}
		if closeErr != nil {
			b.Fatal(closeErr)
		}
		if got := len(org.Objects["Account"].Records); got != size {
			b.Fatalf("loaded %d Account records, want %d", got, size)
		}
	}
}
```

</details>
