# Rank 8 follow-up · Visualforce page registration

Discarded the prototype. Reuse accepted two pages that fold24 rejected. The second cold Workload D comparison saved 0.44%, below the 5% threshold.

Fold24 already supplies the semantic gate’s controller compilation on ordinary runs. The temporary Go overlay passed the original full index and diagnostics through compile-exclusion retries, preserving the project identity check. It also passed successfully parsed custom components from preflight into the strict registration index. Component invocation and expression checks still ran.

## Equivalence

- `TestRegistrationComponentSidecarEditBetweenPasses` replaced a valid component metadata sidecar with unterminated XML after preflight. Within the registration loader, fresh validation returned an empty registry and an XML error for Plain followed by Probe. Reuse registered both pages with zero diagnostics. Matching the controller compilation and component path did not establish the generation of the component metadata.
- `TestRegistryCompileRetryEquivalence` byte-compared ordered names, published definitions and markup, stored and returned diagnostics, and registry-dependency flags. Eight stable snapshots matched across both builds and both controller compilation paths. They covered a rejected controller, a component-only edit, erroneous page markup and an all-rejected registry, each with and without an unavailable dependency.
- Five cold CLI comparisons covered those edits and a missing package. Case order, status, messages, exclusions and coverage matched after removing only the audit’s checked elapsed-time fields. On a traced method, the two debug messages, structured events, governor readings and coverage matched exactly. All seven trace events matched after removing span durations. Raw trace bytes differed.

## Measurements

Base `d4aef254b4b520cfe5a767fd6829992d0ce4b396`, Go 1.27.4, CGO enabled, Linux/amd64. Benchstat compared ten samples per build in alternating order for the focused benchmark and the small CLI. Both used one Go worker. The registration benchmark reset the Visualforce generation cache on each iteration and disabled persistent gate caching. The project contained 39 Apex classes, three pages and eight components.

| Workload | Base → trial wall | Allocated bytes | Allocations |
|---|---:|---:|---:|
| Registry compile retry, 400 ms target | 57.52 → 18.56 ms (−67.73%, p < 0.001) | 9.071 → 2.950 MiB | 61.66k → 26.73k |
| Cold CLI, three selected methods | 1.956 → 1.881 s (p = 0.796) | 261.41 → 255.25 MiB | 1,748,304 → 1,713,510 |
| Workload D, 3,999 methods, trial first | 205.344 → 204.447 s | 14.033 → 14.019 GiB | 166,659,277 → 166,375,742 |

CPU profiles of the focused benchmark attributed 5.39 of 13.04 sampled seconds to controller compilation on the base and zero of 6.51 seconds on the trial. Custom component validation accounted for 2.77 and 4.02 seconds, respectively. Expression source loading accounted for 1.12 and 1.71 seconds. The profiles used different iteration counts.

The CLI used fixed project paths, cold Glade caches, coverage, phase counters and a reset empty duration history. Small CLI allocations are medians of three separate process measurements. All ten small pairs matched on stderr and on duration-stripped stdout. Raw stdout differed in every pair.

Workload D used the audit’s pinned external revision and four effective workers. The initial base-first pair took 221.783 → 191.402 s. Tool builds overlapped its start, and the semantic gate alone took 41.83 → 16.36 s. The reverse-order repeat in the table spent 21.14 → 21.49 s in that gate. The separate trial-first allocation pair took 203.745 → 201.936 s.

All six D runs returned exit 100 with 825 passes, 14 failures and 3,160 compile errors. Ordered test outcomes and exclusions matched. Raw stdout differed, and six stderr timestamps differed in each pair. Removing only numeric duration fields as specified by the audit produced byte-identical reports in the initial and allocation pairs. In the reverse-order repeat the base covered 4,857 lines and the trial covered 4,852 of 5,857. The first base run also covered 4,852. The workload did not establish coverage equivalence.

## Verification

Only this report is committed. `gofmt -l` listed no investigated source file. `go build -p 2 ./...` and `go vet -p 2 ./internal/visualforce ./internal/apextest` passed.

On the retained tree, focused `go test -p 2 -count=1 -timeout=0` runs passed 20 Visualforce tests, 13 Apex runner tests and the VM registry clone test, both ordinarily and with `-race`. These included 21 native conformance tests. The two fold24 tests, `TestRejectedOnlyVisualforcePageIsUnknownByName` and `TestRejectedOnlyVisualforcePageStaysUnknownAcrossRuntimeRoutes`, also passed on the trial, including patch and startup-cache restore.

The unfiltered `go test -p 2 ./internal/repoguard -count=1` failed on the pinned base and report tree. `TestPublicReleaseData` reported the same two redacted findings in files tracked at the base.
