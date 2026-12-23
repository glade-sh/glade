# API 68 campaign replay for incidents, grants, and volatile observations

The Glade build uses the campaign fork `399b57715c75d1dae4124c60a2ce917d28a0a45f`. The literal comparator comes from `2033c98b23`. The previous narrowed comparator is `7c8e3d9836`. All three comparisons use the same native keys and the previous round's Glade binary. [Native shape model](../../docs/api68/api68-volatile-model.md)

The alternate saved hash wrapper is the only previous difference that becomes equal in this round. All 19 rows have the bound thrown exception and the same three-call identity relationship as the assertion wrapper. Both hash shapes require canonical Integer spelling. The Decimal fixture's five positive-cause matches and 14 different-cause results reproduce the narrowed comparison.

All 418 keys were freshly executed with the pinned build and replay runner.
The literal, previous and model comparator verdicts agreed key by key between
the archived and fresh runs.

The fold25 ownership roster remains unavailable on the replay host. C line ranges identify the exact candidate rows, including overlapping candidates where the ledger leaves the assignment open.

## Native and replay evidence

C rows in each range run from API 50.0 through 68.0 in ascending order. The last
line identifies API 68.0. A resolved difference passed only with the campaign comparator.

| Observation | C lines | Resolved differences | Literal matches | Still different | Replay gaps |
| --- | --- | ---: | ---: | ---: | ---: |
| U0354 Decimal postfix incident, identical causes at 51.0, 56.0, 59.0, 63.0 and 65.0 | 1–19 | 5 | 0 | 14 | 0 |
| Saved access control | 894–912 | 0 | 19 | 0 | 0 |
| U0077 named saved incident | 15163–15181 | 19 | 0 | 0 | 0 |
| Additional saved incident control | 15771–15789 | 19 | 0 | 0 | 0 |
| Additional saved incident with a different cause | 17899–17917 | 0 | 0 | 19 | 0 |
| U0077 alternate saved-incident candidate | 18013–18031 | 19 | 0 | 0 | 0 |
| U0160 identity-hash invariant | 19400–19418 | 19 | 0 | 0 | 0 |
| U0127 saved incident at 60.0–68.0 and lower-version controls | 20293–20311 | 19 | 0 | 0 | 0 |
| U0077 alternate saved-incident candidate | 21813–21831 | 19 | 0 | 0 | 0 |
| Additional saved incident control | 22288–22306 | 19 | 0 | 0 | 0 |
| Additional saved incident control | 25290–25308 | 19 | 0 | 0 | 0 |
| U0127 saved incident | 25708–25726 | 19 | 0 | 0 | 0 |
| U0077 alternate saved-incident candidate | 25746–25764 | 19 | 0 | 0 | 0 |
| Alternate identity-hash wrapper | 26449–26467 | 19 | 0 | 0 | 0 |
| U0163 truncated Lead ID | 28368–28386 | 0 | 0 | 19 | 0 |
| Permission-inventory checksum candidate | 29166–29184 | 0 | 0 | 19 | 0 |
| U0420 permission-inventory checksum and lower-version controls | 37431–37449 | 0 | 0 | 19 | 0 |
| Unordered profile-grant inventory | 54075–54093 | 0 | 0 | 19 | 0 |
| Literal platform-event clock control | 103703–103721 | 0 | 2 | 17 | 0 |
| U0172 assignment-chunk candidates and controls | 115787–115805 | 0 | 19 | 0 | 0 |
| U0198 typed system error | 128935–128953 | 19 | 0 | 0 | 0 |
| U0215 anonymous access recapture | 170013–170031 | 0 | 0 | 19 | 0 |

| API | Replayed pairs | Previous equal | Previous different | Newly equal | Equal | Different |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 68.0 | 22 | 14 | 8 | 1 | 15 | 7 |
| 67.0 | 22 | 14 | 8 | 1 | 15 | 7 |
| 50.0–66.0 | 374 | 226 | 148 | 17 | 243 | 131 |
| Total | 418 | 254 | 164 | 19 | 273 | 145 |

Of the 273 equal pairs, 40 also match the literal comparator and 214 already
matched in the previous round. The 19 newly equal pairs are C:26449–26467.
There are no incompatible, unobserved, or missing-side pairs in this set.

The Decimal ledger entry is [U0354 in g3fix-082.tsv](../../internal/apextest/testdata/conformance/g3fix_ledger/g3fix-082.tsv#L2). [U0317 in g3fix-049.tsv](../../internal/apextest/testdata/conformance/g3fix_ledger/g3fix-049.tsv#L4) covers the API 51.0 permission-inventory checksum.

The fold25 roster is needed to map U0408, select the second U0077 probe and
establish coverage of the 170 assigned pairs. [Literal controls and outstanding evidence](../../docs/api68/api68-volatile-model.md#literal-controls-and-outstanding-evidence)

## Replay digests

- Glade build `c624b5c15c3207ec47df6ab0630b8009e90a07306a84ba864823c88ff6905724`
- Literal comparator `a09979674196c8dea4baee26f6802a0946196bb61f39fa3f4c57879fccfe81d8`
- Previous comparator `87a69972357ab51eac446d95dc5a8e5c26cd665d00ce10d2a8e02b8ca17f097e`
- Model comparator `77dfa4c925ba0365cb9d78fb196d7a31b5b3b0948864398a492d52f64ba96633`
- Replay runner `2c43445561b15fe5c6c514113ee25f6ca95f68cf8f4497000a14620b6daf6b23`

## Checks

The version, saved-shape and exception-type test commits reproduced their
failures before the corresponding fixes. The 24 comparator tests passed on a
clean archive with the archived replay inputs and passed again with the fresh
inputs. Removing any of the ten list-incident bindings fails its witness test.
Removing the positive Decimal cause fails all five historical match tests.

`gofmt -l` printed no files. CGO-enabled `go vet -p 2` passed for
`internal/apextest`, `internal/vm` and `internal/repoguard`. Seven focused Apex
tests and two focused VM tests passed with `-p 2`. No product Go packages
changed. Bump class is none.

- [Incident and execution-value controls](../../docs/native-evidence/g3fix_ledger/g3fix-060.md)
- [Repeated Decimal and saved-incident controls](../../docs/native-evidence/g3fix_ledger/g3fix-082.md)
- [Profile grant capture facts](../../internal/apextest/testdata/conformance/standard_profile_account/RUN-FACTS.txt)
