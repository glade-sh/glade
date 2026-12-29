# Glade v0.5.5 known issues

## Workflow rules beside record-triggered flows

In one update of several rows, an object with workflow field updates and
record-triggered flows takes each row's workflow and flows in turn, as in
0.5.4. Salesforce documents workflow rules before flows for the whole batch;
no capture covers it yet.

If a workflow field update starts the update triggers again and an after update trigger refuses the record with `addError`, Glade ignores the refusal and keeps the record.

## Query locators

A Composite Graph that only reads drops the query cursor it created, so the
next paged query can reuse its `nextRecordsUrl` and the graph's URL then
returns that query's page.

Standard REST and Tooling query pages stay in memory for up to two days
on a running server. Restarting the server, replacing the org, a data reset or
a fixture load in replace mode clears them.
The two-day deadline follows the Salesforce specification and has been
tested with a simulated clock. The scratch-org checks covered immediate
replay and cursor counts. They did not wait two days to measure expiration.
Glade's local batchSize URL parameter still uses bounded storage.

A row fetched through `Database.getQueryLocator` or a cursor has null in its
`UserRecordAccess` fields, such as `HasReadAccess`. Query the record directly
to read them.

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
`glade db ui` leaves them waiting too. Another server on the same database
can still take a job.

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

A delayed job keeps each map key and set member where you added it and does not call its `hashCode` when it starts, like an immediate job. It has not been measured whether Salesforce files keys with their own `hashCode` again at that point.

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
address. Downloads already in progress can finish. Start open Bulk and
Metadata jobs and queries again, refresh Visualforce forms and request
new access tokens. Your browser stays signed in.

- A write that overlaps another process's save can fail. If a write is still
  running when the new server is ready, the server waits briefly, then
  refuses new writes and tries again after the running write ends.
  In a Visualforce remoting batch, check each call's result before
  retrying. Successful calls commit independently.
- If the project fails to load or the server has unsaved changes, it keeps
  serving its previous data. A full save would overwrite the other process's
  changes and is refused. A manual restart can discard a record counter
  repaired after a conflicting insert.
- Records saved in the database manager (`glade db ui` and its local routes)
  do not run Apex triggers, so a trigger's `addError` does not stop them.
- Creating an `ApexClass` or a `MetadataContainer` through the Tooling API
  needs the Author Apex permission in Salesforce. Glade does not check it, and
  the behavior there has not been measured.
- Saves by Automated Process, as in a platform event trigger, are not checked
  against the sharing of a record's parents. Salesforce has not been measured
  there.
- A queueable that a Visualforce page submits can report a different exception
  for a denied insert at API 50.0, and keeps the describe and publish access of
  the page's future method, which differs from Salesforce.
- A save through the local server's data APIs does not run Apex, for any user,
  as in 0.5.4. This covers REST records, collections, composite and tree
  requests, Bulk 1.0 and 2.0, SOAP, the UI API, Lightning record saves and
  Visualforce Remote Objects.
  - Triggers do not run, also not those of a parent whose roll-up changes. A
    trigger's `addError` does not stop the save, and the jobs, email and events
    that a trigger would start do not start.
  - Record-triggered flows run once for each record, one record after the other,
    before and after the save. A flow does not see later records of the request.
  - If a flow calls an Apex action, the save is refused with `requires Apex
    action execution support`. A flow's asynchronous and scheduled paths do not
    run.
  - A platform event that the save or its flow publishes is stored, but its
    triggers and flows do not run.

  DML in Apex runs all of this, for example from anonymous Apex, a controller
  or a test.
- Include `Name` or `Alias` when importing `AutomatedProcess` users. If both
  are missing, REST queries show the two imported records under the platform
  names, but Glade cannot tell which of them runs event triggers.
- Older databases did not mark public group settings that came from the
  project. On the first reload, Glade refreshes rows that exactly match the
  old generated format. An edit or import in that same format with no audit
  history is indistinguishable from a project default. Check those settings
  after upgrading.
- If two earlier servers are still sending downloads, a request that needs
  another reload can return HTTP 503. Retry once a download finishes.

