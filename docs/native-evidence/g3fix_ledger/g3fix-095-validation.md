# Batch 095 validation

The release-gate checks ran with Go 1.27.4 and CGO enabled on `0210d708b15605114e44723ead0352259401de29`. The build (`go build ./...`), formatting (`gofmt -l .`), and vet on `internal/ir`, `internal/sema`, `internal/vm`, and `internal/apextest` passed. Both the IR and semantic analyzer packages passed their full tests. The repository guard passed with `go test -p 2 ./internal/repoguard -count=1`.

## VM comparison

The complete VM suite finished in 3,570 seconds and reported the following five failing tests. A focused replay on the fold27 base, `52f94eacf4a1f11157ae78ca13367deae4ae75e3`, reproduced all five.

| Test | Result on both revisions |
| --- | --- |
| `TestBoxedChildProjectionRetainsListType` | Both boxed projections raised the same unknown child relationship error for `Children__r`. |
| `TestGlobalDescribeNeighborMatchesBase` | The same global-describe digest differed from the expected base digest. |
| `TestG2POrderNeighbors` | The same order category diagnostic differed from the native row at each API from 50.0 through 68.0. |
| `TestJSONParserDiskCachePayloadIdentity` | The on-disk payload produced the same unexpected SHA-256 digest. |
| `TestValuePersistedCacheMatchesParent` | The value digest matched and the persisted cache produced the same unexpected digest. |

Two tests on the fold27 base declare `TestCaseDefaultAssignmentWithoutActiveRule`. To compile the base VM test package, the comparison used a Go overlay that renamed the copy in `case_default_assignment_project_test.go` to `TestCaseDefaultAssignmentWithoutActiveRuleProject`. The overlay used the candidate file after a byte comparison verified that the function name was its only difference. All baseline product code and assertions came from the base revision.

## Apex test runner

At `bf2da1519df67a3ba727c590d56f275f5c41790a`, the following focused package run passed in 52.174 seconds with Go 1.27.4 and CGO enabled.

```sh
go test -p 1 -timeout=60m ./internal/apextest -run 'Test(FinalListLongPrefix|FinalCollectionIncrement)' -count=1
```

The selection includes the four final Long prefix increment cases at each API from 50.0 through 68.0 and all twelve existing final collection increment conformance tests.

The unfiltered Apex package run on the code at `0210d708b15605114e44723ead0352259401de29` reported 525 passing top-level tests, three DataWeave toolchain skips, and two failing tests. The run was interrupted after 107 minutes when the branch received new product code. The rest of the package was unverified in that run.

| Failing test | Fold27 base comparison |
| --- | --- |
| `TestAccessDenialSourceVersions` | All 21 failing subtests reproduced with identical assertion output. |
| `TestChildSubqueryNonAdminNativeConformance` | All 36 failing subtests reproduced with identical assertion output. |

The base replay ran both complete tests against `52f94eacf4a1f11157ae78ca13367deae4ae75e3` with Go 1.27.4 and CGO enabled.

## Receiver token locations and cache compatibility

At `15c2d33ebdc5019ec7feab32d4db42e8537c95b6`, adding the receiver token offset to the compiled expression changed the JSONParser debug runtime digest to `5fef9d670e7e7a3902fb1d4c1b4dd49d4edf6e58d349875309a8e3c37ba13025`. The fold27 base passed that assertion. At `99ad05086021885e0a918082d8674673791ddba2`, resolving the token from the method position and source restored the expected debug JSON. The two disk-cache tests then produced the exact fold27 payload digests, `5d07dab95dcc7d995245a869596353059d575cce1613a65bf953e94985bb60c5` for JSONParser and `48c168e34148cca8eca54533a8af79dad840f11c314b8ef3468bb6b30daf1712` for the persisted value fixture. Their existing disk assertions still fail on both revisions.

The repeated-token, complete child-query deployment, missing metadata, custom metadata stamp, and Schema object token tests passed. On the same revision the build, tree-wide Go formatting check, vet of all four changed packages, full IR and sema tests, and `go test -p 2 ./internal/repoguard -count=1` passed. The focused Apex increment suite also passed. Replaying the two failing Apex tests on this revision reproduced exactly the 21 and 36 failing subtests and their assertion output on the fold27 base.

The complete VM suite on `99ad05086021885e0a918082d8674673791ddba2` finished in 3,528 seconds. Its five failing tests, 21 failing subtests and reported assertion values matched the fold27 base comparison above.

## Archived outcome verification

All 64 rows in `g3fix-095-replay.tsv` and all 136 rows in `g3fix-095-method-controls.tsv` matched the probe, API version, and SHA-256 of the complete native outcome at the cited revision, file, and line. Of the 30 expiry deployment rows, five belong to the supplied U0245 probe and 25 are labeled `fixture-control`. The ten missing fold27 probe IDs cover 74 pairs in U0041, 14 in U0129, and 10 in U0245.

## U0397 deployment order and saved method

At API 50.0 the Salesforce deployment reports two failures for CedarPb62, its dependent CedarPb62Test, then the corresponding three failures for CedarPb67 and its test. The complete receipt for the assigned probe is at `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01:grid-retriage-int6/chunks/chunk-01.jsonl:591`. At `113cb57aa14b9f2b0f34fd6be6a0af4f2d2d145e`, Glade emitted both member reads before the queries. The saved test reported the member read at line 28 as its dependency failure. Salesforce reported the query at line 25.

After the ordering fix the six deployment diagnostics match in sequence, including component, filename, full message, line and column. Running the selected saved method `CedarPb62Test.waits` returns the dependency failure for the query. The 18 saved method outcomes from APIs 51.0–68.0 match the Salesforce method, status, exception type and full message. Their immutable receipt locations and hashes are in `internal/apextest/testdata/conformance/g3fix_ledger/g3fix-095-method-controls.tsv`, lines 45–62.
