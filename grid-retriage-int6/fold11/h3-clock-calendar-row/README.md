# Calendar row clock comparison

The 57 keys in `keys.tsv` cover APIs 50.0 through 68.0. Each key selects one saved `CalendarSettingsObservation` method and its captured `System.AssertException`. The expected exception message contains the 20-string array emitted by the fixture.

| Method | Original chunk | Running user’s time zone |
| --- | --- | --- |
| utc | 02 | GMT |
| german | 02 | America/New_York |
| berlin | 04 | Europe/Berlin |

The original observations are in `../../chunks/chunk-02.jsonl` and `../../chunks/chunk-04.jsonl`. The corresponding manifests are under `../../oracle-root/`. The named rule and original exact-key classifications are in `advisor/oracle/grid-int6-families/h3-normalization.md` and `h3-harness-classified.tsv` at the repository root.

`baseline.jsonl` and `candidate.jsonl` retain both fresh replays. The companion `.diff.md` files use the literal oracle comparison. In both replays, the fast runner stages a fresh project through `oracle_metadata.project_config` and invokes `glade test`. The default in `internal/config/test_environment.go` independently supplies the configured instant, 2026-05-13 12:00:00 UTC.

`validate.py` checks the exact keys, fixture fingerprints, assertion envelopes, running user’s time zone, timestamp syntax and civil dates. It compares every unlisted array element, other outcome field and unrelated log literally. For a native execution with measured bounds, both endpoints are truncated to whole seconds before checking slot 0. A missing bound or an instant outside its interval leaves the pair open. A fixed row denotes verified harness parity under the named rule. The raw observations preserve each runner’s actual timestamp and both civil dates.

Run `python3 -B validate.py` in this directory for the per-key results. Run `python3 -B -m unittest discover -s . -p test_validate.py` for the regression checks, which cover local midnight, whole-second bounds, clock formats, civil dates and exact comparison of unrelated leaves.

## Fold-11 result

| Compared | Fixed by the named rule | Still open | Literal differences on each replay |
| ---: | ---: | ---: | ---: |
| 57 | 57 | 0 | 57 |

The 57 archived timestamps each matched one verified native execution. The collector recorded the fixture fingerprint, scratch shape, runner digest, UTC publication time and elapsed duration in the same row as the method outcome. Its lease timing record identifies one serial unit. The ledger contains the four methods from that unit in each of 19 successive API batches. For API 50 the lease opening precedes the timer. At every later API the preceding batch's final publication independently bounds the next batch. The later possible timer start accounts for the collector's millisecond rounding. Each timestamp falls within its own whole-second interval.

The native runner digest identifies the collector that emitted each record. Its exact source tree was unavailable. The timing check uses the archived serial schedule, per-row timings and verified lease directly. The provenance columns in `native-clock.tsv` identify the commit, blob, file and line for each record. The gated outcomes are in [validation.tsv](validation.tsv).

Both replays used the debug overlay built from Glade at `3c74e07a3c6989cfce82093fc70da502ece953a5`. The separately built executables had SHA-256 `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03`. All 57 method outcomes also compared equal directly between baseline and candidate.

From the repository root, reproduce a replay with a freshly built Glade binary. To audit native timing, supply a Git checkout containing the C1 ledger commit `9e342924ca830087ae21eda4a150f084fa8c90d1` from `origin/campaign/advisor/oracle-fast-ledger-C1`.

```sh
folder=grid-retriage-int6/fold11/h3-clock-calendar-row
go build -o /tmp/grid-f11-glade ./cmd/glade
python3 -B "$folder/../replay.py" "$folder/keys.tsv" /tmp/grid-f11-glade /tmp/calendar-replay.jsonl
python3 -B "$folder/../native_clock.py" "$LEDGER_REPO" "$folder/native-clock.tsv"
```

All four comparator regressions passed. The focused Go run passed `TestConfiguredUserClockNativeConformance` (14 subtests), `TestConfiguredUserClockIsolation` and `TestDefaultTestClockIsMidweekWeekday`. Revalidating the archived rows reproduced the complete per-key TSV.
