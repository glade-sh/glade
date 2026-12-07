# H3c–f normalization proposal

The [classification](h3-harness-classified.tsv) covers all 649 probe and API-version pairs in [the H3 list](h3-harness.tsv). Each row refers to the native outcome in `grid-retriage-int6/chunks/chunk-NN.jsonl` on `origin/grid-retriage-int6` and the Glade outcome in `grid-retriage-int6/results/grid-int6-NN[-hi].jsonl` on the corresponding `origin/cloud-results/grid-int6-NN[-hi]` ref. Use the high-memory outcome when it covers the same probe and version.

Match the exact probe ID, version, fixture shape and Apex method before applying a rule. Validate the expected outcome structure and payload type on each side. Compare method, status, exception type, all unlisted leaves and unrelated log lines exactly. Decode JSON only inside the named probe's observation. Recognize the literal pipe entity `&#124;` at the capture delimiter or at the structural separators of a validated R5 line. Keep the raw observations. Record a mismatch when the shape or an invariant fails.

## HARNESS

| Rule | Rows | Token and matching rule |
| --- | ---: | --- |
| `seed_country` | 57 | In the exact `OBS` payload, allow the captured pair `US` and JSON null only at `$.orgRow.Country` and `$.userRow.Country`. Keep locale, formatted text, parsing results and exceptions exact. |
| `object_identity_hash` | 38 | In `C126HASH_005`, require signed 32-bit integers at `sameFirst`, `sameAgain` and `other`. Replace them with equivalence labels assigned in that order. Require `sameFirst == sameAgain` and `sameFirst != other`. Keep structural equality and any non-identity values exact. |
| `seed_site_count` | 30 | In the `OBS` payload of the two captured Site/Network probes, allow the string-valued `$.siteCount` pair `"0"` and `"1"` for the native empty inventory and Glade's local seed. Keep every Site and Network API result exact. |
| `unordered_profile_grants` | 19 | After `PROFILE_CAPTURE:`, compare `$.profiles` as a multiset of complete canonical JSON records, preserving duplicate multiplicity. The query has no ORDER BY. Compare each name/license pair and grant flag, `$.matches`, and `$.first` exactly. |
| `lead_dml_id_prefix` | 19 | In `run`'s `updLead` message, replace only the 12-character token matched by `(?<=Update failed\. First exception on row 0 with id )00Q[A-Za-z0-9]{9}$` with a typed 12-character Lead ID token. The fixture calls `e.getMessage().left(60)`. Keep the error prefix, the Case and Lead exception types, and the access observations exact. |
| `createddate_natural_tie` | 1 | At API 56.0, require booleans for natural_dates_equal and natural_selected_original and an integer for natural_selected_count. If the natural timestamps differ, ORDER BY CreatedDate DESC must select the newer (renewal) Contact and its two children. If the timestamps tie, allow either Contact, with zero children for the original and two for the renewal. Apply these checks independently to both outcomes before projecting the three clock-dependent leaves. Compare the explicit tie and all other checks literally. [Existing conformance](../../../internal/apextest/created_date_ties_native_conformance_test.go) |

**164 harness rows.**

## Pending evidence

For all clock rules below, validate each observation against independent clock evidence bound to its runner, fixture, route, API, and execution. For a fixed clock, require the instant configured for the operation at the observation’s precision. For a live clock, require the observed instant to lie within the independently recorded execution interval, truncating its bounds to whole seconds for whole-second timestamps and audit epochs. For a date-only observation, require the date to equal the date of the configured instant or to occur within the recorded interval, using the observation’s time zone. Use UTC for `dateGmt()` and the running user’s fixture-configured time zone for `Date.today()`. Apply the per-fixture invariants after checking the clock and before replacing any values. Validate explicit CreatedDate overrides and literal zero residues separately. The Glade replay uses its default test clock. The archived native captures provide clock-derived values without an independent clock or measured execution interval.

These rows remain open. Keep both raw observations and withhold a comparator pass until the required evidence passes validation.

