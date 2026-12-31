# Glade v0.5.6 known issues

## Workflow rules beside record-triggered flows

In one update of several rows, an object with workflow field updates and
record-triggered flows takes each row's workflow and flows in turn, as in
0.5.4. Salesforce documents workflow rules before flows for the whole batch;
no capture covers it yet. A flow of such an object can use one DML statement
for each row.

## Criteria of rules

- Auto-response rules on Case compare text with letter case, and a list such as
  `Open,Closed` as one text. A saved test on Salesforce does not show which entry
  answered, so this is not checked. Rules on Lead ignore letter case.
- Glade does not evaluate escalation rules.
- Criteria sharing rules work on the Subject of a private Case, with one
  criterion and read access for one public group. Glade leaves out the others,
  also a list with an empty element, such as `Open,`, and a list after
  `startsWith` or `notContain`.
- The filter of a duplicate rule compares text as Salesforce does. Other types of
  fields are not checked: letter case counts in a picklist, and a rule whose
  filter uses `greaterOrEqual` or `lessOrEqual` finds no duplicates.

## Query locators

Standard REST and Tooling query pages stay in memory for up to two days
on a running server. Restarting the server, replacing the org, a data reset or
a fixture load in replace mode clears them.
The two-day deadline follows the Salesforce specification and has been
tested with a simulated clock. The scratch-org checks covered immediate
replay and cursor counts. They did not wait two days to measure expiration.
Glade's local batchSize URL parameter still uses bounded storage.

## DataWeave

Glade runs DataWeave scripts locally. Execution requires the
[native Go helper](INSTALL.md), installed with
`glade toolchain install dataweave`; no JDK is required. The local engine
supports a subset of DataWeave modules and formats. Confirm scripts that rely
on Salesforce resources or additional engine features on Salesforce.

The local engine supports selected functions in Dates, Numbers, Periods,
Types, Math, Coercions, Diff, Tree, Timer, Mime, Multipart and URL. A
missing function or unsupported argument stops the test. Examples include
fractional radix conversions, negative square roots, malformed URIs, custom
diff options and numeric input to `dw::Crypto`. Use the default writer
settings for YAML and `application/dw`. Apex DataWeave rejects NDJSON
output declarations. The `Mime::fromString` function requires API 62.0
or later. Declare the `payload` input explicitly. Glade can still accept
an undeclared `payload` that Salesforce rejects during deployment.
When you import a whole standard library, project checks can miss an
unknown infix function in a branch that never runs.

## ConnectApi and Slack

Local ConnectApi feed reads, including batches, use stored posts and the
caller's record access. Preview fixtures apply to preview requests. Apex
tests use their own `setTest...` registrations. Live content delivery,
generated messages, checkout and feed moderation depend on Salesforce.

The local Slack preview uses project metadata and browser sessions. Slack
OAuth, app installation, packaging and hosted delivery require Salesforce and Slack.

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

The CPU reading is a count of work, not Salesforce's measured milliseconds. Each
statement, loop pass and SOQL or DML row adds a microsecond, and each DML
statement that saves rows a millisecond, so it is far below Salesforce's figure
for code that saves records. It only moves forward within a transaction,
triggers included. Each asynchronous job counts its own. A SOAP debug log at
level Debugonly prints the last value that `Limits.getCpuTime()` returned, as
Salesforce does.

A future, Queueable or Finalizer writes a debug log of its own, as in
Salesforce. `glade exec` writes these beside the caller's log. `glade server`
keeps them as `ApexLog` records, which `sf apex list log`, `sf apex get log`
and VS Code read. It records them for executeAnonymous requests that ask for a
log, as `sf apex run` does; there are no trace flags, the caller's own log is
in the response only, and jobs queued by other requests have no record. A user
reads the logs of their own jobs, a System Administrator all of them. Profiles
set no field permissions on `ApexLog`, so only an explicit permission row hides
a field or the body. Each transaction of a batch has its own log. A scheduled
class runs when its time comes, outside the request, and has no record. It holds 100 logs or 5 MB in memory until you stop it.

Readings in batch, scheduled, queueable and future jobs follow the captured
Salesforce readings in most cases at Apex APIs 50–68, but not in all. Glade
can undercount storage used by a `finally` block and child query results
on a row. Verify heap-sensitive callbacks on Salesforce with the same job
order and call depth.

## Reference targets across test methods

Glade gives each test method a fresh list from `getReferenceTo()`. Clearing
the list affects later describes of that field within the method. Another
method sees the original targets, even if it runs on the same worker.

In synchronous Salesforce runs of a whole test class, we observed methods
running alphabetically by name, including when declared in reverse order.
A method that read `Contact.AccountId` after another method cleared its
targets saw an empty list. The same read in Glade returns `Account`.
Running a method alone or in parallel can change which other methods run
first. Copy the list before changing it and keep dependent checks in one
method.

## Jobs at the end of a test

Glade runs jobs left pending at test end. A queueable can submit a local
project report and look up its pending instance. Reports submitted before
`Test.stopTest()` can return results afterward. Read the metadata with
`instance.getReportResults().getReportMetadata()`.

