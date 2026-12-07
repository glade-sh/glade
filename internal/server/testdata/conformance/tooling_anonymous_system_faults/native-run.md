# Tooling executeAnonymous system fault locations

In one fresh Developer scratch org at API 68.0, the top-level response location stayed fixed for each of the three operations. The anonymous frames in `exceptionStackTrace` followed the submitted source. Every exact-original pair reproduced its historical location in both repetitions.

| Original | Body lines | Operation line, original → padded | Historical line/column | Original, both calls | Ten leading LFs, both calls |
| --- | ---: | --- | --- | --- | --- |
| A13-R224 · Pattern.quote(null) | 8 | 6 → 16 | 25/1 | 25/1 | 25/1 |
| A13-R232 · Matcher.find(null Integer) | 8 | 6 → 16 | 30/1 | 30/1 | 30/1 |
| A18-R303 · closed JSONGenerator.writeNull() | 11 | 9 → 19 | 127/1 | 127/1 | 127/1 |

The three unpadded sources match the supplied UTF-8 SHA-256 bindings, including their final LF. The `original_receipt_sha256` column binds those keys to the supplied historical response-file digest, also cited in the Pattern/Matcher and JSON native exports on the pinned base. The historical locations above come from the original row bindings. The two fresh responses for every source have their own receipt digests.

## Reductions and helper calls

Each one-line reduction put the operation on line 1 or 11. In the multiline reductions, the operation lines were 4 or 14 for quote, 5 or 15 for find and 5 or 15 for the closed writer. All returned the location in the corresponding table row. Each compiled and escaped the catch with the same system-error prefix. The trace began with `(System Code)` and repeated the anonymous operation frame twice.

The `.static` callers invoked an API 68.0 static method on a temporary top-level class. Their response locations also matched the originals. The trace added the helper operation frame at 4/1, 9/1 or 14/1 respectively. Padding the caller moved both anonymous call-site frames from 3/1 to 13/1 and preserved the helper frame.

The `.helper` bodies record a separate compilation boundary. Declaring a static method on a class local to the anonymous block returned `static can only be used on methods of a top level type`. The compiler location moved from 3/24 to 13/24. The operation never executed in these calls.

The observed distinction is between the fixed response location for each measured fault and the source-relative Apex frames. The samples establish neither a general formula for other faults nor the origin of the three numbers. Other orgs, API versions, overloads, named execution entry points and changes to the deployed class layout were unprobed.

## Route and operation controls

Every observation used a separate authenticated HTTP GET to `/services/data/v68.0/tooling/executeAnonymous/` with one percent-encoded UTF-8 `anonymousBody` query argument. Each request specified `Cache-Control: no-cache`. All returned HTTP 200. The first three calls, repeated before the second pass through the main matrix, established the route channels.

| Control | Returned evidence |
| --- | --- |
| Successful assertion | Compiled, success, location -1/-1, null exception fields |
| Caught empty-list access | The catch threw `ReceiptSignalException: caught System.ListException List index out of bounds: 0` at 2/1 |
| Uncaught empty-list access | `System.ListException: List index out of bounds: 0` at 1/1 |
| Non-null quote and find from zero | Both result assertions succeeded in both layouts |
| Open writer | Writing null, setting the marker and then reading the text passed the assertion in both layouts |

The matched JSON checkpoint bodies set a marker immediately after `writeNull`. With the open writer the checkpoint threw `after writeNull` before the getter. Its companion continued past that marker and threw `after writeNull | getAsString = null` after the getter. With the closed writer both bodies returned the system fault at 127/1 and the stack identified the write on line 5 or 15. The closed reduction also failed with the getter omitted entirely. The escaping fault occurred during the write, before either marker could be returned.

## Reconciliation and redaction