| Rule | Rows | Evidence required |
| --- | ---: | --- |
| `clock_week_windows` | 76 | For the `CAPTURE\|weeksUS` and `CAPTURE\|weeksGB` payloads, validate ISO `today` against the local clock gate above and check `dow` (Sunday = 0). Compute the local weekday offset `d` from Sunday for US or Monday for GB. Validate each `lo..hi n=count` against the seeded offsets −21 through 21. The current week is `[−d,6−d]`. Last week, `LAST_N_WEEKS:1` and `N_WEEKS_AGO:1` subtract 7 from both endpoints. Next week and `NEXT_N_WEEKS:1` add 7 to both. `LAST_N_WEEKS:2` is `[−d−14,−d−1]`. `THIS_MONTH` spans day 1 through the final day of the month as offsets from today. Intersect each window with the seeded range and validate all observed counters before replacing the clock and window tokens. |
| `clock_q11_fixture_dates` | 57 | In the Q11 JSON, validate ISO `today`, from `System.now().dateGmt()`, against the UTC date clock gate above and verify that `sunday` is the Sunday on or immediately before `today`. Convert `today` and each `rows[].Birthdate` to whole-day offsets from that Sunday and replace `sunday` with the fixture anchor. Require Contact IDs with prefix `003`, normalize 15/18-character representations to the same identity, and map them by first appearance on both sides. Compare row order, names, offsets and other fields. |
| `clock_calendar_row` | 57 | Require a 20-element `CALENDAR_ROW` JSON array. Parse slot 0 as a UTC timestamp in `yyyy-MM-dd HH:mm:ss` and validate it against the instant clock gate above. Check slot 1 against the running user’s named time zone. Confirm that slots 11 and 12 are the civil date of that instant in that zone. Replace slots 0, 11 and 12 with clock tokens. |
| `isp_inventory_payload_missing` | 38 | Retain the ISP_END envelope and raw digest for capture_matrix. Collect the complete permission, assignment and permission-set payloads on both sides for the same route, source API and fixture. Map generated IDs to stable identities within each inventory while preserving references, row membership, multiplicity and permission values. Compare the resulting inventories. A matching payloadRows value of 149 leaves these rows unresolved. |
| `global_describe_inventory_missing` | 57 | For each runner, capture the full global describe key inventory separately from the reported globalCount for the same fixture, principal, execution route and API. Require unique object names, require the nonnegative integer count to equal the inventory cardinality, and verify the named checks against membership in that inventory. Compare the complete sets of object names. For every name present on only one side, require independent evidence for the exact name and which inventory should contain it for the same fixture, principal, execution route and API. An unexplained extra or missing name is a mismatch even when both counts agree with their respective inventories. Replace the counts only after the inventory comparison and both per-side validations pass. Preserve edition, named checks, global8, and Event and Task arrays exactly, including order. The existing CAPTURE JSON provides only a count and sample membership. A validated nonempty instance string may still be normalized independently. |
| `clock_t4_batch` | 19 | For `T4\|TEST1`, validate that all nine epoch-millisecond audit fields in T0, T1 and T2 are whole-second and equal on each side. Replace only those epochs. |
| `clock_t4_update` | 19 | For `T4\|TEST6`, validate that all six before and after audit epochs are whole-second and equal on each side. Replace only those epochs. |
| `clock_t4_created_override_statements` | 19 | For `T4\|TEST5`, parse the `TSA` and `TSB` colon-separated audit triples. Keep explicit CreatedDate. Validate the LastModifiedDate and SystemModstamp epochs as whole-second and nondecreasing in the observed sequence, then replace those fields. Native API 53 crosses a one-second boundary during the observations. |
| `clock_t4_created_override_update` | 19 | For `T4\|TEST2`, parse three colon-separated six-tuples. Keep the explicit CreatedDate and the three zero residues literal. LastModifiedDate and SystemModstamp must have whole-second precision, stay equal to their respective original values through the CreatedDate overrides, and be nondecreasing after the update. Replace only those two fields in each tuple. |

## PRODUCT