The playground does not read such a write. Its next saved run, seed or reset is
refused, and it asks you to restart it. Before using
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
- A queried `Case.Owner.Name` gives a record in Glade; Salesforce gave `null` in
  one measurement. `Task.Who` and `Task.What` report `Contact` or `Account` where
  Salesforce reports `Name`.

## Roll-up summary fields

- When a delete or undelete affects several child objects, Salesforce orgs
  can run the objects in different orders. Glade uses object name order
  for cascaded deletes and the reverse order for restores.
- When you restore a record over two levels of roll-ups, Glade updates the middle object before the top one, as in 0.5.4. No capture covers this order.
- When two parents reject an undelete, a failed row can have fewer error
  messages in Glade. Check the result for each row.
- A formula over a roll-up can show another value in an after delete trigger.
- If a workflow rule or an after-save flow changes a field that a roll-up adds up, the parent's validation rules and update triggers still see the total from before the change during that save. The stored total is right afterwards.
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

## Upserts

- If a row conflicts with stored rows on two unique fields, Glade names one of the
  fields in the error message. Salesforce did not name the field in tests. Do not
  compare the whole message.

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
Also check edits to related records through an Account rule and sharing
changes after commit.

A query in user mode can return fields of a parent record that sharing hides
from the user, such as `Parent__r.Name`. Query the parent itself to check
access.

A search `WITH SNIPPET` can return matching text from a field that the user
cannot read.

A search that asks for a function on a field of the parent, such as
`RETURNING Note__c(Id, toLabel(Parent__r.Status__c))`, returns no value for it.
Query the field instead.

Glade does not check every lookup or manual share of a standard record.
Check changes to required lookups on Salesforce. Transferring an Opportunity
whose Account is hidden can return a different error code.

A Contact report over all records shows and counts private Contacts that the running user cannot open when the user can read their Account.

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

While `glade dev vf` or `glade dev lwc` runs, a package you add to `glade.yml`
counts from the next class you save. Its own objects and labels appear after a
restart.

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

## Flow statements

After a save of several records, a flow can use one DML statement for each record, as in 0.5.4, if its Create Records element comes with another element that reads or writes records, a fault path, a record variable, a subflow or a second flow that reads records. A save of more than about 150 records can then reach the DML limit in Glade. Glade does not support a Delete Records element in a flow that runs before a delete.

A delete with partial success is made again without the refused records. If a flow before the delete creates records, a trigger on those records runs once for each group of neighboring records that can be deleted, and once for each refused record. With about 50 or more refused records spread over one delete and a query in that trigger, the delete can reach the limit of 100 queries. It is also slower than in 0.5.4: 5 to 8 seconds instead of 0.2 for 2,000 records of which every third is refused. Delete fewer records at a time.

In a save with partial success, if records that a flow creates are refused for three or more rows, Glade can refuse the other rows too, with "Too many retries of batch save".

If a flow and its subflow each have a Create Records element with the same name, the subflow can lose the ID of its new record. A later element that uses the ID then writes an empty lookup, without an error. Give the elements different names.

A Bulk request, or a request with `allOrNone` false, that saves several opportunity products through the local server can set the `Amount` of an Opportunity to 0. This needs a workflow that writes `TotalPrice`, a flow that refuses the line after that, another line that is saved, and an Opportunity without products whose `Amount` was typed in. The answer does not mention the lost amount. Send these lines through REST with `allOrNone` true, or one by one. Quotes and orders are not affected.

## Flow queries

Glade cannot read some values in a flow: `$Label`, `$Organization`, `$Profile`, `$Setup`,
`$Api` and the other global variables, `$Flow.InterviewGuid`, a field of the running user
that the project does not have, an object that an Apex action returns in a class of
its own, and a formula field whose formula uses one of these or a function that Glade
does not know. A flow that uses one of them fails with an error that names the flow, the
element and the value, and the element changes nothing:

- as the value that Update Records writes, or that replaces a value of `$Record`
- as the input of a subflow, also when the subflow does not use it in such a place
- as the default of a variable, or copied from one variable to another, that is used there
- in a filter of Get Records, Update Records or Delete Records, when the filter finds a
  record only because the value counts as empty

Apex that saves the record cannot catch this error with `try` and `catch`. An element
with a fault path takes that path.