Only supported project reports and unchanged report metadata can run
locally. Instance IDs are valid within the request that submitted the
report. Hosted report history, background completion outside a test and
other report definitions still require Salesforce.

## Delayed jobs in a local database

Start `glade server --db <path>` or `glade dev lwc --db <path>` to run
delayed Queueables, scheduled batches and Apex schedules. The startup message
shows how many jobs are waiting. Pass `--no-jobs` to leave them waiting.
`glade db ui` leaves them waiting too, and says so when a save starts one.
Another server on the same database can still take a job.

Jobs run with the submitting user's access. In a standalone database,
the worker can run callbacks declared in anonymous Apex or saved through
Tooling. If the database is bound to a project, restore that project and
restart the server when the project is unavailable.
A reset or a fixture that replaces a job removes its saved work. An older
Glade client can rewrite a job without its private key. Glade reports and
discards the unmatched work when it opens the database.

Only one worker runs a delayed job per database. Glade checks the saved
job before marking it `Processing` on disk. An unreadable job goes straight
to `Failed`. If the worker stops during a callback, the next worker marks
the job `Failed` once the lease expires. The lease lasts 30 seconds and
renews every 10 seconds. If a competing write prevents a save, Glade
records the failure without repeating Apex. If the database itself is
unwritable, recovery waits until a worker can write again.

Check any external effects before you submit a failed job again. Each delayed
successor waits for its own delay. A Queueable chain stops after 100
callbacks. Check `AsyncApexJob.ExtendedStatus` for the failure.

A job calls the `hashCode` of its map keys and set members again when it starts, as in Salesforce, but Glade keeps each one where you added it. A key that you changed after you added it can be found in Salesforce and not in Glade, or the other way round. That has not been measured. A job that `Test.stopTest` runs does not call `hashCode` again.

After a schedule name is reused, `System.pauseJobByName` can pause the completed job and leave the new one running. Use `System.pauseJobById` with the new trigger ID.

For a job that uses a class declared in anonymous Apex, the database
stores the block's type and method declarations. The worker recompiles
them against the bound project. It does not run the submitting statements
again. Project classes still come from the current project.

Glade omits transient fields from saved jobs. Enqueue fails if the job
requires session or credential data or a value Glade cannot store.
Jobs saved before 0.5.5 lack the Apex object needed to run them.
If several runs of a recurring schedule fall due while the server is off,
Glade runs it once when the server starts. After a successful run, the next
run follows the schedule in its original time zone. A failed run stops the
schedule. Glade still runs a schedule during submission when it cannot
calculate a due time for the cron expression.

## Saves after an Apex response

An Apex REST or Visualforce remoting response can arrive before a callback
finishes. If the database refuses the callback's save, check the server log
and the job's `ExtendedStatus`. A finalizer or event subscriber has no
separate job row. Its failed save leaves earlier commits in place. Check
external effects before retrying. A database rollback cannot recall an
immediate event receipt or a completed callout.

## Metadata deploys on the local server

A multipart deploy supports Apex classes, triggers and static resources.
The server stores source and resource bytes in the local org's saved metadata.
With a database, these survive a restart. The compiler reads temporary copies
of Apex and its version files in private `.glade-apex-*` directories. The
server removes them on close. It leaves project source files unchanged.

On reload, a deployed component takes precedence over project files with the
same type and name. Other project changes take effect normally. Deploy a new
version to replace the saved one. A class created through Tooling alone still
yields to a project class on reload. A standalone `glade test` reads the
project files.

Deploy tests run in isolated test data. Both org-wide levels run the local
test inventory. Installed package tests are outside that inventory.

## Local server and other processes

When another process saves to the same database, `glade server`,
`glade db ui` and `glade dev lwc --db` start a new server on the same
address. Downloads already in progress can finish. Query cursors, Bulk
jobs, Metadata job results and the logs of jobs last. Request new access tokens. A
Visualforce form opened before is refused; the page that says so shows what
you entered. Your browser stays signed in. If a long request is still
running as the new server takes over, cursors and jobs end with the old one.
Of the finished Bulk and Metadata results, each such start keeps the newest 32
of a kind, and fewer when they hold more than 100,000 rows together. Bulk API
v1 jobs that are still open stay, with their newest batch results up to the
same number of rows. A Bulk job and its results are open to its creator and to
users with Manage Data Integrations. Salesforce documents
that rule for aborting a job; for reading one it has not been measured. The
list of upload jobs still shows the jobs of all users.

All of that ends when the other process resets the database, loads a fixture
in replace mode or gives the org another ID: an old record ID can then name
another record. Do not reset a database with Glade 0.5.5 or older while a newer
server on it has an upload open: the server may not notice, and the upload can
change a new record.

A form open in `glade db ui` can still be saved after another process saves,
and after `glade db ui` itself starts again on the same address. If its record
was changed since you opened the form, the first save is refused and the form
shows what is saved now beside what you typed. After a reset the form is
refused for good; copy what you typed before you reload the page.

