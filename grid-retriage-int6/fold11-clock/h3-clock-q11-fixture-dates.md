# Q11 fixture dates

At each API from 50.0 through 68.0, all three saved methods of `DootSoqlQ11TestB1031` reported `2026-11-25` for `System.now().dateGmt()` and `2026-11-22` for the preceding Sunday. The original packet's native clock table had no entries. Neither the C0 nor the C1 ledger supplied an independent UTC date for any of these executions.

The baseline and candidate replays at Glade `3c74e07a3c6989cfce82093fc70da502ece953a5` agreed on every method outcome. Both reported `2026-05-13` for the configured UTC date and `2026-05-10` for Sunday. The table gives the Birthdate values in query order. Each key pairs the probe with one of the 19 API versions.

| Probe | Chunk | Method | Salesforce Birthdates | Glade Birthdates (both replays) |
| --- | --- | --- | --- | --- |
| `methodfixture-74d7fa5a0ee6d4a465673ac5` | [07](../chunks/chunk-07.jsonl) | locale0ThisWeek | 2026-11-23, 2026-11-22 | 2026-05-11, 2026-05-10 |
| `methodfixture-d3c775a6fc9f1975c20040cc` | [04](../chunks/chunk-04.jsonl) | locale0NextWeek | No rows | No rows |
| `methodfixture-ef45fcc97c7b110f8b0da4e8` | [04](../chunks/chunk-04.jsonl) | locale1ThisWeek | 2026-11-23 | 2026-05-11 |

**Verdict.** Both literal diffs reported 0 equal and 57 different. Both Glade clock checks passed. The Sunday-relative offsets, ordered rows, names, Contact identities by first appearance, and remaining fields matched under the [Q11 clock rule](../../advisor/oracle/grid-int6-families/h3-normalization.md). All 57 keys lack the required independent witness for the native date. **0 fixed, 57 open.**

The source packet is `grid-retriage-int6/fold11/h3-clock-q11-fixture-dates` at `edf72ababd`. The capture search covered C0 (`ea672133b9`) and C1 (`9e342924ca`).
