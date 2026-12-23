# Glade v0.5.0 known issues

## DataWeave

v0.5.0 runs DataWeave scripts locally. Execution requires the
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
the heap limit. The heap and CPU figures are estimates. Validate tests that
depend on a limit on Salesforce.

The starting heap varies by org. Identical Apex can report different
absolute totals from `Limits.getHeapSize()` and can reach the limit at
different operations. Compare growth between readings in the same run.
For saved tests that depend on exact totals,
[calibrate the startup baseline](CONFIG.md#calibrating-the-saved-test-heap)
against the target org.

Readings in batch, scheduled, queueable and future jobs follow the captured
Salesforce readings in most cases at Apex APIs 50–68, but not in all. Glade
does not count, for example, the `Pattern` and `Matcher` objects, the block of a
`finally` clause or the size of a child query on a query row. Verify
heap-sensitive callbacks on Salesforce with the same job order and call depth.

## Upsert with new and stored rows

When one `upsert` list holds new and stored rows, Glade runs the triggers in
the order of Salesforce for all-or-none upserts outside triggers that match by
`Id` or a unique field. In these cases it still runs the before triggers of
both groups, saves, and then runs the after triggers of both, as v0.4.3 did:

- partial upserts, with `allOrNone` set to `false`
- upserts inside a trigger
- upserts that match by a field that is not unique

A test that depends on this order can give a different result. Use separate
`insert` and `update` statements, or check it on Salesforce. A list with only
new or only stored rows is not affected.

## Upsert errors

- If an upserted row conflicts with stored rows on two unique fields, the field
  that the error message names can change from run to run. Do not compare the
  whole message in a test.
- Glade can stop with an internal error, `slice bounds out of range`, when a
  before-update trigger rolls back to a savepoint that was set before the
  records were upserted. v0.4.3 had the same fault.

## Order of static fields

A static initializer that calls a method can read a static field that is
declared after it. Salesforce returns `null` for the later field. Glade can
return the value of its initializer:

```text
static String first = make();
static String second = 's';
static String make() { return second; }
```

Declare a field before the code that reads it.

## Fields with the name of their type

Glade does not find every field that Salesforce refuses with `Illegal forward
reference`. It still accepts, for example,
`Config config = Config.getInstance();`. Such a class passes `glade check` and
fails to deploy. Rename the field.

## Access of restricted users outside Apex tests

The access rules of this release come from captures of Apex tests. Some of them
also apply in requests to the local server, in anonymous Apex and on Visualforce
pages, where they are not confirmed. There, access can differ from v0.4.3 for
users with the `Minimum Access - Salesforce` profile, for `Account` and
`Contact` fields of the `Marketing User`, `Contract Manager`, `Solution Manager`
and `Standard Platform User` profiles, and for permission sets that require
activation. Administrators are not affected.

## Labels of package artifacts

`glade test` cannot read the text of a label from a package that is loaded as an
artifact. The artifact holds the names of the labels, not their values. Load the
package as source if a test needs the text.

## Answers that vary in Salesforce

For a few calls, Salesforce itself gives a different answer from run to run,
such as the order of names in a list. Glade always gives the same one of these
answers. Do not rely on such an order in a test.

## PDF output

`Blob.toPdf` output with a Unicode font or an image is not the same file as
Salesforce's. Salesforce embeds a licensed font that Glade cannot ship, and lays
out images with its own PDF library. The file size, the font name and the
producer differ. The page count and page size are the same in the captured
documents.

## Flow triggers and saved User queries

- A logged Send Email action can report an EmailMessage trigger's
  `addError()` rejection on the triggering row. If the trigger throws,
  Glade propagates the exception. Salesforce status codes and partial-save
  behavior for that case are unverified.
- For after-save Flows that update their own record, the native captures
  cover trigger batching and reentry. They do not establish the exact error
  message for a rejected self-update or the interaction of multiple writes
  with trigger field changes.
- Outside Apex tests, `User` describe lists the same field names at every API
  version, while Salesforce's list differs by version. SOQL reads the
  per-version list.
- A query without `ALL ROWS` still returns a revoked or expired
  `PermissionSetAssignment`; Salesforce hides it. Both still block a second
  assignment of the same user and set, as on Salesforce.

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

## Outbound email templates in inline SOQL

From API 63, Salesforce compiles code that names the type
`OutboundEngagementTmplView` and runs inline queries on it, such as
`[SELECT Id FROM OutboundEngagementTmplView]`. Glade rejects such code with
`Invalid type: Schema.OutboundEngagementTmplView`. A dynamic query of the
view's `Id` through `Database.query` works. A fix is planned for the release
after 0.5.

## Row order of `UserRecordAccess`

For a record of a custom object whose sharing is controlled by its parent,
`UserRecordAccess.MaxAccessLevel` can be `Read` in Glade where Salesforce
reports `Delete`. A query that sorts by `MaxAccessLevel` can therefore return
that record at a different position. This is confirmed at APIs 50, 62, 67
and 68. A fix is planned for the release after 0.5.

## Windows

v0.5.0 ships native archives for macOS and Linux on amd64 and arm64. There is
no native Windows archive or Windows installer. A source checkout can also
fail on a Windows filesystem because an Apex test fixture has a directory
named `aux`, a reserved Windows device name. For a source trial under WSL,
keep the checkout on the Linux filesystem. The v0.5.0 walkthrough has not
been verified on Windows or WSL.