- A write that overlaps another process's save can fail. If a write is still
  running when the new server is ready, the server waits briefly, then
  refuses new writes and tries again after the running write ends.
  In a Visualforce remoting batch, check each call's result before
  retrying. Successful calls commit independently.
- If the project fails to load or the server has unsaved changes, it keeps
  serving its previous data. A full save would overwrite the other process's
  changes and is refused. A manual restart can discard a record counter
  repaired after a conflicting insert.
- Creating an `ApexClass` or a `MetadataContainer` through the Tooling API
  needs the Author Apex permission in Salesforce. Glade does not check it, and
  the behavior there has not been measured.
- Saves by Automated Process, as in a platform event trigger, are not checked
  against the sharing of a record's parents. Salesforce has not been measured
  there.
- A queueable that a Visualforce page submits can report a different exception
  for a denied insert at API 50.0, and keeps the describe and publish access of
  the page's future method, which differs from Salesforce.
- A save through the local server's data APIs runs the project's Apex triggers.
  In a project without triggers, a save of one record, also an upsert, runs a
  record-triggered flow before the save only for an insert, not for an update or an
  upsert, and a save whose flow calls an Apex action is refused with `requires Apex
  action execution support`. The same holds for a record of an upsert that has to be
  saved alone, such as the second of two with the same key. Record collections and Bulk
  requests run their flows for the whole batch, with Apex actions.
- Visualforce Remote Objects store text that a field cannot hold, such as `abc`
  in a number or a date, if the save runs no trigger or flow. Lightning record
  saves and the UI API do so for checkboxes only. All of them refuse it for
  datetimes and times. REST, Bulk API and SOAP refuse it for every field.
- A datetime that a page of 0.5.5 or older stored without a time zone, such as
  `2026-12-28T10:11`, keeps its text. Apex throws a `System.TypeException` when it
  uses the value. Enter the datetime again to repair it.
- A Lightning or UI API save refuses text that is no datetime or time with
  `Invalid datetime format: soon` or `Invalid time format: soon`. The wording
  follows the captured one for dates. Salesforce's own was not captured.
- An upsert by external ID inside a composite request answers 204 without a body
  for a known record. The answer of a single request, 200, is captured; that of a
  subrequest is not.
- A read of `composite/sobjects/<object>` with an empty Id in the list is refused with
  `MALFORMED_ID`, and a blank `fields` like a missing one. Neither was captured.
- Include `Name` or `Alias` when importing `AutomatedProcess` users. If both
  are missing, REST queries show the two imported records under the platform
  names, but Glade cannot tell which of them runs event triggers.
- Older databases did not mark public group settings that came from the
  project. On the first reload, Glade refreshes rows that exactly match the
  old generated format. An edit or import in that same format with no audit
  history is indistinguishable from a project default. Check those settings
  after upgrading.
- If requests are still running on two earlier servers, a request that needs
  another one can return HTTP 503. Retry once a request finishes.

The playground loads such a write before its next run or view. A save that
another process overtakes is refused; run it again. The first reset or example
load over records you have not seen in the database view is refused too, and
leaves your workspace files as they are. With `--examples`, opening the page
loads the first example only while the database holds no records of yours. If
the changed database cannot be
loaded, runs and the database view report that until you start the playground
again. Before using
`glade playground --reset-on-start`, close other programs that use the same
database. Glade checks for open Glade connections and active SQLite
transactions. An older Glade version or another SQLite tool can keep an
idle database open without holding a lock.

If reset cannot restore a nested database because its name is taken or
the drive cannot create a hard link, Glade reports where it kept the
database. Move it to a safe location before retrying.

If playground reset fails while clearing the cache or workspace, it can restore the database file but lose committed changes still in its SQLite write-ahead log (`-wal`).

On a drive without hard links where VS Code's Export Local Data cannot
rename without replacing (Linux without system Python 3, for example), it
copies the file into place. The destination then appears before it is whole.
An existing file is still never overwritten.

## Queueable classes declared in a trigger

In a test that enqueues a job defined inside a trigger, Glade kept the
record the job inserted after `Test.stopTest()`. The same query on
Salesforce returned no records.

## Event publish callbacks

`EventBus.publishWithAccessLevel` accepts a list of several event types with one callback and reports an outcome for each type. It has not been measured whether Salesforce refuses such a list, as `EventBus.publish` does.

## Qualified variables in a trigger

Use a trigger variable directly, for example `:name` in a query. Salesforce
can raise an internal error for `:this.name`, and a write to `this.name`
can store the trigger itself. Glade reproduces these failures for direct
access. Longer paths such as `this.row.Name` still use the variable as
their starting point. Their behavior on Salesforce is unverified.

## Records and their parents

- A cloned record whose insert failed can list `Id` in
  `getPopulatedFieldsAsMap`.
- After `record.Parent = null`, `getPopulatedFieldsAsMap` can list `Parent` in
  Glade and not in Salesforce, or the reverse.
