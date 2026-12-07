# Week-window clock comparison

Each probe covers every API from 50.0 through 68.0. The probe and API together identify one saved method outcome. The fixture seeded Contact day offsets from −21 through 21. Salesforce returned the local date, weekday, and minimum offset, maximum offset and count for eight date literals in a captured assertion.

| Probe | Chunk | Saved method | Time zone / week starts | Native today | Native clock | Verdict (19 keys each) |
| --- | --- | --- | --- | --- | --- | --- |
| `methodfixture-250d65a675291dbd436fd220` | [07](../chunks/chunk-07.jsonl) | GapProbe62.weeksUS | America/Los_Angeles / Sunday | 2026-11-24 | Pass | Fixed |
| `methodfixture-642f5a14d928fb3d26991649` | [04](../chunks/chunk-04.jsonl) | GapProbe62.weeksGB | GMT / Monday | 2026-11-25 | Pass | Fixed |
| `methodfixture-71412fe3f32b04bfd455edbb` | [02](../chunks/chunk-02.jsonl) | GapProbe67.weeksUS | America/Los_Angeles / Sunday | 2026-11-25 | Missing | Open |
| `methodfixture-a55dcf9061d99437fa22bbbb` | [04](../chunks/chunk-04.jsonl) | GapProbe67.weeksGB | GMT / Monday | 2026-11-25 | Missing | Open |

The baseline and candidate replays at Glade `3c74e07a3c6989cfce82093fc70da502ece953a5` both observed `2026-05-13` in each fixture's time zone. The replays agreed on every outcome. Both passed the local-date check. The weekday, locale, time zone, eight windows clipped to the seed range, and their counts matched the [week-window rule](../../advisor/oracle/grid-int6-families/h3-normalization.md). All remaining fields matched literally.

**Verdict.** Both literal diffs reported 0 equal and 76 different. The C1 execution lease established a single civil date for both `GapProbe62` methods. The C0 and C1 archives supplied no execution-bound clock for either `GapProbe67` method. **38 fixed, 38 open.**

## Native capture times for GapProbe62

The lease opened at 06:23:19.033300 UTC and closed at 06:38:06.191981 UTC on 2026-11-25. Both ends fell on November 24 in Los Angeles and November 25 in GMT. Publication times below are UTC on November 25.

| API | weeksUS captured at | Elapsed (s) | weeksGB captured at | Elapsed (s) |
| --- | --- | --- | --- | --- |
| 50.0 | 06:23:58.357404 | 39.303 | 06:23:58.357001 | 39.302 |
| 51.0 | 06:24:48.748394 | 46.431 | 06:24:48.748163 | 46.431 |
| 52.0 | 06:25:26.484034 | 31.246 | 06:25:26.483588 | 31.246 |
| 53.0 | 06:26:12.214682 | 40.475 | 06:26:12.214404 | 40.475 |
| 54.0 | 06:27:00.102942 | 42.34 | 06:27:00.102649 | 42.34 |
| 55.0 | 06:27:40.295647 | 35.816 | 06:27:40.295337 | 35.815 |
| 56.0 | 06:28:23.988958 | 39.503 | 06:28:23.986568 | 39.501 |
| 57.0 | 06:29:00.491685 | 32.26 | 06:29:00.491285 | 32.26 |
| 58.0 | 06:29:39.581786 | 32.389 | 06:29:39.581520 | 32.389 |
| 59.0 | 06:30:23.919213 | 38.919 | 06:30:23.918695 | 38.918 |
| 60.0 | 06:31:02.223091 | 33.026 | 06:31:02.222655 | 33.025 |
| 61.0 | 06:31:48.043254 | 40.655 | 06:31:48.042892 | 40.655 |
| 62.0 | 06:32:28.082555 | 34.359 | 06:32:28.082210 | 34.359 |
| 63.0 | 06:33:23.725824 | 50.288 | 06:33:23.725569 | 50.288 |
| 64.0 | 06:33:59.471667 | 31.586 | 06:33:59.471410 | 31.586 |
| 65.0 | 06:34:51.183352 | 44.135 | 06:34:51.179424 | 44.132 |
| 66.0 | 06:35:39.304112 | 42.785 | 06:35:39.302836 | 42.783 |
| 67.0 | 06:36:23.330515 | 37.509 | 06:36:23.330277 | 37.509 |
| 68.0 | 06:37:01.543981 | 34.144 | 06:37:01.541702 | 34.142 |

The source packet is `grid-retriage-int6/fold11/h3-clock-week-windows` at `edf72ababd`. The execution timing comes from the C1 ledger (`9e342924ca`).
