# Glade v0.5.4 known issues

## DataWeave

Glade runs DataWeave scripts locally. Execution requires the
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
can undercount `Pattern` and `Matcher` objects, storage used by a `finally`
block and child query results on a row. Verify
heap-sensitive callbacks on Salesforce with the same job order and call depth.

## Jobs at the end of a test

Glade runs the jobs that a test leaves pending, as Salesforce does. A job that
needs a service Glade does not have, such as Reports, can then fail a test that
passes in Salesforce. Do not submit that job in the test, or check the test on
Salesforce.

## Delayed jobs in a local database

A scheduled job, or a Queueable that is enqueued with a delay, never runs once the
command or server request that submitted it has ended. Its row stays `Queued` in
the database. Run the work without a delay to see its result locally.

## Local server and other processes

If another process writes to the database of a running `glade server`,
`glade db ui` or `glade dev lwc`, the server refuses its next writes with
"database changed since it was loaded". Restart it to go on. Records that a
Visualforce page writes in its page action, or that Lightning Data Service
creates, updates or deletes, can be gone after a restart of the server.

The playground does not read such a write. Its next saved run, seed or reset is
refused, and it asks you to restart it. `glade playground --reset-on-start`
removes the database also when another process uses it. Use a database of its own
for each process.

## Types declared in a trigger

Salesforce accepts a class, enum, interface or property declared in a trigger.
Glade lists the trigger under compile errors. `glade test` runs the tests
without it and ends with exit code 1 even when every test passes.
Declare the type in a class.

## Roll-up summary fields

- When a parent with two kinds of children is deleted or undeleted, Salesforce
  runs the triggers of the affected parents once for each child object. Glade runs
  them once.
- When a trigger of the child refuses a row in a partial insert or update,
  Salesforce runs the parent's triggers once more before it tries the other rows
  again. Glade does not.
- `MIN` and `MAX` can differ in DML inside a trigger. There, Salesforce itself does
  not always count the rows of the outer statement.

## Upserts

- A list with records of several object types, and a partial upsert that also
  maintains contact relations, still run the before triggers of the new and the
  stored rows, save, and then run the after triggers of both. Use separate
  `insert` and `update` statements where the order matters.
- If a row conflicts with stored rows on two unique fields, Glade names one of the
  fields in the error message. Salesforce did not name the field in tests. Do not
  compare the whole message.

## Order of rows in triggers

Salesforce passes the rows of a plain `update` or `delete` to triggers in the
order of their Ids, for each 200 rows. Glade keeps the order of the list. Do not
rely on the order of `Trigger.new` or `Trigger.old` in a test.

## Compound assignments

- **`record.Parent.Name += value` can change the previous parent.** If the
  value itself gives the record another parent, as in
  `rows[0].Parent.Name += move()` where `move()` sets `rows[0].Parent`,
  Salesforce changes the new parent and Glade the previous one.
  Workaround: put the value into a variable first, then add it:
  `String text = move(); rows[0].Parent.Name += text;`.

## Variables with the name of a type

- If a superclass has a static field with the name of a type, Salesforce usually
  means the type when a subclass uses that name. `glade check` accepts such code,
  but a test can fail with `Attempt to de-reference a null object`. Rename the
  field.
- Salesforce refuses a static method or field that is read through a variable, such
  as `other.getInstance()`. Glade refuses it only when the variable has the name of
  a type. Use the name of the class.

## Records that sharing opens or hides

Glade does not know every way that Salesforce shares a record. Where a sharing
set follows a path of fields, a rule names a portal role, or a rule is on a
standard object, an external user can still see records in `System.runAs` that
Salesforce hides. Check on Salesforce which records such a user sees.

In `System.runAs`, a user can insert a detail record under a parent that he
cannot see or edit, a lookup to a record that he cannot see, and a share of such
a record. Salesforce refuses these with
`INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY`. A subquery in a `WHERE` clause
(`Id IN (SELECT ...)`) also reads records that the user cannot see.

A role loaded from project metadata can lack its `Group` row, so a test that
queries the group to share a record can fail. Inserting a `UserRole` in Apex
creates the `Role` and `RoleAndSubordinatesInternal` groups.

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

## Flows and saved User queries

- A user-mode subflow can read and change records the user cannot see.
  Updates and deletes by criteria also skip Apex triggers. Start that Flow
  directly from Apex with `Flow.Interview` when testing it.
- If a Flow changes a field on an item in an Apex-defined collection, Apex
  gets the original field value back. For a single text value, copy the
  edited field to a separate Text output and read that output in Apex.
- When you insert several object types together without Apex triggers or
  roll-ups, an after-save Flow on the first type can already see records of
  later types. Use separate `insert` statements in the order you need.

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
- A query without `ALL ROWS` can still return a revoked or expired
  `PermissionSetAssignment`. An inline query by Id in anonymous Apex already
  hides revoked assignments in default mode from API 57. Both revoked and
  expired assignments block a second assignment of the same user and set.
- REST describe and query responses can include fields the current user
  cannot read. Anonymous Apex on the local server can also compile a reference
  to a field even when its describe flags report that access is denied.
- Requests to the local server and the jobs they queue refuse what the user has
  no grant for. No capture covers a project with a namespace, remoting,
  Lightning controllers, flows, event subscribers or the jobs of anonymous
  Apex, so Glade leaves such objects and fields open there. A page in the local
  server does not run the queueable and scheduled jobs it submits. Under a custom
  profile, some standard objects without a grant, such as `Asset`, also stay
  open, and `EventBus.publish` does not check the grant at API 67 and 68.

## API response gaps

The local server answers REST describe and query requests at `v50.0` with
`unsupported API version`. Use one of the versions that `/services/data` lists.
Apex classes at API 50.0 are not affected.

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

Glade ships native archives for macOS and Linux on amd64 and arm64. There is
no native Windows archive or Windows installer. A source checkout can also
fail on a Windows filesystem because an Apex test fixture has a directory
named `aux`, a reserved Windows device name. For a source trial under WSL,
keep the checkout on the Linux filesystem. The walkthrough has not
been verified on Windows or WSL.