| Cause | Rows | Classification details |
| --- | ---: | --- |
| `profile_small_limit_window` | 37 | Name-only ascending LIMIT 1, 2 and 3, LIMIT 1 OFFSET 1, and the nonnull query return different Profile members. Unbounded order, LIMIT 5 and descending agree. These windows compare literally. The recorded result names reproduce the divergence. A general selection rule needs captures that vary the underlying inventory. |
| `profile_license_limit_winner` | 55 | Compare the complete (Profile Name, UserLicense.Name) pair literally at the sole $.profile[0] projection in standardWithout and adminWith (APIs 51.0–68.0) and at $[0] in the saved bridge probe (APIs 50.0–68.0). Native selects System Administrator/Salesforce in every captured cell and Glade selects Analytics Cloud Integration User. Allow multiple winners only when observed for the exact probe, fixture, method or execution route, and API version. The simpler API 62.0 and 67.0 recaptures cover their own query and route cells. [Native recaptures](../../../docs/native-captures/profile_limit_recheck/native-run.md) |
| `queried_custom_datetime_text` | 17 | In `EvtTest.t` from chunk 00, normalize only the whole-second UTC clock in `CD__c` and generated IDs in the projected `ROW0` string. Preserve the shared user token in `Usr__c` and `CB__c`. Treat the row `Id` as a generated `LogRec__c` ID, whose custom object prefix is fixture-dependent. Require native `yyyy-MM-dd HH:mm:ss` in the observed Datetime field. The candidate used the typed Datetime wrapper. Keep the object and field spellings, field order, row count and identity relationships exact. |
| `versioned_permission_describe` | 15 | The plain Developer System Administrator test in chunk 10 enumerates the available permission fields and reads the flags on Profile and its owned PermissionSet. Keep the field counts, enabled field names, null counts and ownership literal. Decode pipe escapes at the R5 separators and allow one pair or two identical consecutive Profile/PermissionSet pairs from the capture collector. The original saved runs expose field counts, null counts and enabled names. The fresh plain Developer Administrator controls provide full ordered field and value inventories for the 14 formerly open APIs. |

## Disposition

| Input bucket | HARNESS | Fixed | Open | Total |
| --- | ---: | ---: | ---: | ---: |
| H3c | 29 | 17 | 266 | 312 |
| H3d | 19 | 0 | 149 | 168 |
| H3e | 19 | 0 | 38 | 57 |
| H3f | 97 | 15 | 0 | 112 |
| **Total** | **164** | **32** | **453** | **649** |

- `471907e17dedf114294905e4f98f10d8e68003e2` fixes the API 67.0 permission inventory row. The regression verifies describe cardinality, dynamic query values, null counts and the full enabled field lists against the native row.
- `5a83600d0b3f2f03144f1d012a6e1e06384c3ace` fixes all 17 queried DateTime text rows for APIs 50.0–66.0. The regression exercises typed inline SOQL and concatenation at every captured version.
- The fresh native capture covers 51 previously open probe/API pairs. No row closed on the strength of a pre-existing Glade match. The 14 plain Developer Administrator permission rows closed after replaying the exact archived saved method and all 42 fresh Administrator route controls.
- The 37 small ordered Profile windows remain open. Every selected method passed on Salesforce and Glade. The fresh class runs did not retain the Profile result markers. Replaying the original source on the approved Glade commit still differs from the archived observations on all 37 rows, at `license`, `limit1`, `limit2`, `limit3`, `nonnull` and `offset1`. The archived queries show one inventory, and the effect of inventory changes still needs native evidence.

| Uncaptured variant | Rows that still need this evidence |
| --- | --- |
| Profile-import | Both Profile window probes, V62 at APIs 50.0–68.0 and V67 at APIs 51.0–68.0 |
| Communities | Both Profile window probes and the permission inventory probe at APIs 51.0–57.0, 59.0–61.0 and 63.0–66.0. The 14 fixes apply to the captured plain Developer baseline. |

The [native run facts](../../../internal/apextest/testdata/conformance/grid_h3_open/RUN-FACTS.txt) describe the capture. The [native observations](../../../internal/apextest/testdata/conformance/grid_h3_open/org.tsv) retain the fresh and archived results.

