# Week-window clock comparison

The 76 keys in `keys.tsv` select saved Apex test methods at API versions 50.0 through 68.0. Each fixture inserts one Contact at each whole-day offset from −21 through 21, queries eight date literals and emits the minimum offset, maximum offset and count in a captured assertion failure.

| Saved method | Native chunk | Fixture time zone | Week starts |
| --- | --- | --- | --- |
| GapProbe62.weeksUS | 07 | America/Los_Angeles | Sunday |
| GapProbe62.weeksGB | 04 | GMT | Monday |
| GapProbe67.weeksUS | 02 | America/Los_Angeles | Sunday |
| GapProbe67.weeksGB | 04 | GMT | Monday |

The native observations are in `../../chunks/chunk-{02,04,07}.jsonl`. The matching files in `../../oracle-root/` bind each probe to its class, method and dependency sources. The rule and original key classifications are in `advisor/oracle/grid-int6-families/h3-normalization.md` and `h3-harness-classified.tsv` at the repository root.

`baseline.jsonl` and `candidate.jsonl` retain the exact-key Glade replays. The corresponding `.diff.md` reports compare the raw outcomes to the native captures. Each Glade project stages the selected manifest at the requested API and uses the VM's default test clock from `internal/config/test_environment.go`. The validator checks `today` against that instant in the fixture time zone. Native date validation uses the execution interval bound to the original native result when available.

For each of the three observations, the validator checks the serialized date, the numeric Sunday-based weekday, the fixture user’s locale and time zone, and all eight date windows against the seeded range. It compares all remaining payload and method-result fields exactly. A fixed disposition requires both Glade replays and the native clock gate to pass.

Run `python3 -B validate.py` in this directory for the per-key results and `python3 -B -m unittest discover -s . -p test_windows.py` for the focused regression. The regression exercises Sunday and Monday starts, clipping at both ends of the seed range, leap-year February, corrupt counts, variable capture delimiters, extra leaves and the midnight boundary in the fixture time zone.

## Fold-11 result

| Compared | Fixed by the named rule | Still open | Literal differences on each replay |
| ---: | ---: | ---: | ---: |
| 76 | 38 | 38 | 76 |

Both `GapProbe62` selections have execution-bound native evidence across all 19 APIs. Their recorded leases opened and closed on a single civil date in each fixture's time zone. The same lease is recorded on the exact observed method, source binding, shape, runner and API. This places the execution on November 24 in Los Angeles and November 25 in GMT. Each Glade replay observed May 13 at the configured default instant. The weekday, eight clipped query windows, counts and unrelated leaves passed on both replays.

The C0 and C1 archives contain no execution-bound witness for either `GapProbe67` selection. Those 38 rows remain open. The exact native and replay dates, independent clock gates and per-key dispositions are in [validation.tsv](validation.tsv).

The two builds from `3c74e07a3c6989cfce82093fc70da502ece953a5` produced overlay SHA-256 `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03`. Baseline and candidate method outcomes also compared equal directly on all 76 keys.

From this folder, run `python3 -B ../replay.py keys.tsv /tmp/grid-f11-glade /tmp/weeks-replay.jsonl` for a fresh replay. To audit the native evidence, run `python3 -B ../native_clock.py "$LEDGER_REPO" native-clock.tsv` against C1 ledger commit `9e342924ca830087ae21eda4a150f084fa8c90d1`.

All three comparator regressions passed. The focused Go run passed `TestDateLiteralUsesLocalCalendarDateAcrossUTCBoundary`, `TestExecuteDateLiteralPredicates` and `TestExecuteExtendedDateLiteralPredicates`. Revalidating the archived rows reproduced the complete per-key TSV.
