# Go build and test setup

**Keep the current build graph. Plan an exact-key GOCACHE trial for release and local lanes.** Delivered saving per full gate is 0 s. A cgo fixture reproduced a stale executable after an external header changed at the same path.

## Measurements

Base `9d77076758377cf45f1b860faf714e849daa2991`, Linux/amd64, Go 1.27.4, CGO enabled, populated module cache. The full builds ran `go build -p 1 -debug-actiongraph="$GRAPH" ./...`. The first checkout used GOMAXPROCS=2. The relocated checkout used GOMAXPROCS=1 with one CPU of affinity. Other measurements shared the four-CPU quota.

| Workload | First or cold | Repeat or restored | Equivalence and work performed |
|---|---:|---:|---|
| Full module, same checkout | 182.459 s | 9.968 s | Identical empty output, exit 0. Go package builds 393 → 0, cgo runs 6 → 0, five links each. |
| Full module, relocated checkout | 563.323 s | 359.597 s + 4.730 s extraction | Go package builds 394 → 81, cgo runs 6 → 1, five links each. Separate output-directory builds yielded five byte-identical executables. |
| Project test setup, fresh output paths | 523.885 s | 14.763 s | `go test -p 1 -c ./internal/project`. Identical executable. Package builds 33 → 0, vet actions 329 → 0, one link each. |
| Apex parser, ten alternating pairs | 69.201 s | 0.148 s | Benchstat −99.79%, p < .001. Same package build, empty GOCACHE on each cold run. Warm action graph recorded zero tool commands. |

The relocated snapshot included module builds and other local Go actions. The trial copied the cache in 6.202 s and packed 963,901,440 bytes in 3.459 s. A separate archive integrity trial took 23.670 s to hash on the producer, 1.794 s to verify on the consumer and 13.408 s to extract. Full build rows are single wall observations. Hosted transfer and hit rates remain unmeasured. `go list -deps -test ./...` listed 690 entries. The project test graph included 25 test variants.

For the focused parser trial, run `go build -p 1 github.com/glade-sh/apex-parser`. Separate pprof runs sampled 1.70 → 0.11 CPU s in the Go driver. A measurement-only build of that driver recorded 76,949,032 → 32,216,288 allocated bytes and 281,827 → 77,683 allocations at exit. The cold parser Go compiler profile sampled 0.56 CPU s, 39.70 MiB and 262,186 allocated objects. C tool heaps and whole-gate allocations were outside these profiles.

## Cache plan

1. Hash a versioned, length-delimited input manifest with SHA-256. Include source contents, uncommitted build inputs, embeds, local module replacements, module/workspace manifests and sums, and the checkout path for path-sensitive builds. Include the Go distribution digest, OS, architecture and microarchitecture, experiments, tags, trimpath, race, PGO, linker and cgo settings. Identify the native compiler, assembler, linker, sysroot, external headers and libraries, and pkg-config inputs by content or immutable image digest. Partition by release target and local lane, including the separate no-CGO parser check.
2. Seed an empty private GOCACHE with the lane's builds and compile-only test commands. Publish the archive and its digest in a trusted receipt after producer success. Use a digest-named directory for local repeats. On a fresh worker, verify the key and archive digest, then extract into a private directory. A miss or corrupt archive starts cold. Execute every original command with its test counts, flags and order.
3. Compare against the release lane's existing target/toolchain/go.sum/revision cache and prefix restore. Include key generation, publication, transfer, verification and hit rate. Test dirty source, flag and toolchain changes, worker relocation, failed production and corrupt restores. Compare full outputs, statuses and product bytes before adoption.

The external-header probe changed a macro from 1 to 2. With the original cache it still printed 1. Including the new header digest in the cache path produced 2 and matched the cold executable byte for byte.

The companion report records an independent run at the same base. [Additional measurements and counterexamples](FOLLOWUP-2-5.md)
