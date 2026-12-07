# Site guest permission capture

Salesforce returned 18 marked observations across APIs 62.0 and 67.0. At each API the linked guest read User, could create and update User, could not delete User, and could not read Contact or Account according to the object describe flags. Its query selecting only its own User Id returned one row. Both administrator controls returned true for User and Contact read access. The write probes called describe methods only.

## Native routes

| API | Route | Guest observations | Administrator observations | Route blocked | Completed (UTC, 2026-11-30) |
| --- | --- | ---: | ---: | ---: | --- |
| 62.0 | anonymous | 0 | 1 | 7 | 06:05:39 |
| 62.0 | @IsTest | 7 | 1 | 0 | 06:05:39 |
| 67.0 | anonymous | 0 | 1 | 7 | 06:05:45 |
| 67.0 | @IsTest | 7 | 1 | 0 | 06:05:45 |

The anonymous administrator ran `anonymous/adminRead.apex` with a GET to `/services/data/v<api>/tooling/executeAnonymous/` using the scratch administrator's authenticated session. The test invocation used `sf apex run test --synchronous` with the same administrator, the matching endpoint version, and the matching class from `classes/`. Each class has eight isolated methods. Each guest method looks up the Site by its unique name, loads the referenced User, asserts both UserType values, and checks the current user Id inside runAs before evaluating its expression. Both administrator methods check the current user's System Administrator profile and Modify All Data permission.

Only the terminal `System.AssertException` with the method's row ID, observed UserInfo.getUserType(), and operation payload qualified as a result. Test receipts matched the class, method, scratch org and invoking administrator. The anonymous receipts reported compiled=true and carried the control marker in exceptionMessage. The two values in an administrator result are User then Contact. The `cases.tsv` key is (id, api, route).

**NEEDS-CAPTURE.** The 14 outstanding cells are C125R3_001A, C125R3_002A, C125R3_003A, C125R3_004A, C125R3_005A, C125R3_006A and C125R3_007A, each at both 62.0 and 67.0. Each requires a supported guest-authenticated Tooling executeAnonymous session with an identity check against the synthetic Site's GuestUserId. The configured session authenticates the administrator. The existing anonymousRunAs receipts at both versions record the runtime boundary. The JSON string preserves the exception's final space.

```json
"System.TypeException: System.runAs can only be used within a test method: "
```

The route receipts are in `internal/apextest/testdata/conformance/default_permissions_capture/org.tsv`. Each outstanding key, blocker and prerequisite is in `unresolved.tsv`. The 18 keys in `org.tsv` and 14 keys in `unresolved.tsv` partition the 32 keys in `cases.tsv`.

## Scratch setup and grants

The cleanup handler was installed before signup. The initially configured hub reported its daily signup limit and a targeted ScratchOrgInfo query found no matching signup. A configured hub with capacity created one fresh Developer scratch org with Communities enabled and a one-day duration. At 06:04:20 UTC on 2026-11-30, the signup matched one Active ScratchOrgInfo record and its scratch org key matched the creation receipt. Salesforce CLI was 2.159.7.

At 06:04:36 UTC, Metadata API 67.0 deployed the Visualforce page, the Site and both versioned classes. The initial inactive Site had an inactive linked guest. The preliminary guest methods stopped at runAs with `System.TypeException: System.runAs can only be used with an active user`. At 06:05:14 UTC a Site-only deployment set active to true, as retained in `sites/`. The subsequent capture used both administrator controls and all 14 guest test methods on the active Site. No HTTP Site request was used.

The administrator queried setup at API 67.0. The exact-name query returned one active Visualforce Site named ProbeGuestSite. Its GuestUserId matched the active User loaded for the probe. That User and its profile both had UserType Guest. The profile had View All Data and Modify All Data disabled. The Site AdminId matched the authenticated scratch administrator's User Id. That administrator had UserType Standard and the System Administrator profile with Modify All Data enabled.

For each principal, the profile-owned PermissionSet and the user's sole PermissionSetAssignment resolved to the same permission set. The guest had no group assignment. ObjectPermissions and FieldPermissions were queried over the union of those assigned and profile-owned sets for User, Contact and Account.

| Principal | Object | Explicit ObjectPermissions rows | Read / create / edit / delete / view all / modify all |
| --- | --- | ---: | --- |
| SiteGuest | User | 0 | absent |
| SiteGuest | Contact | 0 | absent |
| SiteGuest | Account | 0 | absent |
| Administrator | User | 0 | absent |
| Administrator | Contact | 1 | true / true / true / true / true / true |
| Administrator | Account | 1 | true / true / true / true / true / true |

Both principals had the same explicit field-grant rows, listed once in `field-grants.tsv`. Account had 21 read/edit and seven read-only rows. Contact had 18 read/edit and one read-only row. User had zero rows, including for User.Id. Account.Id and Contact.Id also had no explicit field grants. These counts describe permission records. The effective describe results are in `org.tsv`.

| EntityDefinition | InternalSharingModel | ExternalSharingModel |
| --- | --- | --- |
| User | Read | Private |
| Contact | ReadWrite | Private |
| Account | ReadWrite | Private |

SharingSettings retrieval returned enableExternalSharingModel=true, enableSecureGuestAccess=false, enableCommunityUserVisibility=false, enablePortalUserVisibility=false and enableManualUserRecordSharing=false.

## Local replay

Before this fix, all 16 class methods stopped at the exact-name Site query with `System.QueryException: List has no rows for assignment to SObject`. The Tooling administrator controls reached their markers. The project now loads the deployed Visualforce Site and links its guest User and profile. `TestSiteGuestUserContractNativeConformance` loads the retained scratch definition and metadata, runs the original Apex sources, and compares all 18 markers to `org.tsv`. `glade.tsv` records the matching local results. The older guest-profile fixture still checks its own observations.

A fresh scratch replay confirmed all eight test markers and the anonymous administrator marker at each API. A separate scratch setup query at each API confirmed that the linked profile has the Site's master label followed by ` Profile` and uses the Guest User License. Both scratch orgs were deleted.

## Cleanup

After the capture, the job deleted its scratch org. At 06:07:17 UTC on 2026-11-30, a separate Dev Hub query for the same private signup returned the matching ScratchOrgInfo with Status=Deleted. All retained timestamps are UTC. Record keys, login names, raw responses and authentication material are excluded from the fixture.

## Validation

With CGO_ENABLED=1, `go build -p 2 ./...`, `go vet -p 2 ./...`, and `go test -p 2 -count=1 -timeout=0 -run '^TestGuestUserContractNativeConformance$' ./internal/vm` passed. The existing VM test covers its original guest-profile fixture at both APIs.

`go test -p 2 -count=1 ./internal/repoguard` failed in TestPublicReleaseData on four mailbox findings in existing license notices. An anchored rerun on the candidate and another on the unmodified pinned base reported the same four locations in THIRD_PARTY_NOTICES.md and third_party/licenses. No finding named a capture file.

The staged-diff repository leak scan passed with a nonempty denylist that included private run identifiers. Independent validation checked the exact 32 expected keys, their unique and disjoint allocation, the deployed class sources and metadata versions, marked responses, and the matching deleted signup. The changed-Go-file selection for gofmt was empty.
