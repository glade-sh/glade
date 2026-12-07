# d1-debug-record-count

Compared 29 exact keys. Fixed 0. Still open 29. Already equal on the baseline 0.

The baseline was built at `3c74e07a3c6989cfce82093fc70da502ece953a5`. Both runs used the checkout’s debug overlay, per-chunk manifests and exact API selections. The comparisons use `oracle-diff.py` on the observed native and replay outcomes, as in `replay_chunk.py`. The row-key TSV SHA-256 is `5d07f5915413f0bc72101b25852f513ea96479411d12e139b80fcf002b794c4b`.

The [observations](observations.jsonl) group identical outcomes from the same probe and chunk and list every API version in each group. Each row includes the native, baseline and candidate payloads.

## Findings

- The consumed postfix increment on a Decimal list element reaches a platform fault before the test writes its first debug line. The selected APIs are 50–59. The same fixture also faults at 60–68 in the original chunk. The native errors contain incident numbers that vary by invocation. The regression checks the fault type, stable message and empty log, with controls for a standalone increment, scalar increment and bounds checking.
- For the other 19 keys, the native sequence repeats in its entirety. The strict comparisons retain both copies. In 17 keys a neighboring API records the same sequence once. The nine JSON error messages from `loose-a848402870f03d5a9b04a246` occur twice at API 62 and once at 61 and 63. The two `loose-ba1bebf2f752a5d5f00cf609` captures each contain two equal lines from a fixture with one debug call.

## Regression coverage

The pre-fix regression logged the Decimal value 2 and returned successfully at 50, 59, 60 and 68. The fix handles a Decimal declaration initialized by postfix increment of a Decimal list element in a saved test. The runtime uses the stable platform-fault message. The original captures retain their per-invocation incident identifiers.

The candidate faults with an empty debug array at all ten selected Decimal keys. The remaining message difference is the incident identifier. In each of the other 19 keys, the candidate emits the fixture’s full sequence once, and the native capture contains that sequence twice, with the native text encoding of literal pipes. All 29 keys remain open in the exact comparison.

## Focused candidate checks

- `internal/apextest` passed `TestIncrementValueRoutesNativeConformance`, `TestIncrementValueRoutesPostfixCommentsConformance`.
- `internal/vm` passed `TestDecimalIndexPostfixTestMethod`.

## Replay binaries

- Baseline SHA-256 `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03`
- Candidate SHA-256 `613b93fb77326c9d1e538351e5698d642aee12624fba00ba2fecf0405ec87f4f`
