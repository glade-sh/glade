Fixture paths below are relative to
`internal/apextest/testdata/conformance/standard_custom_field_policy/`.

The saved Salesforce tests in `user_mode_grid.tsv` ran at source APIs 50.0
through 68.0. Each row cites its original Git commit, grid file, and line.
Both fixture classes have the same method bodies. The archive contains 296
explicit user-mode denial results. For the partial inserts at 62.0 and 67.0,
the original capture in `org.tsv` supplies the outcome for each field.
That capture also includes successful writes with an assigned field grant.
`RUN-FACTS.txt` describes the original project and permissions.

On 2026-12-02 a fresh Developer scratch org ran the API 66.0 constructor
control from `TestStandardCustomFieldAdminUncapturedNeighbors/standard_user_api66`
as a named Apex test. The project deployed the two Account fields and their
permission set. A Standard User with no assignment supplied the ungranted
field in the Account constructor and called `Database.insert` with
`allOrNone=true` and `AccessLevel.USER_MODE`. The test reported the caught
exception type and message after the marker `neighbor => `.

```text
System.DmlException:Operation failed due to fields being inaccessible on Sobject Account, check errors on Exception or Result!
```

The scratch org was deleted and its absence from ActiveScratchOrg was verified
through the creating Dev Hub. ScratchOrgInfo also reported Deleted.