The 47 input keys have 94 receipts from independent calls in the same org. Each key occurs once per repetition. The retained status, channel, response fields and stack matched across repetitions for every key. The totals are 56 escaping system faults, 12 compilation rejections, 14 successes, two caught markers, two genuine uncaught controls, four write checkpoint markers and four readback markers. UTC receipt times span 2026-11-30 06:12:08 through 06:13:49.

Both TSV files use one physical line per record, with tab separators. Decode `\\` as a backslash and `\n`, `\r` and `\t` as LF, CR and tab, respectively, in a single left-to-right pass. A complete field of `\N` represents JSON null or an inapplicable binding. Every native response included all seven recorded Tooling body fields. The body in each `.lf10` row decodes to exactly ten LF bytes followed by its partner's complete body. Hash the decoded body as UTF-8. A pair of case key and repetition identifies a receipt.

For the system faults, `exceptionMessage` preserves the observed prefix `System.UnexpectedException: Salesforce System Error`. The numeric suffix differed even between repetitions of each exact original. The separator and the whole numeric suffix were removed. The returned stack, including frame order and repeated frames, is preserved. Each `receipt_sha256` is the SHA-256 of the private, unedited stdout bytes of the corresponding Salesforce CLI `api request rest --include --json` call. That envelope carries the HTTP status, response headers and parsed Tooling body. Headers, CLI diagnostics and org identity are excluded from the public tables.

| Original capture file | SHA-256 before the review additions |
| --- | --- |
| cases.tsv | `167d65f3f180301f78ca511d815830c47d7391e1462960183be36d789b3fde02` |
| org.tsv | `1ef29f2fd5c008c44447a91e056123fbcbf2d39f0cbf0fde12a7ce09b0c71947` |

## Temporary helper source

The six `.static` caller keys reference this deployed class through `class_sha256`. Its UTF-8 source includes one final LF and hashes to `05d7fe51128f8097652839e1abb9e27960f92b275021e79c7ecda6906d13601a`. Metadata specified API 68.0 and Active status.

```apex
public class ReceiptLocationHelper {
    public static void quoteProbe() {
        String value = null;
        String quoted = Pattern.quote(value);
    }
    public static void findProbe() {
        Matcher m = Pattern.compile('x').matcher('x');
        Integer start = null;
        Boolean found = m.find(start);
    }
    public static void jsonProbe() {
        JSONGenerator writer = JSON.createGenerator(false);
        writer.close();
        writer.writeNull();
    }
}
```

## Org lifecycle

The first provisioning request hit the configured hub's daily limit. Its unique org-name query returned zero records. One fresh scratch org was then created on a configured hub with capacity. The capture checked the scratch identity against its unique Dev Hub record before use. A guarded cleanup targeted that org and deletion succeeded. At 2026-11-30 06:14:01 UTC the independent Dev Hub query returned terminal status `Deleted`, the Dev Hub active list returned zero matches and the CLI active scratch list returned zero matches.

## Local verification

The Go build, vet and focused Tooling route and Apex conformance tests passed. The capture changed no Go files. The complete repository guard failed in `TestPublicReleaseData`. An independent run of that test in a clean worktree at the pinned parent reported the same four personal-provider mailbox findings at `THIRD_PARTY_NOTICES.md` lines 582 and 778, `third_party/licenses/playground.txt` line 269 and `third_party/licenses/react-remove-scroll-bar-2.3.8.txt` line 3.

## Review additions

A fresh Developer scratch org received the seven added API 68.0 Tooling GET
requests. Where a call crossed lines, both anonymous frames pointed to the
method token. Getter failures first reported the named property frame as
`Class.F16Neighbor68.__sfdc_<property>`. All seven kept the original fixed
response location for their operation. The getter requests used the exact
`F16Neighbor68.cls` included here, deployed with API 68.0 and Active status.
The new receipt digests bind the private JSON envelopes, and the UTC column
records their HTTP response dates. The Developer org and a separate Enterprise
control org were deleted and verified absent from the active scratch list.
