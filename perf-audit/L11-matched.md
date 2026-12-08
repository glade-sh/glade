# L11 Salesforce API 67 matched timing

Mean head wall time was 2319.545 s. Base wall time was 2273.17 s. The head-minus-base delta was +2.04%, calculated as `100 × (mean head wall time − base wall time) / base wall time`.

| Run | nproc | /proc/loadavg before run | Exit code | Result | Wall (s) | Test (s) |
| --- | ---: | --- | ---: | --- | ---: | ---: |
| Head 1 | 5 | `3.25 2.51 1.20 1/183 4564` | 0 | PASS | 2358.67 | 2352.31 |
| Base | 5 | `0.38 0.49 0.51 3/193 5246` | 0 | PASS | 2273.17 | 2266.22 |
| Head 2 | 5 | `0.30 0.51 0.38 1/200 6054` | 0 | PASS | 2280.42 | 2272.43 |

Each run matched all 285 Salesforce cases, including 72 compile/metadata rows and 213 DOM rows. All 32 diagnostic comparisons matched. No subtest failed.

## Reproduction

Both detached worktrees ran on the same container. Head was `8e20610c320bdc91193b1f7fdaa9c520084dc9bf` and base was `1f2a16b1a289c55c5e298e8b56e7a2109c4822c7`.

The runs used Go 1.27.4 with CGO enabled, Node 22.23.5, and Playwright 1.60.0. The effective Go scheduler width for the completed series is unknown because its run record omits `GOMAXPROCS`. In each worktree, `npm ci` installed the locked dependencies in `third_party/lwc` and `lwcruntime`. The Playwright browser download returned HTTP 403. The test helper launched the installed Chromium 156.0.8078.79 through `GLADE_LWC_BROWSER_EXECUTABLE=/usr/bin/chromium`.

Both worktrees completed `go test -count=1 -run XXX ./internal/lwc/compile` against the shared Go cache before measurement. Each timed run used its worktree as `GLADE_HOME`. A private mount namespace supplied Debian GNU time at `/usr/bin/time`. The three runs executed serially in the order shown.

```sh
GLADE_LWC_BROWSER_PAGES=1 /usr/bin/time -p go test ./internal/lwc/compile -count=1 -timeout=40m -run 'TestL11SalesforceConformanceAPI67' -v
```

## Session with interrupted base attempts

The earlier head run passed. Two base attempts then lost their execution sessions before reporting a result. The resumed base run reached the 40-minute timeout, and the subsequent head run passed. Both passing head runs matched 285/285 Salesforce cases, observed 213/213 DOM rows, and matched 32/32 diagnostics.

| Run | nproc | /proc/loadavg before run | Exit code | Result | Wall (s) | Test (s) |
| --- | ---: | --- | ---: | --- | ---: | ---: |
| Head 1 | 5 | `0.78 0.83 0.47 1/188 3566` | 0 | PASS | 2243.43 | 2238.73 |
| Resumed base | 5 | `0.55 0.35 0.24 1/224 5038` | 1 | FAIL | 2414.37 | 2400 (timeout) |
| Head 2 | 5 | `0.75 0.61 0.47 1/233 5814` | 0 | PASS | 2268.59 | 2260.32 |

The first failure for `TestL11SalesforceConformanceAPI67` was `panic: test timed out after 40m0s`. Go listed the top-level test at `40m0s` and reported no subtest failure. The two head runs averaged 2256.01 s wall time. The −6.56% delta for this session uses the elapsed time to the base timeout.

The interrupted series recorded `GOMAXPROCS=1`. Reproduce its measured runs with that setting.

```sh
GOMAXPROCS=1 GLADE_LWC_BROWSER_PAGES=1 /usr/bin/time -p go test ./internal/lwc/compile -count=1 -timeout=40m -run 'TestL11SalesforceConformanceAPI67' -v
```
