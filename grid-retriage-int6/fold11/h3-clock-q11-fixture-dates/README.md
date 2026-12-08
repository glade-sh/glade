# Q11 fixture dates

These 57 keys cover the saved methods `locale0ThisWeek`, `locale0NextWeek`, and `locale1ThisWeek` at APIs 50.0 through 68.0. The first method is in chunk 07. The other two are in chunk 04. The original native results are in the `native` field of each exact probe/version row in `../../chunks/`.

The method reads `System.now().dateGmt()`. The validator checks each Glade observation against the UTC date of the default Glade clock, then checks the Sunday anchor and day offsets. It verifies the Contact ID prefix and checksum, maps identities by first appearance, and compares ordered rows, names, offsets, other payload fields and the method envelope. The focused regressions include changed weekdays, IDs, row ordering, unrelated leaves and structural delimiter escaping.

The C0 and C1 native ledgers supplied no executions for these three probes. The fixture’s own clock reads and the separate C14 conformance run cannot date the archived Q11 executions independently. The per-key report retains the outcome of the structural comparisons and marks the native clock gate as unwitnessed.

Run `python3 -B validate.py` from this directory to reproduce `validation.tsv`. Run `python3 -B test_validate.py` for the focused comparator checks. See the original [clock rule](../../../advisor/oracle/grid-int6-families/h3-normalization.md).

## Fold-11 result

| Compared | Fixed by the named rule | Still open | Literal differences on each replay |
| ---: | ---: | ---: | ---: |
| 57 | 0 | 57 | 57 |

All 57 baseline and candidate projections agree with their native counterparts on the Sunday-relative dates, Contact identities and unlisted leaves. Each Glade clock gate passed. Independent UTC date evidence for the original Q11 execution is missing on every key. The evidence search covered native ledgers C0 at `ea672133b9e83c7ff08af582d1b806ba1c3bec69` and C1 at `9e342924ca830087ae21eda4a150f084fa8c90d1`. See [validation.tsv](validation.tsv).

Both builds from `3c74e07a3c6989cfce82093fc70da502ece953a5` produced overlay SHA-256 `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03`. The direct comparison between the two fresh replays was equal on all 57 keys. From this folder, run `python3 -B ../replay.py keys.tsv /tmp/grid-f11-glade /tmp/q11-replay.jsonl` for a fresh replay.

All seven comparator regressions passed. The focused Go run passed `TestSOQLClockC14NativeConformance` (12 subtests). Revalidating both saved replay files reproduced the complete per-key TSV.