## NEIGHBOR PROBES

- Capture the full saved-test permission inventories for Standard User and Communities. The Standard User method outcome supplies status without field observations. The plain Developer Administrator controls cover anonymous, production class and trigger routes.
- Repeat Name-only Profile LIMIT 1 through 5 and OFFSET queries across independently created scratch orgs using the same Apex source, then use controlled profile renames, imports and feature variants. Collect the full query order with each run.
- Capture concatenation for a standalone queried record, multiple rows, standard objects, non-query lists, dynamic SOQL, reversed operand order, String.valueOf, and direct debug. For APIs 67.0 and 68.0, use a fixture that reaches the rendering expression. The original event fixture stops earlier on both sides.

## Validation

- On a scratch checkout of `f27c8b912`, the new API 67 inventory test reproduced the wrong field counts and enabled lists, and the new DateTime regression reproduced the wrapper at each of the 17 source versions. Both focused regressions passed with the product changes restored using `go test -p 2`. The Developer and Tier 2 permission inventory conformance tests also passed in the focused run.
- The offline grid runner replayed all 18 repaired rows and two comparator controls at API 67 (identity hash and seed country). The build used the grid debug overlay, and `oracle-glade-fast.py` selected exact probe/version pairs. All 20 matched their native captures after the corresponding envelope and token rules above.
- The source and output TSVs have the same 649 unique probe/version pairs in the same order. The artifact check verified their rule references. All changed Go files passed `gofmt -l` verification.
- Repository-wide `go vet -p 2 ./...` passed. The full `NativeConformance` selection passed in `internal/storage` and `internal/vm`.
- The final focused Apex run passed all six Profile and permission `NativeConformance` tests, including the H3 API 67 regression.
- The package-wide Apex run hit Go's 35-minute timeout and resumed in serial batches. At the repository's two-hour validation limit it had completed 662 of 1,437 top-level tests, with 660 passed and two failed. The same 21 Commerce tax cart-shape cases and three Feed LastEditor cases failed with identical diagnostics on `f27c8b912`. The remaining 775 top-level Apex tests have no result from the broad run.

## H3 native replay validation

- The focused `go test -p 2` selection passed in storage, VM and Apex tests. It includes the 14 exact archived permission probes, 42 fresh control inventories, 65 fresh selected-method outcomes and the existing API 67 permission regression.
- The 649 grid keys retain their original order and classification. The fresh native TSV and Apex sources match the capture commit byte-for-byte.
- Repository-wide `go vet -p 2 ./...` passed, and `gofmt -l` reported no changed Go files.

## Fold-11 clock replay

The original classifications above describe the evidence available at the H3 review. The fold-11 replays use the pinned debug overlay, original native chunks and execution-bound clock checks. A fixed key here means the named comparator validates the native and Glade observations and every unrelated leaf matches.

| Cluster | Compared | Fixed | Open | Evidence |
| --- | ---: | ---: | ---: | --- |
| Calendar row | 57 | 57 | 0 | [Summary](../../../grid-retriage-int6/fold11-clock/h3-clock-calendar-row.md) · [Raw replays and validator](https://github.com/mattsimonis/glade-campaign/tree/edf72ababd2baeff564901464ad2cfe6dfe836eb/grid-retriage-int6/fold11/h3-clock-calendar-row) |
| Q11 fixture dates | 57 | 0 | 57 | [Summary](../../../grid-retriage-int6/fold11-clock/h3-clock-q11-fixture-dates.md) · [Raw replays and validator](https://github.com/mattsimonis/glade-campaign/tree/edf72ababd2baeff564901464ad2cfe6dfe836eb/grid-retriage-int6/fold11/h3-clock-q11-fixture-dates) |
| Week windows | 76 | 38 | 38 | [Summary](../../../grid-retriage-int6/fold11-clock/h3-clock-week-windows.md) · [Raw replays and validator](https://github.com/mattsimonis/glade-campaign/tree/edf72ababd2baeff564901464ad2cfe6dfe836eb/grid-retriage-int6/fold11/h3-clock-week-windows) |