- In a test without `SeeAllData=true`, `Owner` is null in Salesforce when the
  owner is a user or queue from before the test, such as the user who runs it.
  Glade gives the owner. This is so for each field of `Owner` on a Case, Lead,
  Task, Event or custom record, also in a child list, a batch or behind another
  lookup, and a filter such as `Owner.Name = 'x'` finds nothing. Both give the
  owner when the test or its `@TestSetup` creates or updates that user, and
  through `TYPEOF Owner`, `Account.Owner`, `CreatedBy`, `GROUP BY Owner.Name` and
  formula fields. A test that has to pass in both creates the owner itself.
- In system mode, `Who.Title`, `Who.Phone`, `Who.Email` and `What.Phone` give the
  value of the contact, lead or account in Glade. In Salesforce they are always
  null, and a filter on them finds nothing. In user mode Glade does the same.
- `Owner.NameOrAlias` is refused, and so are `NameOrAlias`, `Username` and
  `IsActive` through `What` and `IsActive` through `Who`. Salesforce gives a value.
- In a test, `Task.Who` is null in Salesforce when it is the contact of a person
  account that the test created. Glade gives its `Name`.

## Roll-up summary fields

- When a delete or undelete affects several child objects, Salesforce orgs
  can run the objects in different orders. Glade uses object name order
  for cascaded deletes and the reverse order for restores.
- When you restore a record over two levels of roll-ups, Glade updates the middle object before the top one, as in 0.5.4. No capture covers this order.
- When two parents reject an undelete, a failed row can have fewer error
  messages in Glade. Check the result for each row.
- A formula over a roll-up can show another value in an after delete trigger.
- A merge of Cases does not run the flows before the delete of the Cases that it
  takes away. This has not been measured on Salesforce.
- After a merge, a query with `ALL ROWS` still shows the last totals of the record
  that was merged away. This has not been measured on Salesforce.
- In a partial update of a list with several object types, a parent that refuses its
  new total fails only the records that caused it. This has not been measured on
  Salesforce for a parent two levels up.
- `MIN` and `MAX` can differ in DML inside a trigger. There, Salesforce itself does
  not always count the rows of the outer statement.

## Partner account updates

In saved Apex, Glade can reject `IsPartner` in an `Account` constructor
even with Communities enabled. For an existing account, you can set the
field after assigning the record ID.

Glade can also accept an assignment to `IsPartner` on an account without
an ID when Salesforce rejects it. At API 67 and later, an upsert in saved
Apex can succeed in Glade when Salesforce reports inaccessible fields.

## Inserts with loaded defaults

Glade can accept an explicit assignment to `Group.OwnerId` that Salesforce
rejects at assignment time. With a standard user, a plain `PermissionSet`
in the same list as loaded records can also save when Salesforce denies it.

For a loaded Contact inserted in user mode, the error can name different
fields after a clone or a call to `StandardSetController.getRecords()`.
After a permission set insert, Glade can report mixed DML before the field
access error.

## Fields of Account

In a project without a scratch definition or `org.features`, Glade does not
know your org. The field map of `Account` then has `RecordTypeId` and
`IsCustomerPortal`, which an org without record types and portals lacks. For
the exact list of a plain Developer org, declare it, for example with
`{"edition": "Developer"}` in `config/project-scratch-def.json`. A record type
of `Account` in your project then brings `RecordTypeId` back.

In a project that declares no org, the field map of `Account` is longer inside
`System.runAs` than outside it, whoever the user is: it also has `Division`,
`BillingStateCode`, `BillingCountryCode`, `ShippingStateCode` and
`ShippingCountryCode`. A test that compares the two counts can fail. With a
declared Developer or Enterprise org both maps have the same fields.

In a declared Developer org the field map leaves `IsCustomerPortal` out, but
Glade still compiles, queries and writes the field. Salesforce does not know it
there, and refuses `put` of the field in an Enterprise org too.

## Upserts

- If a row conflicts with stored rows on two unique fields, Glade names one of the
  fields in the error message. Salesforce did not name the field in tests. Do not
  compare the whole message.
- When `Database.upsert(record, field, false)` refuses a single record that it
  matches by an external key, `getId()` is null in Glade. From API 53.0 Salesforce
  gives the ID of the stored record. For a refused new record, `isCreated()` can be
  false in Glade and is true in Salesforce. Lists and upserts by `Id` give the right
  ID.
- A row of SOAP or Bulk that gives both the ID of a parent and its external ID is
  saved with the ID in Glade. REST and Apex refuse such a row, as Salesforce does.
  SOAP and Bulk were not compared with Salesforce here.

## Deleting related records together

When one list includes a parent and its children, or several kinds of
children that update the same roll-up, the order of delete triggers can differ
from Salesforce. Glade keeps these records together for the cascade or roll-up.

## Static and private methods

Glade can accept a call through an instance when only a static overload fits the arguments.

`glade check` can miss a call to another class's private method on a list
element or a new object, such as `rows[0].work()` or `new Helper().work()`.

## Apex field initializers

- In a test class, Glade can miss a call to an inaccessible method through an `@TestVisible` field.
- At API 50, Glade can accept `new commercepayments.AuthorizationReversalRequest(amount(), 'x')` when a helper returns `Double`. This constructor requires API 51.

