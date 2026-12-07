# Before-insert trigger helper invocation

Compared 2 keys, fixed 2, still open 0.

Both observations come from `remaining-1adde04896fbb3604915b90d` at APIs 50.0 and 51.0,
respectively, in lines 3548 and 3549 of `grid-retriage-int6/chunks/chunk-09.jsonl`. The
test calls a private void helper with the first record in `Trigger.new`.
Salesforce completes the insert, assigns an ID and stores the description
written by the helper. The test reports those values in an intentional
`System.AssertException`.

The pinned baseline at `3c74e07a3c6989cfce82093fc70da502ece953a5` stopped at
the helper call with `UnsupportedFeature` at both APIs. The candidate matches
the complete native outcome at each API, including the serialized text in the
assertion message. [Exact outcomes](observations.jsonl)

Each run used `build-oracle-glade.py` and `oracle-glade-fast.py` with
the source entry at line 234 of `oracle-root/manifest-chunk-09.jsonl`, the exact API, and a probe ID file
selected from the row-key TSV. Comparison used `oracle-diff.py`'s raw
`compare` function, as in the campaign's `replay_chunk.py`.

The invoked cases in `TestTriggerHelperDeclarationsNativeConformance` failed
before the fix at APIs 62.0, 67.0 and 68.0. The candidate passed all four
variants at those APIs and the focused trigger declaration and scope tests.
The native fixtures and the existing throwing-helper assertions are intact.
Overload selection and other helper signatures have no native observation in these keys.
The runtime cache fingerprint tests also passed, including the case that changes
only the trigger helper body.

The repository guard suite reported 7,253 findings across three public-release
checks. Rerunning those checks on the group parent
`3c37e209203d18309bad45d5daab8891eef25ea3` produced the identical findings.
The local PR check flagged the `testRuntimeCacheABI` bump assigned to the release
cut by the repository guide.

| Overlay | Binary SHA-256 |
| --- | --- |
| Baseline | `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03` |
| Candidate | `6e5f97cb39b3ecba32df97b577c2a748433a3498371d6c89b340c34367b9a041` |