Up to 0.5.4 the value counted as empty. A filter with Not Equal To or Contains then
found every record that has a value, and an update emptied the field. Put the value
into a custom field of the record that starts the flow, and use that field.

Some uses do not fail. A filter that finds no record through the empty value goes on:
Equal To such a value finds no record with a value. Where it would find one, as a
checkbox that is not checked, the element fails. Create Records, decisions, texts and the inputs of
an Apex action get an empty value. An empty field of `$Record` stays empty when a flow
assigns such a value to it, and a later filter that uses the field takes it for empty.

Glade compares the filters of Get, Update and Delete Records, and the condition of an
update of `$Record`, as Salesforce does only for the combinations of field type, operator
and value that were measured in an org. The file
`internal/dml/flow_filter_proven_rows.go` lists them. Every other combination compares as
in 0.5.4, which differs from Salesforce in these ways:

- Contains with a text tells upper from lower case. So do Starts With and Ends With
  with a fixed text in Get Records. In Delete Records these two fail the element.
- Starts With, Ends With, greater and less with a variable fail the element where
  the combination is not listed, for example for a picklist with a value.
- Equal To a fixed empty text does not find the empty fields.
- Get Records with Is Null set to a Boolean variable that holds false finds the records
  whose field is empty. So does Update Records, except for a text field.
- `Case.IsClosed`, `Task.IsClosed` and `IsClosed` and `IsWon` of an opportunity are stored
  only when Apex saves the record. The conditions of Flows and of workflow, assignment
  and duplicate rules, and the records that Get Records reads, take them from the status
  or stage as it is now. In a Flow before the save of a case or a task, `IsClosed` is
  still that of the stored record, and false for a new one. A query, most formulas, a
  roll-up filter and the flag of a parent read the stored value, which can be
  old after a save through the API, an import, a Flow or a workflow rule.
- For a status or stage that Glade knows nothing about, those conditions compare the
  stored value as in 0.5.4. The stages of an opportunity and the task statuses that
  Glade knows are the ones stored in the org; the project's value sets for them are not
  read. A custom case status needs the project's `CaseStatus` value set.
- A date field compared with a fixed date and time, or the reverse, compares the two
  texts. Against a value that is read, the comparison is not listed.
- A line of the list answers only for the Flow API versions that its measurements have:
  every line for 62.0 and later, and a line also measured at 50.0 for older flows. A
  time field against a value that is read is not listed from 68.0 on. An older flow
  compares as in 0.5.4 where its line has no such measurement.
- A checkbox of `$Record` that Salesforce calculates and Glade never sets, and a number
  formula of `$Record` that treats blank fields as blanks, compare as in 0.5.4
  when they are the value of a filter.
- The list holds only for a value whose origin in the flow is certain: a fixed value,
  the date, the time and the fault message of the flow, a field of the running user, a
  field of `$Record` or of the one record that Get Records found, and a simple variable
  that the flow fills only with fixed values or with stored fields of these records,
  or that its caller gives. A formula resource, a field of a record variable, of a loop
  or of a parent, the output of an action, a field that an Assignment of the flow
  fills, a text with a merge field, and a variable that an Assignment fills from one of
  these or from a formula field compare as in 0.5.4. There a decimal number in a filter
  of Delete Records counts as an empty text.
- A name that a field of `$Record` shares with a variable, a formula or an element of
  the flow reads what the flow holds under that name, as in 0.5.4.
- A filter on a field of a parent, such as `Parent__r.Name`, compares the field of that
  name on the record itself. Salesforce refuses such a flow or fails the element.
- In an update of `$Record` with "and", a condition that is not listed counts as met,
  and the listed conditions decide. With "or" or a numbered logic the element writes
  nothing unless every condition is listed.
- When Get or Update Records combine their filters with "or" or by numbers and one of
  them is not listed, all of them compare as in 0.5.4.
- Update Records on a parent of `$Record`, such as `$Record.Account`, compares all its
  filters as in 0.5.4.

In a flow after a save that has no Update Records element on `$Record` with a filter,
Glade stores the record once at the end of the flow. So an Assignment to `$Record` is
stored also without an Update Records element, an Update Records of the whole record
costs no statement and no trigger run of its own, and a Get Records after it reads the
record as it was. Where one such element has a filter, each element stores when it
runs, as in Salesforce.

