# Glade v0.4.3 known issues

## DataWeave

v0.4.3 runs DataWeave scripts locally. Execution requires the
[native Go helper](INSTALL.md), installed with
`glade toolchain install dataweave`; no JDK is required. The local engine
supports a subset of DataWeave modules and formats. Confirm scripts that rely
on Salesforce resources or additional engine features on Salesforce.

## ConnectApi and Slack

Local ConnectApi feeds and configured service fixtures use project and fixture
data. Hosted ConnectApi services require Salesforce. The local Slack preview
uses project metadata and browser sessions. Slack OAuth, app installation,
packaging, and hosted delivery require Salesforce and Slack.

## Apex test heap limit

Since v0.4.1, `glade test` enforces governor limits by default, including
the heap limit. Strict heap accounting can make tests that build large
collections run noticeably slower than a permissive run. Use
`glade test --project . --limit-mode permissive` for faster iteration, then
rerun in the default strict mode. Validate heap-sensitive tests on Salesforce.

## Flow triggers and saved User queries

- A logged Send Email action can report an EmailMessage trigger's
  `addError()` rejection on the triggering row. If the trigger throws,
  Glade propagates the exception. Salesforce status codes and partial-save
  behavior for that case are unverified.
- For after-save Flows that update their own record, the native captures
  cover trigger batching and reentry. They do not establish the exact error
  message for a rejected self-update or the interaction of multiple writes
  with trigger field changes.
- In saved Apex tests, a User field returned by describe may still be
  unavailable in SOQL. The additional projection for
  `UserPermissionsJigsawProspectingUser` covers direct User queries and
  dynamic `Opportunity.CreatedBy` queries at APIs 50, 62, 67 and 68.

## API response gaps

At API 67, a REST custom lookup insert with reserved characters in a missing
parent ID reports `MALFORMED_ID`. Salesforce reports
`INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY` for the captured request.

At APIs 62–68, a Tooling GET whose Account child query projects
`toLabel(...) AccountId` on Opportunities or Cases in user mode, or on
Contacts in default mode at APIs 62 and 67, returns HTTP 200 in Glade.
Salesforce returns HTTP 500 for those captured requests.

At APIs 62–68, 298 captured REST and Tooling query cases remain deferred.
REST `query` and `queryAll` differences include rollup ordering, custom
grouping, aggregate aliases, parent and polymorphic projections, User
fields, and SOQL error codes and messages. Tooling differences include
ApexClass, User, custom object and metadata queries. The
[case list](../scripts/ci-server-native-gaps.json) identifies each skipped request.

## Windows

v0.4.3 ships native archives for macOS and Linux on amd64 and arm64. There is
no native Windows archive or Windows installer. A source checkout can also
fail on a Windows filesystem because an Apex test fixture has a directory
named `aux`, a reserved Windows device name. For a source trial under WSL,
keep the checkout on the Linux filesystem. The v0.4.3 walkthrough has not
been verified on Windows or WSL.