## Variables with the name of a type

- If an Apex class shares a name with a Salesforce object, Glade can accept a static field read through an instance, such as `(a).title`. Use the class name instead.

## Relationship names and fields in dynamic SOQL

- When `TaskRelation` is unavailable, a child query on `TaskRelations`
  can report an unsupported object in Glade. Salesforce reports an
  unknown relationship.
- `Database.query` can accept a custom field on a polymorphic parent when
  the path starts with the object name. For example, if Account has
  `Destination__c`, Glade can accept `Task.What.Destination__c` even though
  it rejects `What.Destination__c`.
- `Database.getQueryLocator` and `Database.queryWithBinds` can accept an
  extra `__r` on a standard child relationship. Use the relationship name
  from describe, such as `TimeSheetEntries` on `TimeSheet`.

## Records that sharing opens or hides

Sharing sets can follow a chain of lookups to the user's Account or Contact.
Check mappings with more than one possible parent type on Salesforce. Also
check rules that name a portal role, especially when several portal users
share an account. Glade creates a role for each user and can report a
different role name or group membership. A query for a new Partner user's
`UserType` can return null even when the user has a Partner role.

For owner rules on private Accounts, Cases, Opportunities, Leads and Contacts,
check other external profiles besides Customer Community Plus on Salesforce.
In a test with Accounts that all users can edit, Salesforce refused a user-mode
update of an Account by another user if the same test had changed its owner.
Glade saves it. The reason in Salesforce is not known.

On records saved before the test, Salesforce refuses a partial user-mode
update that names the present `OwnerId`, if the user has only Edit access.

For external users, also check what a share, a team or a rule on an Account
gives on its Contacts, Cases and Opportunities, and the other way round.