The Collection Filter element is not supported: its result stays empty, so a step that
uses the result does nothing. `glade check` warns about it.

Glade does not calculate a formula field, or a roll-up summary field without a stored
value, for a filter of Get, Update and Delete Records: the field counts as empty there,
as in 0.5.4. A filter that finds a record only through the empty field, as Not Equal To
a value, fails the element with an error that names the field. Any other filter goes
on. Filter by a field that the formula uses.

A formula as the input of a subflow is passed as an empty text when Glade has no answer
for it, for example with a date that is empty, a division by zero or `$Organization`.

A flow that writes a text field of `$Record__Prior` into `$Record` can leave the field
empty. A number that an action or a loop did not give is written as 0, not as empty.

Delete Records compares a number that is written into its filter with 15 to 16 exact
digits. Two whole numbers above 9,007,199,254,740,992 can count as equal.

An update of `$Record` counts a condition in a form that Glade does not know as met,
for example one with a formula resource as its value or on a formula field. With "and"
the other conditions decide whether the record is written. With "or" or a numbered
logic the element writes nothing.

The queries of a flow that Apex starts, with `Flow.Interview` or an action, do
not count toward the SOQL limit. Salesforce counts them and fails the interview
with a `FlowException`.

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
- Glade does not store a `FlowInterview` for a Pause element whose events all
  have conditions.
- Outside tests, the versioned `User` field list has been verified for a
  default Developer administrator. Other profiles and org configurations
  can still show the same list at different API versions.
- In anonymous Apex, `Database.query` with `WITH SYSTEM_MODE` can return
  permission set assignments directly or in a child query where Salesforce
  raises `System.SecurityException`.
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
- Glade does not know which user permission opens `Organization`, `Profile`
  or `Holiday` to a custom profile without object grants. It refuses them only
  to a user who holds no user permission, and otherwise answers as 0.5.4 did.
- With the standard `CommerceUser` permission set, some users without
  administrator access can read `Order`, `Product2`, `Pricebook2` or
  `Individual` in Salesforce while Glade's Apex describe reports the object as
  not accessible.
- Any signed-in user of the local server can open another user's Bulk jobs and
  their results, and can change list views. Salesforce may refuse this.
- In `System.runAs`, Glade refuses to move a detail record to another master
  that the user owns, and saves a system-mode update that sets a lookup the
  user cannot read. Salesforce does the reverse in both cases.

## Apex query checks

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

## API response gaps

The local server does not answer every version in a request path. Below
`v50.0` it answers REST and Bulk requests with an unsupported version error.
For a user with unrestricted access, some requests need a newer version: a
describe `v60.0`, `v62.0` or `v65.0` to `v68.0`, and a REST search or a
Bulk job of `/services/async` `v60.0` or `v65.0` to `v68.0`. Use a version
listed by `/services/data`. Apex classes are unaffected.

At API 67, a REST custom lookup insert with reserved characters in a missing
parent ID reports `MALFORMED_ID`. Salesforce reports
`INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY` for the captured request.

A `ROLLUP` query in Apex, or on more than one field, can return its subtotal
and grand total rows in another order than Salesforce.

## Lightning templates

- Glade accepts a template loaded only with `import()` although its compiled script does not parse, as with the shorthand `{({a})}`.

## Databases opened by an earlier release

A Blob that is not UTF-8 text reads as empty in Glade 0.5.4 and earlier once
0.5.5 has saved it, and the next save of that record there drops the bytes.

## Windows

Glade ships native archives for macOS and Linux on amd64 and arm64. There is
no native Windows archive or Windows installer. The walkthrough has not
been verified on Windows or WSL.

## Classes saved before API 50

Some refusals added in 0.5.5 are captured at API 50 and later only: payment
request and response calls, `List.addAll` with a Set of another type, two
`execute` methods in a batch class, unknown annotations on trigger methods, and
the collection, parent record and query refusals at run time. Glade accepts
these in classes saved before 50, as 0.5.4 did, even where Salesforce may
refuse them. The private setter of a static property is not checked when both
classes are saved before 45. Saves through REST and Bulk always follow the rules
of 50 and later.