`<`, `<=`, `>` and `>=` on a picklist compare the value. Salesforce compares the
label, and `<` finds records without a value too. On a multi-select picklist
Salesforce refuses these operators and `LIKE` ("invalid operator on multipicklist
field"); Glade answers them. Glade also accepts `LIKE ('a', 'b')` in the text of a
query, which Salesforce refuses; a bound list works in both.

A search that asks for a function on a field of the parent, such as
`RETURNING Note__c(Id, toLabel(Parent__r.Status__c))`, returns no value for it.
Query the field instead.

Glade does not check every lookup or manual share of a standard record.
Check changes to required lookups on Salesforce. Transferring an Opportunity
whose Account is hidden can return a different error code.

A report lists the saved records but follows the shares of the running
transaction. A share that you add or remove before the report runs already
changes what it lists. Save the shares first and run the report in a later
transaction.

## Package dependencies

If a package is mapped by name alone and its source is missing, Glade can report compile errors for every test, even ones that do not use the package.

At API 50.0 Glade accepts a saved class that calls `Database.update` on a
`PermissionSetAssignment` to revoke it. Salesforce rejects the update
when compiling the class.

Salesforce refuses a prefix such as `ns__` that it does not know. Glade
accepts it in queries, Apex, formulas, workflow rules and flows when your
project declares `ns` nowhere and has an object, field or relationship of the
same name without the prefix, so a query on a package you have not declared
can read your own object of that name. `record.ns__Field__c` still fails to
compile when `record` is declared with your custom object's name without the
prefix.

While `glade dev vf` or `glade dev lwc` runs, some setup changes wait for a
restart: networks, sites, email templates, reports and dashboards, and grants
you take out of a permission set or profile. A database also keeps the
permission sets, profiles, roles and queues it was made with. The terminal and
the page say so.

## Labels of package artifacts

Older package artifacts and captures that list only label names have no
text for `glade test` to read. Rebuild the artifact from source for public
label values. Load the package as source if a test needs translations.

With the package only under `project.externalNamespaces`, code that reads
`Label.ns.Name` compiles, but a test that runs it fails with
`unknown variable "Label.ns.Name"`. A captured or older artifact
that lists only names fails the same way. Declare the package's source, or an
artifact built from it, under `project.managedPackageDependencies`. If your
project is the package itself, set `namespace` in `sfdx-project.json`.

## Whole numbers from flows

A whole number that a flow's Update Records element sets as a literal on a Number
field without decimal places reads as 50.0 in a trigger, as on Salesforce. Numbers
from a Create Records element, a variable, a constant or a formula, and those for
other fields, read as 50. No capture covers them.

## Flow elements that Glade passes over

`glade check` and the test report name every part of a flow that does not run, with the
flow, the element and the reason. The save goes on without the part, except where a
filter needs what the part would have filled: Get, Update or Delete Records with Not In, or
with another operator than Equal To and Is Null, and a value that is empty because Glade passed
over the element that fills it. The element fails then and names both, and changes
nothing. Such a value is a variable, a field of a record variable or of `$Record`, or the
automatic output of the element, and what an Assignment, a loop, Get Records or a subflow
makes of it. A filter by a formula or a text template that names an empty value of this
kind fails with every operator. Not covered are a variable that a Decision left empty, and
a value that is not empty: a collection that holds something is used as it is, also when
the part would have added more, and so is a text that an Assignment or an input of a
subflow has made with the empty value. The order of the elements does not count: the filter
also fails where the element that was passed over is on another path. These parts are
passed over:

- quick actions, except those of type Create that name the field of the parent record
- Transform into a collection and a Collection Sort of single values
- what follows a wait that pauses the flow, as it runs in a later transaction
- scheduled paths that run hours or days after the record or after a field, and start
  conditions that Glade cannot read
- subflows whose elements have no order that Glade can follow
- some outcomes of a decision with a condition that Glade cannot read: Is Changed on a field
  of a parent, on a formula or on a variable, and global variables such as `$Organization`
  and `$Api`. The flow takes the next outcome. This holds where the outcome also tests a
  formula or has a logic with NOT, and in old flows without a start element; elsewhere the
  save still fails, and the error names the outcome

Send Custom Notification checks its inputs as Salesforce does and then delivers nothing.
Kinds of recipients other than users are not checked, except accounts.

A flow formula that Glade writes into a text field shows a number, a date or a time in the
form of the running user for `en_US`; the other languages have only the number and the date.

## Apex actions called from flows

- The REST resource `actions/custom/apex` is not available on the local server.
  A call is refused with a message that says so.
- `Invocable.Action.invoke()` of a flow runs the flow once for each invocation,
  one after the other. Salesforce runs all of them as one batch. An Apex action
  gets all invocations in one call.
- In a flow of a save, an input that Glade cannot read is null, as in 0.5.5, and the
  save goes through. `glade check` names the flow, the action and the input, except where
  the value depends on the record of the save, such as a formula field of `$Record` that
  Glade cannot calculate. Examples are
  the server URLs of `$Api`, most fields of `$Organization` and `$Profile`, a `$Label`
  that the project does not have, and a formula that names one of these or a variable
  with such a default. `$Setup`, `$Api.Session_ID`, `$Flow.InterviewGuid` and
  `$System.OriginDateTime` have a value. In an interview that Apex starts, an input
  that Glade cannot read fails the action with an error that names the three.
- If one invocation of `Invocable.Action` is refused, the method runs twice for the
  others. The records that the first run saved are taken back. Its static variables,
  callouts and emails are not, so a method that runs only once because of a static
  variable does nothing in the second run, and its records are lost. What the
  constructor of a request class writes is not taken back either, also for the refused
  invocation. No capture covers this.
- An empty Boolean that an assignment gives to a checkbox of `$Record` after the save
  is saved as false. No capture covers this order of elements.
- A number that a flow passes on keeps no trailing zeros of its field, formula or
  variable: 1.5 where Salesforce gives 1.50.
- An Id of 15 characters has 18 in the list that the method receives. Salesforce
  keeps 15 until the method reads it as an Id.

## Flow statements

A delete with partial success is made again without the refused records, as in Salesforce. Static variables keep what both attempts did, and only the last one counts toward the limits.

If a flow before a delete writes a number that the parent's roll-up adds up, for records of the same delete, the parent's update triggers run once more and see a total with the new number. Salesforce counts the old number until the record is gone. The total that is stored in the end is the same.

Interviews of one save that write different values to the same record share one
statement of at most twelve parts, as on Salesforce. A flow that runs before a
delete still uses one statement for each value. No capture covers this case.

## Refused values and triggers

Glade refuses a value that its field cannot hold with the answer of Salesforce, whoever
writes it, and runs the triggers of the other records as often. Some cases differ:

- A flow after the save writes an inactive picklist value into its own record by an element
  with a fault path. The fault path starts before the `before update` triggers run again.
  No capture shows what Salesforce does there. Without a fault path they run once more in
  both.
- `Approval.process` is not available, so the field updates of an approval do not run.

## Flow queries

Glade cannot read some values in a flow: `$Setup`, `$Api` and most fields of
`$Organization` and `$Profile`, a `$Label` that the project does not have,
`$Flow.InterviewGuid`, a field of the running user
that the project does not have, an object that an Apex action returns in a class of
its own, and a formula field whose formula uses one of these or a function that Glade
does not know. A flow that uses one of them fails with an error that names the flow, the
element and the value, and the element changes nothing:

- as the value that Update Records writes, or that replaces a value of `$Record`
- as the input of a subflow, also when the subflow does not use it in such a place
- as the default of a variable, or copied from one variable to another, that is used there
- in a filter of Get Records, Update Records or Delete Records, or in the condition of an
  update of `$Record`, unless the other filters decide without it

Apex that saves the record cannot catch this error with `try` and `catch`. An element
with a fault path takes that path.

Up to 0.5.4 the value counted as empty. A filter with Not Equal To or Contains then
found every record that has a value, and an update emptied the field. Put the value
into a custom field of the record that starts the flow, and use that field.

Some uses do not fail. With Equal To, Get Records and Update Records find no record by such
a value. Delete Records fails if it finds nothing that way. Create Records, decisions and
texts get an empty value, and so does an input of an Apex action in a flow of a save
("Apex actions called from flows"). An empty field of `$Record` stays empty when a flow
assigns such a value to it, and a later filter that uses the field takes it for empty.

The filters of Get, Update and Delete Records, and the condition of an update of
`$Record`, compare as measured in Salesforce. Where nothing is measured, the element
fails and changes nothing:

- a text field that tells upper from lower case, when the value differs only in case
- Contains on a multi-select picklist with a part of one of its values
- In and Not In on a time field, and in the condition of an update of `$Record` on an Id
  or lookup field
- a collection of amounts (Currency) against a field that is not a number
- a fixed number compared with a text in a flow of a version above 50.0 and below 62.0,
  or with Contains, Starts With and Ends With
- a filter of an update of a parent or of a record variable, when a query and a
  comparison in memory would differ
- a formula field whose result fits only before or only after it is rounded to the decimal
  places of the field
- a checkbox that Salesforce calculates and Glade never sets, such as
  `Opportunity.HasOpportunityLineItem`, in a filter for unchecked records
- a formula resource that names something Glade cannot read
- greater, less, Starts With and Ends With with a value that is empty, where the flow does
  not say for certain where the value comes from, such as a field of a record variable

A collection with an empty entry ends a query of a flow on a number, date or checkbox field
with an internal error, as in Salesforce. No fault path and no `catch` takes it. The same
holds for a collection of dates that Apex passes in, and for some filters on a multi-select
picklist.

An element whose filter Salesforce does not accept fails too, such as Starts With on a
lookup or a text on a number. A flow with NOT in the logic of its filters does not run.

- `IsClosed` and `IsWon` follow the status or stage. The values come from the project's
  `CaseStatus`, `TaskStatus` and `OpportunityStage` value sets, or else from the standard
  ones. In a flow before the save of a case or a task, `IsClosed` is still that of the
  stored record, and false for a new one. For a status that nothing describes the stored
  flag counts: Equal To false finds no such record.

## Time zones

- Glade reads its own time zone database (tzdata 2026f, Cuba 2026c) on every
  machine. Zone rules that change later need a new Glade release.
- Some offsets before 1970 differ from Salesforce, for example
  `America/Denver`, `Europe/Berlin`, `Asia/Tokyo`, `America/Inuvik`, the
  `Antarctica/` stations and the `SystemV/` zones with daylight time.

## Ids with 15 characters

A text with 15 characters does not equal an Id in a `Set<Object>`, as a key of a
`Map<String, ...>` or in a list search, as in Salesforce. Glade treats an Id cut
from the URL of a page the same way. No capture covers the URL.

## Payment response text

- `String.valueOf` of a `commercepayments` response or notification matches
  Salesforce only for some `SaleResponse` values.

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

- In a partial save, a Flow that deletes records by a text field can report
  success when nothing matched. Salesforce rejected the source record.
- In the Flow save tests at API 67 and 68, Apex could read a custom text
  field without a field permission grant in Glade. Salesforce rejected the
  query. The results agreed when the field permission was granted.

- Glade applies private sharing as soon as the metadata loads. In fresh
  orgs, user-mode and sharing-enforced Flows could initially read and update
  another user's Account. Deleting it failed. Later runs saw only the user's
  own Account. API 62 showed both outcomes in separate captures, so the
  caller's API version alone does not explain the difference.
- Starting a screen Flow from Apex raises a `FlowException` before its
  subflow runs. Glade does not run interactive screens.
- When you insert several object types together without Apex triggers or
  roll-ups, an after-save Flow on the first type can already see records of
  later types. Use separate `insert` statements in the order you need.

- For email that a flow started from Apex logs, a trigger that throws passes its
  exception on unchanged. No capture shows what Salesforce does.
- Outside tests, the versioned `User` field list has been verified for a
  default Developer administrator. Other profiles and org configurations
  can still show the same list at different API versions.
- In anonymous Apex, `Database.query` with `WITH SYSTEM_MODE` can return
  permission set assignments directly or in a child query where Salesforce
  raises `System.SecurityException`.
- A REST query of `UserRecordAccess.HasReadAccess` and the other access fields
  of a record gives them as flat keys, such as `"UserRecordAccess.HasReadAccess"`.
  Glade nests the fields of other parents in an object. The form in Salesforce
  has not been captured.
- The local server keeps unrestricted data access for administrators, projects
  without permission files and users whose profile it cannot resolve. For other
  users, some standard field lists and write flags still differ from Salesforce.
  Anonymous Apex on the local server can also compile a reference to a field
  even when its describe flags report that access is denied.
- Requests to the local server and the jobs they queue refuse what the user has
  no grant for. No capture covers a project with a namespace, remoting,
  Lightning controllers, flows, event subscribers or the jobs of anonymous
  Apex, so Glade leaves such objects and fields open there.
  `EventBus.publish` does not check the grant at API 67 and 68.
- A custom profile with View All Data and no object grant can create, edit and
  delete `Asset`, `Contract`, `Holiday`, `Task` and `Event` in Glade, as in
  0.5.4. View All Data gives only reading in Salesforce.
- With the standard `CommerceUser` permission set, some users without
  administrator access can read `Order`, `Product2`, `Pricebook2` or
  `Individual` in Salesforce while Glade's Apex describe reports the object as
  not accessible.
- Any signed-in user of the local server can open another user's Bulk jobs and
  their results, and can change list views. Salesforce may refuse this.
- `AppMenuItem` and `Schema.describeTabs()` show a Classic app and its tabs to every
  user in a test, with or without a permission set that gives them, and so also
  where a group mutes them. Salesforce leaves them out.
- In `System.runAs`, Glade refuses to move a detail record to another master
  that the user owns, and saves a system-mode update that sets a lookup the
  user cannot read. Salesforce does the reverse in both cases.

## Apex query checks

- An administrator can use a custom field of a standard object without a field grant
  in user-mode queries, searches and saves, and `Security.stripInaccessible` keeps
  it. On `Account` this holds only through a lookup, such as `Account.Secret__c` in a
  query of `Case`. Salesforce refuses such a field, and Glade refuses it to other
  users. Describe in tests does report the missing grant. Deploy the field permission
  in a profile or an assigned permission set.
- With `WITH SECURITY_ENFORCED`, an administrator can read a custom `User`
  field without a field grant through `Owner`, `CreatedBy` or
  `LastModifiedBy`. For a restricted user, Glade refuses some queries that
  Salesforce runs, such as `Dashboard.Folder.Name`, `Group.Owner.Name` or
  `Owner.NameOrAlias`.
- In a `WITH SECURITY_ENFORCED` child query, Glade refuses some `ORDER BY`
  fields and `Owner` filters that Salesforce does not check. It also refuses
  `CaseComments` and `OpportunityContactRoles` for a user who reads the parent.
- `HAVING` on a parent field, such as `HAVING Parent.Name = 'x'`, can keep no
  row.
- `FORMAT()` of an aggregate, such as `FORMAT(MAX(Amount))`, fails.
- A quoted value compared with a date field is not refused.
- An aliased `toLabel()` of a standard field declared as plain text, other
  than `Name`, still answers.
- `GROUP BY` of a parent's auto number field, such as `Account__r.Number__c`,
  can answer or raise a permission error that Apex can catch. Salesforce ends
  the test.

## Limits of a Bulk job with triggers or record flows

The local server saves the rows of a Bulk insert, update or delete that starts triggers
or record flows in one transaction, and counts all of them against one set of limits. The
Salesforce documentation starts the limits again for each 200 rows. In strict limit mode a
large job can therefore fail in Glade: 25,000 rows with a trigger that runs one query for
each 200 rows need 125 queries and 25,000 DML rows. The default limit mode of the server
does not refuse them. Smaller batches avoid it. No capture shows such a job.

## API response gaps

The local server does not answer every version in a request path. Below
`v50.0` it answers REST and Bulk requests with an unsupported version error.
For a user with unrestricted access, some requests need a newer version: a
describe `v60.0`, `v62.0` or `v65.0` to `v68.0`, and a REST search or a
Bulk job of `/services/async` `v60.0` or `v65.0` to `v68.0`. Use a version
listed by `/services/data`. Apex classes are unaffected.

A `ROLLUP` query in Apex, or on more than one field, can return its subtotal
and grand total rows in another order than Salesforce.

## Lightning templates

- Glade accepts a template loaded only with `import()` although its compiled script does not parse, as with the shorthand `{({a})}`.

## Databases opened by an earlier release

A Blob that is not UTF-8 text reads as empty in Glade 0.5.4 and earlier once
0.5.5 has saved it, and the next save of that record there drops the bytes.

## Windows

Native Windows support is new. A release has amd64 and arm64 zip archives only
when they passed the release check on Windows. Most of the test suite runs on
macOS and Linux only, and the walkthroughs have not been followed on Windows.

- The persistent test server is not available on Windows. `glade test serve`,
  `glade test daemon stop` and `glade test --connect` stop with a message that
  says so. `glade test` runs the tests in its own process, and
  `glade test --daemon --watch`, which VS Code uses, keeps one running.
- Not tried on Windows yet: a junction or symbolic link as toolchain or program
  folder, attestation checks with the real GitHub CLI, the Scoop and winget
  manifests, the full-screen terminal views, and the VS Code extension.
- In Windows PowerShell 5.1, the installer refuses a `GLADE_HOME` so deep that
  a toolchain file would pass 259 characters. PowerShell 7 has no such limit.
- Terminal input that does not come from a console, such as a pipe, is read as
  UTF-8 and not in the system code page.

## Classes saved before API 50

Some refusals added in 0.5.5 are captured at API 50 and later only: payment
request and response calls, `List.addAll` with a Set of another type, two
`execute` methods in a batch class, unknown annotations on trigger methods, and
the collection, parent record and query refusals at run time. Glade accepts
these in classes saved before 50, as 0.5.4 did, even where Salesforce may
refuse them. The private setter of a static property is not checked when both
classes are saved before 45. Saves through REST and Bulk always follow the rules
of 50 and later.
