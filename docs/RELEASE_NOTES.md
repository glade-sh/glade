# Release Notes

## Unreleased

<a name="v056"></a>

## v0.5.6 - 2026-12-31

Glade 0.5.6 brings Flows, workflow rules and saves through the local server closer
to Salesforce. Many Flows that Glade skipped now run, and saves that Salesforce
refuses are refused. `glade check` names every Flow that does not run completely.

### Behavior changes / upgrading

- Stop local servers and test daemons before upgrading, then upgrade the CLI
  and test daemon together. The first run rebuilds the derived caches: the
  release uses `sema-v116`, `salesforce-platform-v92` and
  `apextest-runtime-v79`, up from `sema-v115`, `salesforce-platform-v91` and
  `apextest-runtime-v78` in v0.5.5.
- **Look at Flows with Delete Records first.** If its filter finds no record, the
  element is a fault, and without a fault path the save fails with "No records in
  Salesforce match your delete criteria." Connect a fault path that goes on to the
  next element, or put Get Records and a Decision before it.
- **Percent formulas read as 5, not 0.05.** SOQL, REST, Apex, Flows and rules get 5
  for 5 percent. Inside another formula it is still 0.05. Change tests that compare
  or multiply such a field, and remove a `* 100` that you added in a Flow for Glade.
- **Classes saved before API 50** do not get most of the new refusals. Corrected
  values apply at every version.

Saves that passed before and are refused now, as in Salesforce:

- **A workflow or Flow writes a value that its field cannot hold:** a text that is too
  long, an unknown or inactive value of a restricted picklist, a number with too many
  digits, an invalid email address. A workflow still stores a number with too many
  digits, as Salesforce does.
- **A Flow writes an empty Boolean to a checkbox:** `INVALID_TYPE_ON_FIELD_IN_RECORD`.
  Give the variable the default value `{!$GlobalConstant.False}`.
- **An Apex action gets a wrong input** from a Flow: a name that the method does not
  have, or a wrong Id. The save fails with `INVALID_INPUT` or takes the fault path.
- **The same record stands twice in the collection** of Update or Delete Records.
- **A trigger refuses a record** with `addError` when a workflow field update runs the
  update triggers again. Glade ignored that error in the after trigger.
- **The rule of a parent refuses a roll-up total** that a workflow, process or Flow has
  changed. This also counts for saves through REST.
- **A save reaches a limit:** Flow queries count toward 50,000 query rows, a Get Records
  in a loop counts one query for each pass, and one save can write at most twelve
  different values to the same record.
- **A parent is named in two ways in Apex:** `Parent__r` holds a record without an Id
  beside a value in `Parent__c`. Set only one of the two. A detail record needs
  `Order__c = order.Id`; `Order__r = order` alone is refused.
- **Two rows of one upsert have the same key.** Both fail with `DUPLICATE_VALUE`.

Saves that Glade refuses because it lacks something:

- A filter of Get, Update or Delete Records whose answer in Salesforce is not
  measured, or whose value Glade cannot read, fails the element and changes nothing.
  The error names the Flow and the element.
- A flow is incomplete if Glade skips an element, assignment, input or output in that
  flow, a subflow it calls or an earlier flow in the same save. Delete Records and Update
  Records then refuse an empty filter value, an empty collection or a formula or template
  with an empty operand, except for Is Null and empty literals written in the flow.
  Get Records and Create Records still run, but deleting or updating a collection from
  such a Get fails and the error names the flow, the element and what Glade skipped.

Flows and rules that run now, so tests can see new values, records and errors:

- Flows that assign a Date, DateTime, Boolean or collection variable. Glade left them
  out before.
- Workflow and assignment rules with `starts with`, lists of values, picklist labels,
  `greater or equal`, `less or equal`, fields of a parent, or filter logic with `OR`.
  Text ignores letter case in rules. A rule "equals (empty)" holds for an empty field.
- Decisions on fields of a parent, on numbers and dates, and with `NOT` or long logic. A
  record that fits an outcome without a connector ends there.
- `ISNEW()` is true in the Decisions of a Flow of a creating save.
- Not In with a collection that is really empty finds all records, as in Salesforce.
  With Delete Records it deletes them all.
- An Apex action gets the real values of a list parameter such as `List<Id>`. It got an
  object that it could not use, so its queries found nothing.

Other answers that change:

- **`ClosedDate` of a Case** is set when the case is closed and emptied when it is
  reopened.
- **Order of a delete:** the Flows before a delete run before the Apex triggers, for all
  records. A child that is deleted with its parent no longer runs its before-delete
  Flows. A merge runs them for the records that it takes away.
- **Update triggers run once** for all records that a workflow changes, not once for
  each record.
- **Batch jobs outside a test** go on after a failed `execute`. The job ends `Completed`
  with `NumberOfErrors`. Each `execute` starts with new static variables.
- **Sharing:** users see the private Contacts, Cases and Opportunities that the role of
  the Account's owner opens, and the Account of a child that is shared with them. A
  query with sharing shows only the name of a parent that the user cannot see.
- **Permissions that are muted, ended or revoked count no more.** A test whose user had
  only such a permission can fail. Deleted permission rows are gone; `undelete` is
  refused.
- **Reports** leave out fields that the user cannot read, and throw
  `System.NoDataFoundException` without access to the object.
- **`LIKE` on a picklist** compares the label. Use `=` or `IN` for the API value.
- **Roll-up totals show their decimal places** in triggers and queries: 12.00, not 12.
  This matters only for tests that compare the text.
- **Record names:** an update that empties the Name of a custom object stores the
  15 characters of its Id.
- **`Account.Tier`** no longer compiles in classes of API 50.0 to 52.0.
- **Contact data behind `Who`** is null in user mode, the default from API 67.0. Query
  the contact by `WhoId`.

Local server and REST:

- **Saves run your Apex triggers** on every route: REST, Bulk, SOAP, Lightning,
  Visualforce Remote Objects, upserts by external ID and `glade db ui`. A trigger can
  now refuse such a save.
- **Wrong values are refused.** `"1,000"` in a number, `"yes"` in a checkbox and
  `"12/28/2026"` in a date answer `JSON_PARSER_ERROR`; a Bulk row fails with
  `INVALID_FIELD`. Glade stored them before.
- **REST answers have other forms:** datetimes are `2026-12-28T10:11:12.000+0000`,
  numbers are numbers, an upsert of a known record answers 200 with a body and not 204,
  and `GET composite/sobjects/Account` gives a plain list and needs `fields`.
- **Deleted and unknown records** answer `ENTITY_IS_DELETED` and
  `INVALID_CROSS_REFERENCE_KEY`, not `NOT_FOUND`.
- **A failed `allOrNone` composite request** answers 200, and the saves that it undid
  say `PROCESSING_HALTED`.

### Fixed

- Get, Update and Delete Records compare every field type, formula fields and roll-ups.
  `or` and numbered logic such as `1 AND (2 OR 3)` work in all three. A formula, `$Label`,
  `$Organization.Id` and `$Profile.Name` can be the value of a filter.
- Collection Filter, Collection Sort, Update Records on related records and quick
  actions of type Create work in Flows.
- The records of one save share the DML statements and queries of their Flows, so
  larger saves no longer reach the limits too early.
- A Flow or trigger that refuses one record no longer refuses the others of a partial
  save.
- An action input that Glade cannot read is null, and the save goes through. `$Setup`,
  `$Api.Session_ID` and `$Flow.InterviewGuid` have a value.
- One wrong invocation of an `Invocable.Action` fails alone.
- An upsert by external ID finds the same record from Apex, REST and Bulk. Spaces around
  a key do not count, and `7` and `7.0` are one number.
- A REST update or collection insert that names a parent by its external ID sets the
  parent. The lookup stayed as it was before.
- `IsClosed` and `IsWon` follow the status and stage that a Flow or workflow writes, and
  the value sets of the project count.
- Every asynchronous job has a debug log of its own.
- `glade playground` and `glade db ui` keep what you typed when another process saves,
  and refuse to overwrite its changes.

### New

- **`glade check` and the test report name what does not run in a Flow:** the Flow, the
  element and the reason. `glade exec` and `glade server` say at the start how many
  Flows that are.
- **A test that fails for missing rights gets a hint** with the object, field or record
  right that is missing and the permission set or profile that grants it.
- **`glade dev vf` and `glade dev lwc` load changed metadata** such as fields, labels and
  custom metadata without a restart. Your records stay.
<!-- windows-files -->
- **Windows:** the release has `windows_amd64` and `windows_arm64` archives, and
  `irm https://glade.sh/install.ps1 | iex` installs, updates and uninstalls Glade. The
  persistent test server (`glade test serve`) is not available on Windows yet.
<!-- /windows-files -->

### Known issues

The [known issues](https://github.com/glade-sh/glade/blob/main/docs/KNOWN-ISSUES.md)
list the limits that remain. In Flows, Glade still passes over Transform into a
collection, most quick actions and scheduled paths with an offset; `glade check` names
them. Approval processes and escalation rules do not run. In a project without
triggers, a Flow before the save does not run for an update of a single record through
the local server.

### Release validation

- The Apex tests of 103 public projects were compared with v0.5.5. 21,450 results are
  the same. One test that passed now stops, because its Flow reaches a class of a
  package that is not loaded.
- The Apex tests of 11 private projects give the same results as before.

<a name="v055"></a>

## v0.5.5 - 2026-12-29

Glade 0.5.5 follows Salesforce more closely in compile checks, access, saves,
triggers and Flows. It fixes lost and wrong data in the local tools and in
roll-up summaries, and it saves records with roll-ups much faster. The local
server now runs delayed jobs and picks up records that other commands save.

### Behavior changes / upgrading

- Stop local servers and test daemons before upgrading, then upgrade the CLI
  and test daemon together. The first run rebuilds the derived caches: the
  release uses `sema-v115`, `salesforce-platform-v91` and
  `apextest-runtime-v78`, up from `sema-v114`, `salesforce-platform-v90` and
  `apextest-runtime-v77` in v0.5.4.
- **Local databases.** Delayed jobs that an earlier release left in a database do
  not run; submit them again. Do not go back to 0.5.4 with a database that 0.5.5
  has saved: files that are not text read as empty there and are lost with the
  next save.
- **Names of a package you declare no longer mean your own.** If `glade.yml`
  declares `pkg`, `[SELECT pkg__Tag__c FROM Child__c]` fails unless the package
  has that field. Before, it read your own `Tag__c`. Write `Tag__c` for your own
  field. A prefix that your project declares nowhere still reads your own field
  or object of that name.
- **A label of a package needs the package.** `Label.pkg.Greeting` no longer
  compiles if your project does not declare `pkg`. Add the package's source, or
  an artifact built from it, to `project.managedPackageDependencies` in
  `glade.yml`. If your project is the package itself, set `"namespace": "pkg"` in
  `sfdx-project.json`.
  With `project.externalNamespaces` alone the code compiles, but a test that reads
  the label fails.
- **Classes saved before API 50** do not get the new errors where Salesforce's own
  answer at such a version is not known. Some errors do apply at every version,
  for example those for private members and copies of lists. Corrected values and
  orders also apply at every version: Ids and their 15-character text in
  collections, the order and number of trigger runs, hidden records in
  `System.runAs`, access to `Asset` and `Contract`, and the queries of Flows.

A check or a test that passed before can fail now. Salesforce refuses the same
code or the same save.

Code that no longer compiles:

- **Class members without an access modifier are private.** With `Integer total;`
  in `Cart`, `cart.total` fails in another class with
  `Variable is not visible: Cart.total`. The same goes for methods. Add `public`.
- **Private setters are private.** With
  `public static Integer count { get; private set; }`, `Cart.count = 2` and
  `Cart.count++` fail in another class. Make the setter public or add a method.
  Two classes both saved before API 45 can still set a static property.
- **Static members need the class name.** `cart.TITLE` and `cart.reset()` fail
  when they are static. Write `Cart.TITLE` and `Cart.reset()`.
- **Lists, sets and maps need matching types.** These fail:
  `new List<Id>(names)` with a list of strings, `for (Account a : records)` over a
  `List<SObject>`, `==` between a `Set<Id>` and a `Set<String>`, `rows[null]`,
  and `names.deepClone()` on a list of strings. Copy the elements in a loop, cast
  each record, or use `clone()`.
- **Some code without effect or meaning fails.** Examples are the statement
  `total + 1;`, a `void` method in a sum, an unknown annotation on a method in a
  trigger, and a batch class with one `execute` for `List<Account>` and one for
  `List<Contact>`. Remove them, or keep one `execute`.

Tests that can fail:

- **An Id is not equal to its 15-character text in a collection.**
  `new Map<String, Integer>{ shortId => 1 }.containsKey(record.Id)` is false now,
  and so are `indexOf` in a `List<String>` and `contains` in a `Set<Object>`.
  `StandardController.getId()` and `System.schedule()` return such short texts.
  Use `Id.valueOf(shortId)`, or a `Map<Id, ...>`.
- **Wrong text and wrong casts throw.** `get('none')` on a `Map<Id, ...>` throws a
  `StringException`. `(List<Boolean>) JSON.deserializeUntyped('[true]')` throws a
  `TypeException`, as do casts to lists of `Long`, `Decimal` or `Double`. Use
  `JSON.deserialize('[true]', List<Boolean>.class)`.
- **Queries raise more errors.** These fail: `FROM User FOR UPDATE`,
  `CreatedDate > '2020-01-01'` with quotes, `toLabel(Name) n`,
  `(SELECT Id FROM Contacts) FROM User`, and `LIMIT :n` with a null `n`.
  Revoked and expired permission set assignments need `ALL ROWS`.
- **`WITH SECURITY_ENFORCED` checks the lookup of a child query.**
  `SELECT Id, (SELECT Id FROM Notes__r) FROM Account WITH SECURITY_ENFORCED` fails
  for a user who cannot read the custom lookup field, also for an administrator.
  Grant read access to the field in a profile or permission set.
- **`System.runAs` hides more records.** In a class `with sharing`,
  `insert new Note__c(Vault__c = vaultId)` fails with
  `INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY` if the user cannot see the
  vault, and so does an update. `WHERE Vault__c IN (SELECT Id FROM Vault__c)` no
  longer finds hidden vaults. Share the record in the test.
- **Custom profiles need a grant for `Asset` and `Contract`.** Without one,
  `Schema.SObjectType.Asset.isAccessible()` is false. Add the object permission to
  the profile or a permission set.
- **Two kinds of parent are refused.** A record that names itself as its parent
  fails with `CIRCULAR_DEPENDENCY`. A parent given by an external Id that two
  records share, as in `Vault__r = new Vault__c(Key__c = 'k')`, fails with
  `DUPLICATE_EXTERNAL_ID`. Make the key unique or set the Id.
- **Triggers see records in another order.** In an update or delete,
  `Trigger.new` and `Trigger.old` are in Id order. Your own list keeps its order.
  If you update, upsert or delete accounts and contacts in one list, each group of
  neighbours of one type runs all its triggers before the next group starts.
- **Triggers run more or less often.** Two Update Records elements that change the
  record of a Flow run its update triggers twice. When an after-save Flow updates
  its own record, `Trigger.old` in that update holds the values just saved. A workflow rule that only
  creates a task no longer runs them again. Correct tests that count trigger runs.
- **Queries of record-triggered Flows count.** `Limits.getQueries()` includes their
  Get Records elements, so a test near the limit can fail. When Apex saves more
  than 200 records, a Flow also sees what it changed for the first 200.
- **A checkbox compared with False finds the unchecked records.** In a filter or
  a decision of a Flow, a workflow rule, a Case assignment rule and a duplicate
  rule, Equal To False found the checked records before, and Not Equal To False
  the unchecked ones. Such Flows and rules acted on the wrong records. Now a
  checkbox that is unchecked, or that was never set, equals False. Only the start
  condition of a Flow with Equal To False was right before. A checkbox of
  a standard object that a caller cannot both create and update, and that Glade
  does not set itself, such as `Opportunity.HasOpenActivity` or
  `WorkOrder.IsClosed`, compares as in 0.5.4.
- **`Case.IsClosed` follows the status.** A case that Apex saves with a closed
  status has `IsClosed` true, also for the closed values of your `CaseStatus`
  value set. Before, it was always false. Conditions of Flows and rules follow the
  status of a case however it was saved, in an existing local database too. The
  same holds for `Task.IsClosed` and for `IsClosed` and `IsWon` of an opportunity.
- **A Flow stops at a value that Glade cannot read**, such as `$Label.Region`.
  A value that Update Records writes, a subflow input and a value for `$Record`
  fail with an error that names the value, and change nothing. Before, the update
  emptied the field. A filter of Get, Update or Delete Records fails with the same
  error when it finds a record only because the value counts as empty, as with
  Not Equal To or Contains. Before, it found every filled record. A filter that
  finds no record that way goes on as in 0.5.4. Put the value into a field of the
  record that starts the Flow. Fields of the running user, such as
  `$User.Department`, are read now where a value is written and in the filters
  of the list below.
- **A filter with Not Equal To on a formula or roll-up summary field can fail.**
  Glade does not calculate these fields for a filter of Get, Update or Delete
  Records. 0.5.4 took a field without a stored value for empty, so Not Equal To
  a value found every such record, and the Flow changed or deleted it. Now the element
  fails with an error that names the field. Filter by the fields that the formula
  uses. A filter that does not find the record through the empty field, as Equal
  To a value, goes on as before.
- **Flow filters follow Salesforce where Glade has a measured answer.** For many
  combinations of field type, operator and value, Get, Update and Delete Records
  now compare as Salesforce does. Examples: Equal To and Not Equal To a text ignore
  upper and lower case, an Id or a lookup field equals an Id of 15 or of 18
  characters, a number or a date compares with a variable by greater and less, and
  an empty variable finds the empty fields with Equal To, also in Delete Records,
  which deleted none of them before. Delete Records with `Id` Not Equal To
  `$Record.Id` keeps the record that started the Flow. The
  combinations are listed in `internal/dml/flow_filter_proven_rows.go`, each with
  the name of its measurement and the Flow API versions it was measured at (50.0,
  62.0 and 68.0). Every other
  combination compares as in 0.5.4, and
  so does a value whose origin in the Flow is not certain, such as a formula or a
  field of a record variable; KNOWN-ISSUES.md says where that differs from
  Salesforce.
- **An update of `$Record` follows its condition** where the list has the
  condition. A condition that is not listed counts as met, as in 0.5.4, which
  always wrote the record. With "or" or a numbered logic the element writes only
  if the list has every condition; 0.5.4 did not run such a Flow.
- If your project has Flows or rules of these kinds, look at the records in your
  local database: earlier releases can have changed or deleted the wrong ones.
- **Email that a Flow logs runs your `EmailMessage` triggers.** If a trigger
  refuses the message, the Flow takes its fault path, or the save fails.
- **A parent that can be of several types says `Name`.**
  `task.getSObject('What').getSObjectType()` is `Name.SObjectType` now, no longer
  the type of the record. The same goes for `Who`, and for the `Owner` of a case,
  a lead or a custom object. Use `task.WhatId.getSObjectType()`. Other parents,
  such as an account's owner, and classes saved before API 50 keep the type of
  the record.
- **Two calls report bad input.** `Messaging.sendEmail` to the Id of a
  record that does not exist returns `INVALID_ID_FIELD`. `JSON.deserialize` of a
  case whose `Owner` has an unknown type throws a `JSONException`.
- **Lightning templates refuse an object shorthand** at API 66 and later. `{{a}}`
  fails with `LWC1002`. Write `{({a: a})}`.
- **A REST describe gives field types in lower case,** such as `string`, as
  Salesforce does. Change a client that compares `STRING`.

### Fixed

- **Resetting the playground no longer deletes a database that is in use.**
  `glade playground --reset-on-start` stops when another Glade session has the
  database open.
- **Files and long texts keep their content.** Binary files survive saving,
  export and import. `glade db ui` keeps line breaks and null bytes, and asks you
  to reload an old page before you save or delete. Import a file again if an
  earlier release damaged it.
- **New records no longer take the Id of an imported record.** This covers
  deleted records, users, roles and approvals too.
- **Edits on a page survive a restart.** With a local database, this covers
  records saved by a Visualforce page or Lightning Data Service. If the save
  fails, you see an error and the old record stays.
- **A failed call leaves nothing behind.** If a Visualforce action or remoting
  call throws, its records, email and jobs are undone. If a trigger refuses or
  throws in `Database.upsert(record, false)`, you get a failed result, and what
  the trigger saved is undone.
- **Roll-up summaries over several levels are right.** When a workflow rule
  changed the summed field, the top record kept a wrong total. A deleted parent now
  keeps its totals in a query with `ALL ROWS`; it showed 0.
- **Apex reads and writes the right variable.** This covers fields that a subclass
  hides, static fields with the name of a type, and
  `rows[0].Parent.Name += next()` when `next()` sets another parent.
  `equals(Card other)` alone no longer makes two objects equal in a set; write
  `equals(Object other)`.
- **Time zones, feed posts and searches.** `TimeZone.getTimeZone('America/Sao_Paulo')`
  no longer means GMT. Deleting a record deletes its feed posts, and undeleting
  brings them back. Outside tests, a search no longer finds deleted records.
  In user mode, a search no longer returns fields that the user may not read.

### Speed

- **Saves with roll-up summaries are much faster**, most of all when many child
  records share a parent. Our times for insert, update and delete, 0.5.4 and then
  0.5.5: 200 records 36, 81 and 61 ms, now 18, 31 and 27 ms; 2,000 records 1.8, 5.4
  and 3.7 s, now 0.13, 0.27 and 0.21 s; 9,800 records 48, 157 and 102 s, now 0.67,
  1.4 and 1.1 s. A mixed list of 8,000 records went from 76 to 3.8 s.
- Saves without roll-ups take up to 8 % longer.

### New

- **A running server sees what other commands save.** After `glade exec` or
  `glade db seed` writes to the same database, `glade server`, `glade db ui` and
  `glade dev lwc --db` show it with the next request. Before, they had to be
  restarted.
- **Delayed jobs run.** `glade server --db` and `glade dev lwc --db` run delayed
  Queueables, scheduled batches and Apex schedules when they are due, also after a
  restart. `--no-jobs` leaves them waiting. Jobs that a Visualforce page submits
  run too.
- **Triggers can declare classes, interfaces, enums and properties.**
- **The local server follows profiles and permission sets.** A signed-in user who
  is not an administrator reads and changes only what your project grants.
- **Owner sharing rules cover private accounts, cases, opportunities, leads and
  contacts** in `System.runAs`.
- **The local server takes more requests.** You can deploy Apex classes, triggers
  and static resources through the Metadata REST API, with all four test levels.
  REST search works at `v60.0` and from `v65.0`, and REST queries from `v50.0`.

### Known issues

The [known issues](https://github.com/glade-sh/glade/blob/main/docs/KNOWN-ISSUES.md)
list the limits that remain. Most concern unusual orders of triggers and Flows,
rare sharing setups and services that only Salesforce hosts. Glade has no native
Windows archive or installer.

### Release validation

- 1,554 recorded Salesforce checks ran at each API version from 50.0 to 68.0.
  None is open, and none that matched before differs now.
- The Apex tests of 9 private projects were compared with v0.5.4. No test that
  passed fails now, and no message changed.
- The tests of 103 public projects show no new failure.

<a name="v054"></a>

## v0.5.4 - 2026-12-26

Glade 0.5.4 treats parent records, roll-up summary fields and new record Ids like
Salesforce, and fixes a compound assignment that changed the wrong list element.

### Behavior changes / upgrading

- Stop local servers and test daemons before upgrading, then upgrade the CLI
  and test daemon together. The first run rebuilds the derived caches: the
  release uses `sema-v114`, `salesforce-platform-v90` and
  `apextest-runtime-v77`, up from `sema-v113`, `salesforce-platform-v89` and
  `apextest-runtime-v76` in v0.5.3.
- **A trigger reads null for a parent that it did not query.**
  `contact.Account.Name` on a record of `Trigger.new`, `Trigger.old` or their
  maps gave the name of the stored account. It is null now, as in Salesforce, for
  every relationship and also in the classes that the trigger calls. A formula
  field over the parent still has its value.

  A test that passed because of this fails now, as it would in your org. Query
  the parents by the Ids in the lookup field.
- **A record that no query loaded reads null for its parent.** The same goes for
  a record after its insert or update, one made with its Id and the Id of the
  parent, a clone, and one from JSON. A record from a query without the parent
  still throws an `SObjectException`. So does a lookup field that the query left out
  of a parent: `contact.Account.ParentId` after `SELECT Account.Name FROM Contact`.
- **Use `AccountId` to link a new contact to a saved account.** Inserting
  `new Contact(LastName = 'x', Account = acc)` with a saved account used to
  copy its Id. A system-mode insert now leaves `AccountId` empty. A user-mode
  insert rejects the saved account with `INVALID_FIELD`.
- **Insert the parent first when linking by external Id.** For example,
  inserting a contact with `Account = new Account(Ext__c = 'x')` now gives
  `INVALID_FIELD` if there is no matching account and the account comes later
  in the list. Use a unique external Id.
- **`list[index] += value` changes the right element.** An index that changes
  something, as in `counts[i++] += 5` or `rows[next()].Amount__c -= 1`, was
  evaluated twice: Glade took the value of another element and moved `i` by two,
  without an error. The same held for `-=`, `*=` and the other compound
  assignments, for a map key from a call and for a list or record from a call.
  Each part runs once now, so a test can change its result.
- **A child row updates its parent also when the roll-up stays the same.** A new,
  changed, moved, deleted or undeleted child row updates the parent when it counts
  for one of its roll-up summary fields, as in your org: a row that adds 0 to a
  SUM, two changes that add up to nothing, one of two rows with the same MAX, or
  any row that comes out of the recycle bin. The triggers, validation rules and
  record-triggered flows of the parent run then, and a parent that already breaks
  one of its rules refuses the row. Tests that count trigger runs, or save such
  rows, can change their result. When another roll-up filters out that parent,
  the change does not run the grandparent’s triggers.
- **A child row that would update its parent cannot be saved in the parent's own
  before update trigger.** It fails with `SELF_REFERENCE_FROM_TRIGGER`, as in your
  org. Save it in the after update trigger.
- **New records get their Ids when the insert or upsert finishes.** An after
  trigger sees the Ids in `Trigger.new`. If it reads your original list, even
  records in earlier batches still have no new Id. A failed save leaves no
  new Ids on your records. A partial save gives Ids only to the rows it saves.
- **Rows from one query share the same parent record.** Changing a parent through
  one row also changes what you read through another row with that parent
  on the same relationship path, including queries with `TYPEOF`.
- **An insert can run the same trigger twice.** If you insert an account,
  an unrelated contact and another account in one list, the first account's
  triggers finish before the contact's start. The account triggers run again
  for the second account.
- **When Apex starts a Flow directly, updates and deletes by criteria run
  Apex triggers**, even when the filter specifies a record Id. Each batch of up
  to 200 matches counts as one DML statement. In user mode, only records the
  user can see reach the triggers or change. This does not apply to subflows.
  A descending record loop now visits the last record first.
- **A batch of `System.scheduleBatch` inside `System.runAs` runs as that user** in
  tests, from API 59.0. Below that it runs as the user who runs the tests. `glade
  test` always used the latter, so a batch could see private records that it does
  not see in your org. The user of a job no longer changes when the test assigns
  another `Id` to the `User` variable, and `CronTrigger.CreatedById` has a value.
- At APIs 50 through 66, a nested `System.runAs` sees updated field permissions
  for any profile. Returning to the outer block restores the field access it
  saw for that object, even when a helper uses a different API version.
- **Some casts from Object now throw `System.TypeException`.** For example,
  if an Object holds a `Set<Id>`, the cast to `Set<Object>` fails and
  `instanceof Set<Object>` returns false. The same applies to a
  `Map<Id, String>` cast to `Map<Object, String>`.
- **A list of Accounts rejects a Contact written through a `List<SObject>`.**
  With `List<SObject> rows = accounts;`, both `rows[0] = new Contact();`
  and `rows.set(0, new Contact());` raise a collection store exception.
  A `Map<Id, Account>` held as a `Map<Id, SObject>` also rejects a Contact
  supplied through `putAll`.
- **Casting a list held in an Object to a record throws a TypeException.**
  A direct query or child field such as `a.Contacts` can still supply one record.
  You can change the list you read from a child field, but cannot replace the field.
  After an insert, `getSObjects` returns null for children you did not query.
- **List sorting can detect changes made during comparisons.** If `compareTo`
  or a `Comparator` clears a list of more than six items, the sort can now end
  with an uncatchable `System.UnexpectedException`.
- `getSObjects('Contacts')` returns null for a record made in Apex, also after its
  insert. It returned an empty list after a save. `account.Contacts` stays an empty
  list for every record whose query did not ask for the contacts.

### Fixed

- **You can walk a chain of parents even when it ends early.** Selecting
  `Parent.Parent.Name` also lets you read `ParentId` at each step. The last
  lookup is null when there is no next parent. Custom lookups work the same way.
- When you delete a parent, optional lookups you can set between child
  records deleted with it clear. Undeleting the parent restores those links.
  This includes `ReportsToId` between contacts on the same account.
- **A record without children counts as 0 in a roll-up over its own roll-up.** Its
  empty SUM or COUNT was left out of a MIN or MAX one level higher.
- **A MIN or MAX over a formula leaves blank results out** when the formula treats
  blank fields as blank. They counted as 0.
- **The playground no longer removes records of another process.** When another
  process has written to its database, it refuses the next save and asks you to
  restart it.
- **A saved playground run always runs.** Running the same code twice with saving
  on showed the first result again and saved nothing the second time.
- **`glade dev lwc --db` leaves no hidden folder in the project.** It left a
  `.glade-apex-` folder when the database held a class saved through the Tooling
  API.
- **Apex describe properties and getters return the same list.** Changes to
  child relationships, record types and picklist values stay on that result,
  even when you sort the list.
  Later describes of the same field see changes to its reference targets
  within the test or request.
- **Flow interviews distinguish an omitted input from a null list.** An
  input with the wrong capitalization stays unset. You can assign a collection
  of Apex objects to an output, count it and loop over it. If the loop edits a
  field, the object returned to Apex still has the original value.
- **Inherited methods keep their class references.** A subclass field or
  property with the same name as a class no longer intercepts a call to its
  static method or a read or write of its static field.
- **A method of a trigger keeps the variable of the trigger** when a block, a loop
  or a `catch` declares the same name with other capitals. With `String token` in
  the trigger and `String Token` in an `if`, the method could read either one.
- A list that holds itself no longer ends the whole run when you compare it with
  another one or bind it in a dynamic query. The comparison gives an answer, the
  query a `QueryException`.
- In anonymous Apex, inserting a clone keeps the copied parent available in
  memory. The lookup on the new row comes from the lookup Id on the clone.
- `new Contact(Account = [SELECT Id FROM Account LIMIT 1])` holds the queried
  account. It held a list, and the insert ended the test with an error of Glade.

### Known issues

The [known issues](https://github.com/glade-sh/glade/blob/main/docs/KNOWN-ISSUES.md)
describe these and older limits in full.

- Triggers get the rows of an `update` or `delete` in the order of the list.
  Salesforce sorts them by Id. The triggers of roll-up parents do not always run as
  often as in Salesforce.
- A class, enum, interface or property that is declared in a trigger is refused;
  Salesforce accepts it.
- A flow that another flow starts as a subflow can read and change records that the
  user cannot see, and its updates and deletes by criteria skip Apex triggers.
- An insert of several objects without triggers and roll-ups saves all rows before
  the flows of the first object run.
- `rows[0].Parent.Name += move()` changes the previous parent when `move()` itself
  gives the record another parent.
- A running local server refuses to save after another process has written to its
  database; restart it.
- A pending job that needs a service Glade does not have, such as Reports, can make
  a test fail that passes in Salesforce.

### Release validation

- 1,554 recorded Salesforce checks ran at each API version from 50.0 to 68.0.
  None is open, and none that matched before differs now.
- The Apex tests of 11 private projects were compared with v0.5.3. No test that
  passed fails now.
- Two large public test suites gave the same results as with v0.5.3, and the
  tests of 103 public projects show no new failure.

<a name="v053"></a>

## v0.5.3 - 2026-12-25

Glade 0.5.3 runs Apex tests faster, runs triggers that declare methods of their own,
and treats jobs, sharing and collections in tests more like Salesforce.

### Behavior changes / upgrading

- Stop local servers and test daemons before upgrading, then upgrade the CLI
  and test daemon together. The first run rebuilds the derived caches: the
  release uses `sema-v113`, `salesforce-platform-v89` and
  `apextest-runtime-v76`, up from `sema-v112`, `salesforce-platform-v88` and
  `apextest-runtime-v75` in v0.5.2.
- **Triggers with methods of their own run.** Return values, parameters, overloads,
  recursion and every trigger event work. Before, most of these methods kept the
  trigger from running and failed the run. A trigger that runs now can turn a test
  red, as in your org. Some modifiers and annotations that Salesforce refuses on
  such a method are compile errors now.
- **Jobs of a `System.runAs` block see only what the user may see.** Queries, SOSL,
  `UserRecordAccess` and DML in a Queueable, future, batch or scheduled job follow
  the sharing and the permissions of that user from API 59.0, for jobs that
  `Test.stopTest()` runs and for jobs left to the end of the test. If a test now
  finds fewer records in such a job, share the records with the user, make the user
  the owner, or declare the job `without sharing`. A job declared
  `inherited sharing` runs without sharing in `Test.stopTest()` and with sharing at
  the end of the test. A batch that the block submits with `System.scheduleBatch`
  still runs as the user of the test.
- **External users see fewer records.** In `System.runAs`, a Customer Community,
  Customer Community Plus, Partner Community or guest user saw every record of an
  object that is public inside. Salesforce uses the external sharing model, which
  is Private when the object file has no `externalSharingModel`. Such a user now
  finds the records it owns, records shared with it, its own Account with its
  Contacts, and records that a sharing set opens; a guest user only what it owns.
  To give access in a test, set `externalSharingModel`, insert a share, make the
  user the owner, add a sharing set, or read in a class without sharing.
- **Records shared through groups, roles and owner sharing rules are visible.** A
  user in `System.runAs` sees the records of Private custom objects that Salesforce
  opens through a nested public group, a role or an owner sharing rule, and the
  Accounts that a group, a role or an account team opens. Glade does not follow owner
  sharing rules on Accounts and other standard objects yet. A test can no longer add
  a Customer Community user to a public group or queue, or share a record with one:
  Salesforce answers `FIELD_INTEGRITY_EXCEPTION`. Use a sharing set or a Customer
  Community Plus user.
- A permission set that needs a session no longer counts in a test that inserts a
  `SessionPermSetActivation`.
- **A failed job in a caught `Test.stopTest()` leaves what Salesforce leaves.** Glade
  takes back what a failed future or scheduled job did, and keeps what a failed
  Queueable, finalizer or batch did.
- **`AsyncApexJob` shows what a test sees in Salesforce**: no rows for futures, batch
  workers only with a `QueryLocator`, and no failed state. A test that counts these
  rows or reads `Status = 'Failed'` has to expect what the org shows.
- `Test.stopTest()` delivers platform events after all jobs, and also those
  published before `Test.startTest()`. A flow that a platform event starts has fresh
  static variables.
- `Database.executeBatch`, `System.schedule` and `System.scheduleBatch` no longer
  compile with a type that is not a batch or a schedule. `System.enqueueJob` refuses
  a class that is also `Schedulable` or `Database.Stateful`, and `System.abortJob`
  refuses the `AsyncApexJob` Id of a scheduled job.
- **The static code of a superclass runs at its own first use**, not before that of
  the subclass.
- **Apex saved below API 50.0 runs as 50.0 on every route.** `glade test` already
  did this; `glade exec`, the local server and the debugger now agree with it. A
  class without a version runs at the version of the project. In a test,
  `ApexClass.ApiVersion` and `ApexTrigger.ApiVersion` return the saved number.
- **A few rules follow the saved version of an old class, as in Salesforce.** Below
  44.0, reading a field that was not queried gives `null` after the record was
  changed, instead of an exception. Below 42.0, `getInstance(null)` and
  `getValues(null)` of a list custom setting return its first record. Below 28.0,
  `Type.forName` finds a private inner class. At 25.0 and lower,
  `System.scheduleBatch` is refused in the `finish` method of a batch. Tests in
  such classes can change their result.
- **A static field declared `Object` is passed on as `Object`.** With
  `keep(Object)` and `keep(Child)`, a call `keep(Holder.any)` could reach
  `keep(Child)` after the object had been changed through a `Child` variable. It
  now reaches `keep(Object)`, as in your org.
- **A plain name in a class means the class's own static, also for a write.** When
  a base class or a subclass has an instance field of the same name, `total++` or
  `box.size` in the code of the class used that field of the object. It now uses
  the static, as in your org. Only in front of a method call, as in `box.method()`
  or `box.next.method()`, the name is the instance field of the base class, as
  Salesforce does.
- **A cast no longer converts a collection.** Casting a `Map<Id, Account>` that an
  `Object` holds to `Map<String, Account>`, or a `Set<Id>` to `Set<String>`, ends
  with a `TypeException`, as in your org. For a Map, `instanceof` answers `false` to
  such a type, so that code which asks first takes the right branch. A value that
  does not fit the type a collection was made with is refused too, also through a
  variable of a wider type, in a clone, and by `addAll` and `putAll`. Not every way
  is covered yet: an assignment by index, such as `rows[0] = contact`, and some
  `putAll` calls still store it.
- In a test a `@future` method works on the lists of its caller, as in
  Salesforce. Glade gave it copies.
- `setFileAttachments`, `setEntityAttachments` and `setNextApproverIds` keep a
  copy of the list they get. A call such as `account.Contacts.clear()` leaves a
  queried record as it was.
- **Each read of `account.Contacts` is a new list, as in Salesforce.** A change of
  the list itself no longer reaches the record:

  ```apex
  Account parent = new Account(Name = 'Parent');
  insert parent;
  insert new List<Contact>{
      new Contact(LastName = 'a', AccountId = parent.Id),
      new Contact(LastName = 'b', AccountId = parent.Id)
  };
  parent = [SELECT Id, (SELECT Id, LastName FROM Contacts) FROM Account WHERE Id = :parent.Id];

  parent.Contacts[0] = new Contact(Id = parent.Contacts[0].Id, LastName = 'x');
  update parent.Contacts;    // saves the old name
  System.assertEquals(0, [SELECT COUNT() FROM Contact WHERE LastName = 'x']);

  List<Contact> rows = parent.Contacts;
  rows[0] = new Contact(Id = rows[0].Id, LastName = 'x');
  update rows;               // saves the new one
  System.assertEquals(1, [SELECT COUNT() FROM Contact WHERE LastName = 'x']);

  parent.Contacts.remove(0);
  delete parent.Contacts;    // deletes both
  System.assertEquals(0, [SELECT COUNT() FROM Contact WHERE AccountId = :parent.Id]);
  ```

  Glade changed the record, so code like the first and the last part worked here
  and not in your org. Keep the list in a variable, change that, and save it. A
  field of a row, `account.Contacts[0].LastName = 'x'`, still changes everywhere.
  The same holds for `getSObjects`, clones, records from JSON and records in a
  list or map.

### Speed

- **Apex in tests runs faster.** `glade test` works out once what the names, types
  and operators of a method mean, and keeps that for all tests of a run. Lists, sets
  and maps need less memory and are no longer copied where they are handed on. On
  the same GitHub runner with two CPUs, the tests of four large public projects took
  94 seconds instead of 239 with v0.5.2, 308 instead of 451, 52 instead of 69, and
  21 instead of 24, with the same result for every test. The peak memory differed by
  up to 9%, in both directions. How much sooner a run ends depends on how much of it
  is Apex. Runs with coverage, a debugger or a trace, trigger bodies and anonymous
  Apex do not gain from the first part.

### Fixed

- **`glade test` names what it did not run.** The report lists every flow, workflow
  rule, class and trigger that Glade itself cannot run, or cannot run completely,
  with the reason, and JSON has them under `notRun`. They do not fail the run. For
  the triggers and flows of a package that is loaded from an artifact, build the
  artifact again.
- **Every holder of a list, set or map shows each change.** When a called method
  changed a collection through a static variable, a field of the caller's object
  could keep the old content.
- **A write through an object that names itself stays.** After `kept.link = kept;
  kept.link.link = fresh;` the field `kept.link` still was `kept`. It is `fresh`
  now, as in your org, also when the ring goes through several objects.
- **A write to a deep clone no longer reaches the original.** When records name each
  other, such as two accounts that are each other's `Parent`, a write to
  `copy.Parent.Parent` after `clone(false, true)`, `deepClone()` or
  `Security.stripInaccessible` changed the record that was copied and removed its
  other fields. Now the records of a deep clone name each other as the originals do,
  as in Salesforce. A list or map that holds itself no longer ends the run.
- **`clone(true, true)` shares the child records with the original.** The clone has
  parents of its own, and its own list of the same rows, for example in
  `account.Contacts`. A write to a row through the clone changes the row of the
  original, as in Salesforce. Glade copied the rows.
- **A write through an empty parent throws an exception that Apex can catch.**
  `account.Parent.Name = 'x'` on a record without a parent ended the test with
  "unknown field Parent". Now it is a `NullPointerException`, or the
  `SObjectException` of a parent that the query did not ask for, as in your org.
- **A local variable of a `catch` or `finally` body ends with the body.** When it
  has the name of a static variable or a field, the code after the body reads and
  writes the static variable or the field again. Glade went on with the local.

### Known issues

The [known issues](https://github.com/glade-sh/glade/blob/main/docs/KNOWN-ISSUES.md)
describe these and older limits in full.

- A record whose lookup is set can show the parent record without a query.
  Salesforce gives `null`, or an exception for a queried record.
- Triggers get the rows of an `update` or `delete` in the order of the list.
  Salesforce sorts them by Id. The triggers of roll-up parents do not always run as
  often as in Salesforce.
- A class, enum, interface or property that is declared in a trigger is refused;
  Salesforce accepts it.
- A running local server refuses to save after another process has written to its
  database; restart it. The playground removes what another process added to its
  database.
- A pending job that needs a service Glade does not have, such as Reports, can make
  a test fail that passes in Salesforce.
- After a save that Salesforce refuses, records in memory can keep an Id that does
  not exist.

### Release validation

- 1,554 recorded Salesforce checks ran at each API version from 50.0 to 68.0.
  None is open, and none that matched before differs now.
- The Apex tests of 11 private projects were compared with v0.5.1. No test that
  passed fails now, and 96 more pass.
- Eight large public test suites gave the same results as with v0.5.1, and the
  tests of 103 public projects show no new failure.

<a name="v052"></a>

## v0.5.2 - 2026-12-25

Glade 0.5.2 runs tests faster and picks the same method as Salesforce when several
have the same name.

### Behavior changes / upgrading

- Stop local servers and test daemons before upgrading, then upgrade the CLI
  and test daemon together. The first run rebuilds the derived caches: the
  release uses `sema-v112`, `salesforce-platform-v88` and
  `apextest-runtime-v75`, up from `sema-v111`, `salesforce-platform-v87` and
  `apextest-runtime-v74` in v0.5.1.
- **The declared types of the arguments choose the method**, as in Salesforce,
  not the values. An `Object` variable that holds a String runs the method for
  `Object`, also when it is a field, a static or a property; a list declared as
  `List<SObject>` runs the method for `List<SObject>` whatever it holds. Own and
  inherited instance methods are compared together and the closest one runs, so
  an override for `Object` no longer hides a method for `String` in the base
  class. A static method comes from the nearest class that has one that fits.
  Tests that relied on the other method change their result.
- **A name in an inner class means the static of the outer class** when the
  inner class itself has no field of that name. A field of the same name in a
  subclass, or one inherited from another class, no longer takes its place. Only
  directly in front of a method call, as in `box.get()`, an inherited field still
  comes first, as in Salesforce.
- **`glade check` and `glade test` refuse calls that do not compile in
  Salesforce**: the closest method is private or protected in another class, two
  methods of a class and its base class are equally close, `null` stands for two
  different collection types, or an inner class calls an instance method of its
  outer class.
- They also refuse collections that Salesforce does not convert without a cast:
  a `Set` with another element type, a `Map` with another key type and a `Map`
  of `SObject` values for one of a record type, for example `Set<Id>` for
  `Set<String>` or `Map<Id, Account>` for `Map<String, Account>`. A `List` may
  still have a compatible element type, but `List<Object>` is no `List<String>`.
- **`finally` runs when the `catch` body fails.** When a method call, a DML
  statement or a system exception such as a division by zero ended the `catch`
  body, Glade left out the `finally` block. Only a `throw` statement written in
  the `catch` body reached it. The block now runs, and then the exception goes on
  with its own message, line and stack trace. An exception, `return`, `break` or
  `continue` in the `finally` block replaces it. Clean-up code in `finally` that
  a test did not reach before can change that test's result.
- **A field of a null record behind a static property throws.** When the getter of
  a static property returns a null record, `Setup.owner.Name` now ends in a
  `NullPointerException`, as in your org, also in the bind of a query. Glade gave
  `null`. A null record that is a member of an object still reads as `null`.
- **A failed assertion in the bind of a query ends the test.** A failed
  assertion, or a limit, in a getter or method that a SOQL bind calls became a
  `QueryException` that the test could catch.
- **A getter that throws runs once.** In a call such as `Config.current.load()`
  Glade read the property `current` again when its getter, or a constructor that
  it calls, threw an exception. The `catch` block got the second exception, or
  none at all if the second try worked. The same holds for a property that
  returns `null` in the middle of a path, and for a property or method call in a
  bind of SOQL and SOSL.

### Speed

- Large test suites run faster, with the same results. On a GitHub runner with two
  processors, four of them take 36 to 62% less time than with v0.5.1. Eleven suites
  need 26 to 65% fewer processor instructions.
- Queries, saves and field reads work out once per object what a name means, and
  once per query what it says about its rows.
- Names of classes, methods and variables are looked up once per place in the
  code, and the code behind a built-in method is found once.
- The heap estimate is worked out only where a test can read it or can reach the
  limit.
- The description of a field is built once for all tests of a run that see the
  same schema and rights.
- `glade test` parses each class once when it loads a project.
- A failed test run prints its org setup hint sooner in a large project. With
  `--json` it writes its report before it searches the project for the hint.
- `glade check`, and the check `glade test` makes before the first test, need
  less CPU time in a large project.
- A run with many workers can need more memory at its peak. One suite needed 3.4
  instead of 2.4 GB with eight tests at a time on a fast machine. With two at a
  time, four suites needed between 14% less and 16% more than before. Use a smaller
  `--parallelism` on a machine with little memory.

### Fixed

- **Records that name each other no longer end the whole test run.** With two
  accounts that are each other's `Parent`, `update` and the comparison of two
  lists of them with `==` stopped v0.5.1 with "fatal error: stack overflow", and
  no test of the run had a result. Both work now.
- `Database.query(...)` as an argument where one method takes `List<SObject>`
  and another a list of records no longer stops the check as ambiguous.
- A save goes on with the records it was given. A trigger that added, removed,
  replaced or reordered records of the list being saved could leave other records
  with a wrong Id. In a save of more than 200 records, or with a refused row, the
  list also lost what the trigger had written to its records, an error that it
  had added to one of them included.
- `insert record;`, where `record` is a property with a getter and a setter, reads
  the property once and no longer calls its setter. The same goes for the other
  DML statements and for a list.
- A returned list shows what `finally` did to it. After
  `try { return rows; } finally { rows.add(last); }` the caller now gets the list
  with the added row. The same holds for a set and a map.
- After `Database.rollback`, the field map of a standard object could lack most
  of its fields. It needed a test class with `@TestSetup` and a single test
  method, which used the object for the first time after the savepoint, through
  an Id and a query. The map is complete again.
- After a delete, a lookup field that pointed to the deleted record is null on every
  record, also on child records that a master-detail cascade deleted with it, and an
  undelete brings the value back, as in Salesforce.
- Deleting a parent record fails with `DELETE_FAILED` when one child record blocks the
  delete of another through a lookup that restricts deletion; Glade allowed that delete
  when it reached the blocking child first.
- A batch class with several `execute` methods runs the one that fits the records of
  the chunk, as in Salesforce: accounts go to `List<Account>`, records of several
  objects to `List<SObject>`. Before, chance decided. When none fits, the chunk runs
  nothing.
- `Flow.Interview` takes an input only under the exact name of the flow's variable
  and ignores another spelling, as Salesforce does.
- A flow element that finds records by its criteria goes through them in the order of
  their Ids, as in Salesforce, also where a sort finds equal values. A Get Records
  element for the first record without a sort returned any matching record.
- A class with the name of a standard object, such as `Order`, is no longer
  confused with the object after another class has read a child relationship of
  `Schema.Order`. Glade could report an error in a correct class that it checked
  later, or miss one.

### The same result in every run

- `Limits.getHeapSize()` gives the same figure when two classes have a static
  field of the same name.
- The Id of a published platform event no longer depends on the tests that ran
  before.
- An entry added to a `Compression.ZipWriter` without a time has the time that
  `Datetime.now()` gives. It had the time of the computer.
- A PDF with an embedded font has the same length in every run.
- With one worker (`--parallelism 1`), a second `glade test` run, which takes the
  project from the disk cache, gives the same field access as the first. It
  refused a custom field of an installed package to four shipped profiles that
  the first run allowed.

### Known issues

The [known issues](https://github.com/glade-sh/glade/blob/main/docs/KNOWN-ISSUES.md)
describe these and older limits in full.

- The local server answers REST describe and query requests at `v50.0` with
  `unsupported API version`.
- Background jobs of a `System.runAs` block, and external users, can see records
  that Salesforce hides.
- `glade test` refuses a trigger if one of its methods returns a value or declares
  a variable with the name of a trigger variable. It lists the trigger under the
  compile errors, runs the tests without it and ends with exit code 1. The v0.5.1
  notes said wrongly that it shows no message.
- A record whose lookup is set can show the parent record without a query.
  Salesforce gives `null`, or an exception for a queried record.
- A pending job that needs a service Glade does not have, such as Reports, can make
  a test fail that passes in Salesforce.
- After a save that Salesforce refuses, records in memory can keep an Id that does
  not exist.

### Release validation

- 1,554 recorded Salesforce checks ran at each API version from 50.0 to 68.0.
  None is open, and none that matched in v0.5.1 differs now.
- The Apex tests of 11 private projects, about 33,800 tests, were compared with
  v0.5.1. No test that passed fails now.
- Eight large public test suites gave the same results as with v0.5.1, and the
  tests of 103 public projects show no new failure.

<a name="v051"></a>

## v0.5.1 - 2026-12-24

### Behavior changes / upgrading

- Stop local servers and test daemons before upgrading, then upgrade the CLI
  and test daemon together. The first run rebuilds the derived caches: the
  release uses `sema-v111`, `salesforce-platform-v87` and
  `apextest-runtime-v74`, up from `sema-v110`, `salesforce-platform-v86` and
  `apextest-runtime-v73` in v0.5.0.
- **Jobs that a test leaves pending now run.** When a test method ends without an
  exception, Glade runs the jobs that are still waiting, as Salesforce does: jobs
  submitted after `Test.startTest()` without `Test.stopTest()`, jobs submitted
  after `Test.stopTest()`, and scheduled Apex in both cases. The same holds for
  `@TestSetup` methods. If such a job throws, fails an assertion or exceeds a
  limit, the test fails with that exception, as in your org.

  The message and the stack trace name the job. Fix the job or the data it needs,
  mock its callouts, or do not submit it in that test. Add `Test.stopTest()` if
  the test wants to check the result.
- **Jobs of a `System.runAs` block run as that user** in tests from API 59.0.
  Give the user the permissions that the job needs. The job does not yet see
  records with that user's sharing, see the known issues.
- **Jobs keep the static variables of the test.** A future, queueable, batch or
  scheduled job in a test reads every static variable as the test left it, and a
  second job sees what the first one changed. Glade reset some of them before each
  job. A static recursion guard or counter now goes on counting in the job. Reset
  it in the test if the job needs a fresh value.
- **A variable hides a type of the same name.** v0.5.0 refused a field that reads
  its own name while it is initialized. Glade now also refuses the other uses in
  classes that Salesforce refuses:

  ```text
  static Object go(Stage stage) { return Stage.OPEN; }
  public Config config = Config.getInstance();
  ```

  In both lines the name after `return` or `=` means the variable, not the type.
  The errors are `Static field cannot be referenced from a non static context`,
  `Static method cannot be referenced from a non static context`, or `Variable
  does not exist`. Rename the variable, for example to `currentStage`.
- **Static fields get their values in the order of their declarations.** A static
  field is `null` until its own declaration has run, also a `final` one. Only a
  `static final String` with a plain text literal has its value from the start. If
  a static initializer calls a method that reads a later field, move that field
  up. Static code that throws runs only once. The fields after the failure stay
  `null`.
- **Classes no longer see the variables of the trigger that calls them.** A static
  variable, field or property of the class with the same name returned the value
  of the trigger's variable. A test that passed only because of this now fails, as
  it does in your org. `Trigger.new`, `Trigger.old` and the other trigger context
  variables stay visible.
- **A parent can refuse its child rows.** When a roll-up summary field changes and
  the parent cannot take the new total, Glade now refuses the child rows with the
  parent's error, as Salesforce does. That holds
  for insert, update, delete, undelete and upsert of the child. This covers validation rules of the parent,
  errors and exceptions of its before and after update triggers, and custom errors
  and failures of its record-triggered flows, one or more levels up. Apex can
  catch the `DmlException`. A rule that has nothing to do with the total also
  refuses the rows if the parent already violated it.

  A test that passed because Glade saved such rows can now fail. Correct the test
  data that breaks the rule, or set the custom permission or custom setting that
  bypasses it. Before-save flows of the parent, and flows that run only when it
  is updated, now also run when only a roll-up changed.
- **Parent triggers see other roll-up values.** In a parent's before update
  trigger, a query reads the old total. `Trigger.new`, and queries from the after
  update trigger on, have the new one. Parents come in the order of their Ids.
  `Trigger.old` and `Trigger.new` are also right for a second parent, for a parent
  of the parent, and for DML inside a trigger. Update tests that count the runs of
  a parent's trigger or compare its old and new totals.
- **Upsert.** The order of v0.5.0, first all triggers for the new rows and then all
  triggers for the stored rows, now also holds for partial upserts (`allOrNone` set
  to `false`), upserts inside a trigger and upserts that match by a field that is
  not unique. Triggers get the stored rows in the order of their Ids. After a
  refused row in a partial upsert, the triggers run again for the other rows, at
  most twice more.
- **Savepoints in triggers.** A trigger can no longer roll back to a savepoint that
  was set before it started. This now holds for insert, update, delete and undelete
  as well as upsert. Set the savepoint in the trigger that rolls back to it.
- **`Test.loadData` runs the triggers once.** A before and an after trigger now run
  once for all records of the file, not once for each 200. Code that counts trigger
  runs or the jobs that a trigger submits gives other figures.
- **Access in requests to the local server.** Apex REST, Visualforce pages and
  anonymous Apex now refuse objects and fields that no profile or permission set
  grants, as Apex tests do. This also holds for the jobs that an Apex REST request submits and
  for the future methods of a page. It affects users with a Salesforce or Salesforce
  Platform license, except the System Administrator, in projects without a
  namespace. Give those users a permission set. A set that requires activation
  counts after its session is activated, but not in a job.
- Other causes of a check or test that passed before:
  - **Platform events.** In a project with a namespace, users in tests now need a
    grant for a platform event, as in other projects. At API 67.0 and 68.0,
    `EventBus.publish` inside `System.runAs` without a grant returns a failed
    `SaveResult`, also for custom profiles and for the Contract Manager, Marketing
    User and Solution Manager profiles.
  - **`WITH SECURITY_ENFORCED`.** At APIs 50.0–66.0, child queries that select
    certain polymorphic relationships are refused, such as `Who` and `What` of
    tasks and events or `Parent` of notes and attachments. Leave out the field or
    the clause.
  - **`JSONGenerator`.** `writeObject` and `writeObjectField` throw a
    `System.JSONException` for a built-in exception. Write its message and type
    name instead.
  - **One field of a query.** `[SELECT Name FROM Account]?.Name` throws a
    `System.QueryException` when the query returns more than one row. Add
    `LIMIT 1`.
  - **Asynchronous limits.** More than one scope in a batch that another batch's
    `finish` method or a scheduled job starts fails the test. So does submitting
    more than 400 queueables and batch calls in one test. A callout from scheduled
    Apex fails too.

### Tests and jobs

- Pending jobs run in Salesforce's order: futures, then queueables and batches as
  they were submitted, then scheduled jobs. Each job has its own limits.
- Jobs that a job submits run too where Salesforce runs them, for example a
  scheduled job from a batch or a queueable from a finalizer.
- A job that a platform event trigger submits runs as the Automated Process user
  from API 59.0.
- A method declared in a trigger can assign the trigger's variables and read
  fields through them, such as `first.Name`. This ended with `unknown variable`.

### Roll-ups, upserts and DML

- Glade no longer stops with the internal error `slice bounds out of range` when a
  before update trigger rolls back to a savepoint that was set before the records
  were upserted.
- Two rows with the same key in one upsert are both refused with `Duplicate
  external id specified`, also when the field is not unique. In a partial upsert
  the other rows are saved.
- If an upserted row conflicts with stored rows on two unique fields, the error
  always names the same field. It could change from run to run.
- A rollback to a savepoint or a caught error inside a trigger gives the roll-up
  its earlier value back.
- An undelete of a parent shows the right old and new totals to its triggers.

### Queries, records and JSON

- From API 63.0, code that names the email template view
  `OutboundEngagementTmplView` compiles, and inline queries on it return the stock
  templates of a Developer org with their fields.
- `UserRecordAccess` for a record of a custom object whose sharing is controlled by
  its parent follows the access to its masters: `Delete` when the user can edit
  them, or read them where the relationship needs no more. Glade reported `Read`,
  also in the order of a query sorted by `MaxAccessLevel`.
- Queries return the details of private masters that the user can read through a
  master of the detail's master, through two masters, or with View All on the
  master. Glade left those records out. Shares with a public group, records owned
  by a queue, and sharing sets of the project count for the access to a master.
- Tasks and events in a child query of `Account` have the `WhatId` that the query
  did not select, as in Salesforce. JSON named it `AccountId`.
- A `WITH SECURITY_ENFORCED` query can sort by `RecordAction.Record.Name` and by
  `SetupEntityAccess.SetupEntity.Name`.
- In classes below API 63.0, `JSON.serialize` writes an
  `IllegalArgumentException` or `UnsupportedOperationException` as `{}`. Glade
  refused them.

### Improvements

- glade.sh is redesigned around three steps and one page per job, and every old
  address redirects. Its sample, `case-status`, now has a test, a Lightning web
  component and a Visualforce page.

### Known issues

The [known issues](https://github.com/glade-sh/glade/blob/main/docs/KNOWN-ISSUES.md)
describe these and older limits in full.

- The local server answers REST describe and query requests at `v50.0` with
  `unsupported API version`.
- External users, such as Customer Community users, can see records that Salesforce
  hides if the object has no external sharing model in the project.
- `glade test` skips a trigger without a message if one of its methods returns a
  value or declares a variable with the name of a trigger variable.
- A pending job that needs a service Glade does not have, such as Reports, can make
  a test fail that passes in Salesforce.
- Some roll-up cases still run a parent's triggers a different number of times, for
  example when a parent with two kinds of children is deleted.
- Glade runs the static code of a superclass before that of the subclass.
  Salesforce runs it later.

### Release validation

- 1,554 recorded Salesforce checks ran at each API version from 50.0 to 68.0.
  None is open, and none that matched in v0.5.0 differs now.
- The Apex tests of 11 private projects, about 33,800 tests, were compared. No
  test that passed in v0.5.0 fails now. `glade check` gives the same findings on
  24 projects.
- 8 public test suites with 8,107 tests lost no test against v0.5.0, and the
  tests of 103 public projects show no new failure.

<a name="v050"></a>

## v0.5.0 - 2026-12-23

### Behavior changes / upgrading

- Stop local servers and test daemons before upgrading, then upgrade the CLI
  and test daemon together. The first run rebuilds the derived caches: the
  release uses `sema-v110`, `salesforce-platform-v86` and
  `apextest-runtime-v73`, up from `sema-v109`, `salesforce-platform-v85` and
  `apextest-runtime-v72` in v0.4.4.
- **A field with the name of its own type can be a compile error.** This code
  compiled in v0.4.3 and is now refused with `Illegal forward reference: stage`,
  as Salesforce refuses it at every API version tested from 50.0 to 68.0:

  ```text
  public Stage stage = Stage.OPEN;
  String config = Config.NAME;
  ```

  The initializer reads the field itself, not the type. Rename the field, for
  example to `currentStage`. If the type is inside another class, or
  is a system type, you can write the outer name instead, as in `Holder.Kind.A`
  or `System.LoggingLevel.INFO`. A static field with the name of an enum in its
  own class must be renamed.
- **Custom fields need a grant in tests.** This change can affect many projects.
  Tests now see custom fields as a newly deployed org does. A field that no
  profile or assigned permission set grants is not accessible, createable or
  updateable, also for the System Administrator. Code that checks
  `isCreateable()` can now skip such a field, and a validation rule or an
  assertion that passed in v0.4.3 can fail. Required and master-detail fields
  need no grant. DML in system mode can still save the field. Plain DML in a class
  at API 67.0 or later runs in user mode and fails. If the administrators of your
  org get access through a permission set, name it in `glade.yml`:

  ```yaml
  test:
    permissionSets: [Your_Admin_Permission_Set]
  ```

  `permissionSetGroups: [Your_Group]` does the same for a permission set group.
  If your CI or your org scripts assign permission sets before they run the Apex
  tests, list all of them here. A set that the tests assign themselves does not
  belong in the list: a second assignment now fails with `DUPLICATE_VALUE`.
  You can also grant the field in `profiles/Admin.profile-meta.xml`. The
  `glade.yml` setting works for `glade test` only. `glade exec` and the local
  server need the grant in the profile. See
  [test user permissions](https://github.com/glade-sh/glade/blob/main/docs/CONFIG.md#test-user-permissions).
- **The field check also applies outside `System.runAs`.** For a custom field on a
  standard object, such as `Account.Region__c`, a describe in a test now answers
  the same before, inside and after `System.runAs`: false without a grant.
  v0.4.3 could answer true. A permission set that the test
  itself assigns to the running user counts only inside `System.runAs`. This
  also holds for projects with a namespace. There, only access to platform events
  is judged as in v0.4.3.
- **Campaigns need the Marketing User flag.** Inside `System.runAs`, a user
  without `UserPermissionsMarketingUser = true` sees no create, edit or delete
  access to `Campaign` in describe results and in user-mode DML, whatever the
  profile and the permission sets allow. v0.4.3 asked for the flag only to create
  one. Plain DML in a class at API 66.0 or earlier still works, as before. The
  user that runs the tests has the flag. A user that a test inserts does not, so
  set the field on that user.
- Glade is closer to Salesforce, so a check or test that passed before can now
  fail. The exit codes keep their meaning: 1 for a compile or project error, 100
  for a failed test. These rules come from recorded answers of Salesforce orgs.
  The most likely causes are:
  - **Access in tests.** Under `System.runAs`, a user whose profile and
    permission sets grant no access to an object or field now sees none, in
    describe results, user-mode queries, user-mode DML and
    `Security.stripInaccessible`. Give that user a permission set.
  - **User-mode queries.** `USER_MODE` queries at APIs 50.0–61.0 check the
    fields of every query shape. Some shapes returned data that Salesforce
    refuses. Custom metadata records and Knowledge articles are hidden from a
    user without access to them.
  - **Permission sets.** A permission set or group that requires activation
    grants nothing until its session is activated. A `PermissionSet` name that
    is not a valid API name is rejected.
  - **Second assignment.** Assigning the same permission set or group to a user
    twice now fails with `DUPLICATE_VALUE`. Query `PermissionSetAssignment`
    first if a setup method can run into an existing assignment.
  - **Related records.** Inserts check related records as Salesforce does. Work
    orders need an active service territory, a parent line must belong to the
    same work order, and an order takes its account from its contract.
  - **Upsert.** When one `upsert` list holds new and stored rows, all triggers
    for the new rows run first, before and after, and then all triggers for the
    stored rows, for each 200 records. Glade ran the before triggers of both
    groups, saved, and then ran the after triggers of both. A test that counts
    trigger runs or depends on their order can change. This covers all-or-none
    upserts outside triggers that match by `Id` or a unique field. The known
    issues below name the rest. As in Salesforce, a trigger of such an upsert
    cannot roll back to a savepoint set before it.
  - **File names and Flow versions.** `glade check` and `glade test` reject a
    class file whose name differs from its class, also in upper and lower case,
    and a Flow whose `apiVersion` is not a whole number from 49.0 to 68.0.
  - **Metadata.** `glade check` reports components that Salesforce would refuse to
    deploy, such as a lookup to an object that does not exist or a wrong value in
    a field definition. Their codes are `GLADEPROJECT008` to `GLADEPROJECT014`.
    `glade test` does not fail for them.
  - **Compile rules.** Glade rejects annotations on property accessors, invalid
    `@AuraEnabled` properties and types in a namespace that does not exist. A
    second write to a `final` field, local or parameter compiles where
    Salesforce compiles it and then fails the test with an uncatchable
    `System.FinalException`.
- The number of errors can rise when a type or a package is missing. `glade
  check` now reports every use of the missing type and of variables declared
  with it, as a Salesforce deployment does. Earlier versions reported the type
  once. A project with packages that are not loaded can show two or three times
  as many errors, while the same tests run and pass. Load the missing packages,
  or compare the first error of each class instead of the count.
- When no dependency is loaded and a class or object without a namespace prefix
  is missing, `glade test` now leaves out every class that uses it, because
  Salesforce would refuse them. Before, it could leave out only one of them. Tests that
  need such a class are reported as compile errors.
- In a project without a namespace and without declared packages, whose scratch
  definition holds only an org name and the Developer edition, `glade check` now
  exits with 1 for an object of an unknown namespace, such as `acme__Obj__c`. If
  the target org has that package, declare its namespace in `glade.yml`:

  ```yaml
  project:
    externalNamespaces: [acme]
  ```

  Glade then accepts the types and objects of that package without checking them.
  A call of a static method of the package is still an error. To solve that, load
  the package as source or as an artifact through `managedPackageDependencies`.

- Error texts changed. `glade check` and test reports show the Salesforce
  message and position in many more cases, for example for a call of a method
  that does not exist. A script that searches for the old text must use the
  diagnostic code instead.
- **Exit codes in scripts and CI.** A project that passed can now exit with 1.
  `glade check` and `glade test` do so for a class file with the wrong name
  (`GLADESEMA_FILE_NAME`) and for a Flow with an `apiVersion` outside 49.0 to 68.0
  (`GLADEFLOWVERSION001`). Only `glade check` does so for the metadata errors
  above. Fix the reported file.
- In `glade check --json`, an error that Salesforce reports without a position
  has no `line` and `column`, such as a class file with the wrong name. Its
  `range` is still there. Errors about metadata components can have a new
  `component` field.
- Heap and CPU figures changed. `Limits.getHeapSize()` now uses Salesforce's
  sizes for records, describe results and Ids, and also counts waiting operands
  and calling methods. Large lists of records cost far less: 10,000 accounts read
  0.77 MB in one measurement, and 6.1 MB before. A describe result that a
  variable holds costs about 45 bytes and its name, not the 5,400 bytes of its
  field table. `Limits.getCpuTime()` rises by 1 ms for each DML statement that
  has rows. Update tests that compare exact figures, or compare the growth
  between two readings.
- The order of rows changed where a query does not fix it. `Profile` queries
  without `ORDER BY`, `UserRecordAccess` queries, and rows with the same text in
  the only `ORDER BY` key now come back in the order captured from Salesforce.
  With `LIMIT` or `OFFSET`, a query can therefore return other rows. Add a unique
  field such as `Id` to `ORDER BY` if a test depends on the order.
- Key prefixes of custom objects changed. The first custom object now gets `a00`,
  the next `a01` and so on, as in a new Salesforce org. v0.4.3 could give other
  prefixes, such as `aWz`. Update tests that contain a fixed prefix or Id, or that
  sort records of several objects by `Id`. Use `getKeyPrefix()` instead. A stored
  local database keeps its prefixes.
- `User.IsPortalEnabled`, `User.PortalRole` and `UserRole.PortalRole` do not exist
  when your scratch definition describes a Developer org without networks, for
  example a plain one or one with only `"features": ["Communities"]`. Salesforce
  does not have them there either. If your orgs use Experience Cloud sites, say so
  in the definition: `"settings": {"communitiesSettings": {"enableNetworksEnabled": true}}`.
- `GROUP BY` inside a semi-join is a compile error, as in Salesforce.
- Business hours are read-only for Apex, also for administrators, as in
  Salesforce. A direct write such as `update hours;` on a `BusinessHours` record
  no longer compiles, and a write through an `SObject` variable or an Id fails.
  Reading them and `BusinessHours.isWithin`, `add` and `diff` work as before.
- The local server answers more like Salesforce:
  - REST describes name the picklist types `picklist` and `multipicklist`. They
    were in capital letters.
  - An Apex REST path that no class maps returns 404, and a mapped class without a
    method for the HTTP verb returns 405. Both returned 501.
  - A REST query `WITH SECURITY_ENFORCED` returns 400 `MALFORMED_QUERY`.
  - The `columns` of a list view describe are objects, not strings.
  - A metadata deployment that asks for a test run is refused, because the local
    server does not run the tests. It had reported success without them. Use
    `glade test`.
- `String.valueOf`, string concatenation and `System.debug` print objects,
  records, collections and exceptions as Salesforce does. Update tests that
  compare such text.
- `glade test` uses up to half of the machine's memory by default, at least 4
  GiB and at most 16 GiB. It was 4 GiB. `GOMEMLIMIT` still overrides it.
- If you upgrade from v0.4.3 or earlier, also read the
  [v0.4.4 upgrade notes](https://github.com/glade-sh/glade/blob/main/docs/RELEASE_NOTES.md#v044):
  `glade test`, `glade check`, `glade dev test` and `glade dev watch` fail with
  exit code 1 in a folder that has no Salesforce project and no Apex.

### Salesforce API 50.0 to 68.0

- Each class and trigger runs by the rules of its own API version, from 50.0 to
  68.0. The behavior was checked against recorded answers of Salesforce orgs at
  all 19 versions.
- Objects, fields, picklists, key prefixes, labels, permission sets and lookup
  targets follow the API version and the features of the org in your scratch
  definition.
- Records built with `newSObject(null, true)` carry the values that Salesforce
  loads. Inserting one fails where Salesforce refuses such a value.

### Faster checks and tests

- `glade check` took less wall time than v0.4.3 on the projects compared. It spreads
  the work over all processors, so the CPU time can stay the same or rise a little.
- Strict limit mode, the default, no longer measures the whole heap after every
  statement. Loops beside a large heap could take minutes. They now take about
  as long as with `--limit-mode permissive`.
- Large static maps and lists, long XML documents and copies of
  `Schema.getGlobalDescribe()` no longer get slower with every element.
- After an edit inside a method body, `glade check` and `glade test` check only
  the classes that the edit can affect, also in a new process.
- `glade test` for one method or up to eight classes starts from the compiled
  project of an earlier run, from the third run without a source change. In a
  project of 2,900 classes the first test began after 1 s instead of 6 s. Set
  `GLADE_TEST_RESTORED_RUNTIME=0` to turn this off.
- Large projects and projects with many Visualforce pages start sooner, because
  the preparation and the semantic check use all processors.

### Salesforce error messages

- `glade check`, `glade test` and `glade exec` give Salesforce's text and
  position for missing methods, fields, types and variables, wrong SOQL and
  rejected semi-joins. Argument types are listed as Salesforce lists them.
- A use of a private or protected member, or of a type that the class may not
  see, is reported once at the position Salesforce gives, without follow-up
  errors. This also holds in anonymous Apex.
- Anonymous Apex that calls a method a project class does not have fails to
  compile, as in Salesforce.
- A missing managed package names the namespace and the configured source or
  artifact path.

### Apex, queries and data

- `++` and `--` compile on every number that can be assigned: parameters,
  properties, list elements, and fields reached through an index or a call.
  Reading the value of such an expression on a field behind an index or a call
  behaves as in Salesforce.
- A collection stored in two places of one static collection is updated in both
  when either is changed. Only the first copy had changed.
- Moving a contract to another account moves its orders. A deleted
  `AccountPartner` pair cannot be undeleted.
- `ApptBundlePolicy` and `ApptBundleConfig` records are checked as in Salesforce.
- Bind expressions work in more places: arithmetic such as `:i * 2`, `:this.ids()`
  and the variable of a `switch on` type branch in SOQL, and an expression in
  the `FIND` clause of SOSL.
- The feed type of a custom object with feeds, such as `Invoice__Feed`, can be
  used in Apex and in queries.
- References to labels and enums of a package that is loaded as an artifact
  compile, as they do for a package loaded from source. The namespace of the
  package in a comment, a string or a variable name is no longer reported as a
  missing type. Artifacts built by earlier versions still load. Build them again
  with `glade package build` to have the enum constants checked.
- Errors in classes that depend on a class with an error have the line and
  column that Salesforce gives.
- A query `WITH SECURITY_ENFORCED` can sort by a field that the user cannot
  read, as in Salesforce.
- A Flow started from Apex can assign an empty record variable. Tests can start
  an orchestration with one background step and query its records.
- `Limits.getHeapSize()` in batch, scheduled, queueable and future jobs follows
  captured Salesforce readings much more closely.
- Salesforce DX package directories accept backslashes and mixed separators.

### Known issues

The [known issues](https://github.com/glade-sh/glade/blob/main/docs/KNOWN-ISSUES.md)
describe these and older limits in full.

- Some upserts with new and stored rows still run their triggers in the old order:
  partial upserts (`allOrNone` set to `false`), upserts inside a trigger, and
  upserts that match by a field that is not unique. Use separate `insert` and
  `update` statements where the order matters.
- From API 63.0, Salesforce compiles inline queries on the email template view
  `OutboundEngagementTmplView`. Glade refuses them with `Invalid type`. Use
  `Database.query` for the `Id` of the view.
- `UserRecordAccess.MaxAccessLevel` can be `Read` where Salesforce gives `Delete`,
  for a record of a custom object whose sharing is controlled by its parent. A
  query that sorts by this field can return the rows in another order.
- Glade does not find every field that Salesforce refuses with `Illegal forward
  reference`. It still accepts `Config config = Config.getInstance();`.
- Heap and CPU figures are estimates. Run tests that depend on a limit in
  Salesforce.
- PDF files with a Unicode font or an image differ from Salesforce's in size,
  font and producer.

### Release validation

- 1,554 recorded Salesforce checks ran at each API version from 50.0 to 68.0.
  Of the 29,526 results, 29,467 match and none is open. The other 59 cannot be
  compared exactly: values that depend on chance or the clock, and a PDF with a
  font that Glade cannot ship.
- The Apex tests of 11 private projects, about 33,800 tests, were compared with
  v0.4.3. Ten tests that passed there fail now, and each follows a recorded
  Salesforce answer: nine need `test.permissionSets`, and one depends on the
  order of profiles in a query without `ORDER BY`.
- 12 public test suites with 8,854 tests gave the same results before and after
  the last changes, and so did `glade check` on 24 projects.

<a name="v044"></a>

## v0.4.4 - 2026-12-22

### Behavior changes / upgrading

- `glade test`, `glade check`, `glade dev test` and `glade dev watch` now fail
  with exit code 1 in a folder that has no Salesforce project and no Apex,
  instead of passing. A folder that holds only metadata counts as having no
  project. Scripts and CI jobs that relied on a pass there must run in the
  project folder or pass it with `--project`. Folders with `sfdx-project.json`
  or `glade.yml`, there or above, or with Apex files run as before.
- Stop local servers and test daemons before upgrading, then upgrade the CLI
  and test daemon together. The first run rebuilds the derived caches: the
  release uses `sema-v109`, `salesforce-platform-v85` and
  `apextest-runtime-v72`, up from `sema-v108` and `apextest-runtime-v71` in
  v0.4.3.

### Improvements

- `glade dev lwc`, `glade dev vf`, `glade playground` and `glade db ui` print a
  one-time sign-in link, and `--open` uses it, so the browser no longer asks
  for a user name and password. The link works once, on this computer only, and
  the owner credentials file still works. Browsers send a sign-in cookie to
  every port on 127.0.0.1, so while a preview runs, do not open a local server
  that you do not trust in the same browser.
- `glade dev vf --open` opens the project's page, or a list when the project
  has more than one. The list is at `/apex`.
- `glade dev vf` and `glade dev lwc` render Visualforce pages as the seeded
  local user. Set `GLADE_VISUALFORCE_HTML_USER_ID` only to use another user.
- `glade dev lwc` says at startup when Node.js is missing and how to fix it. It
  no longer calls the shell ready, and the browser shows the same words instead
  of a JSON error.
- The installer ends by saying how to put `glade` on your PATH, when your
  terminal cannot find it, and what to run first.
- `glade dev watch` shows each test result when the run ends, and shows watch
  errors, instead of one report after Ctrl-C.
- `glade playground --project` now loads in a project that never ran the
  playground. It creates `.glade/playground` for its database.
- Ctrl-C on a `glade dev watch` that is waiting says where the run files are,
  instead of repeating the report and printing an error.
- `glade dev` and `glade dev watch` no longer say they rerun the last failures.
  They do not. `glade test failed` does.
- On Linux, the first install, test run and preview print less noise when your
  project folder is group-writable, as many systems make it.
- Test reports and help suggest `glade dev watch` to people. `glade test
  --watch` stays for tools that read JSON lines.
- The supported Salesforce API window is now 50.0-68.0 for Apex, LWC and
  Visualforce. LWC bundles below 58.0 are compiled with 58.0 semantics.
  `glade doctor` follows the new window and no longer warns for an Apex default
  of 50.0-61.0.

<a name="v043"></a>

## v0.4.3 - 2026-12-15

### Behavior changes / upgrading

- Stop local servers and test daemons before upgrading, then upgrade the CLI
  and test daemon together. The first run rebuilds the derived caches: the
  release uses `sema-v108`, `salesforce-platform-v85` and
  `apextest-runtime-v71`, up from `apextest-runtime-v70` in v0.4.2.

### Fixes

- Record-triggered Flow Create Records from a record variable or record
  collection saves through Apex DML, so triggers and record-triggered Flows on
  the created object run. A collection saves as one insert, and rows batch
  across the interviews of a save.
- A row created by a Flow that fails validation or `addError`, with no fault
  connector, fails the triggering save with a catchable `DmlException`
  (`FIELD_CUSTOM_VALIDATION_EXCEPTION`). With partial-save DML
  (`allOrNone=false`), only the row whose Flow interview failed fails, and its
  siblings save.
- Project setup loaders preserve fixture rows whose generated IDs were
  reassigned after a collision.
- SQLite delta saves honor cascade effects when an unrelated RESTRICT child
  table is empty, and merged-snapshot saves preserve caller-added columns.
- REST describes at APIs 62.0 and 67.0 return the captured scalar facets for
  catalog fields in the covered Developer profiles, including appointment
  bundle multiselects. At API 62.0, plain Developer describes return the
  captured target order for `ContentDocumentLink.LinkedEntityId` and
  `ContentVersion.FirstPublishLocationId`.
- `glade org status` and `glade org auth` require a Glade userinfo response to
  recognize a running local org, including after a redirect.

<a name="v042"></a>

## v0.4.2 - 2026-12-09

### Behavior changes / upgrading

- Stop local servers and test daemons before upgrading, then upgrade the CLI
  and test daemon together. The persistent Apex test daemon requires protocol
  5 and rejects older clients. The first run rebuilds the derived caches: the
  release uses `sema-v108`, `salesforce-platform-v85` and
  `apextest-runtime-v70`, up from `sema-v107`, `salesforce-platform-v84` and
  `apextest-runtime-v66` in v0.4.1.
- Governor limits, including the heap limit, stay enforced by default in
  `glade test`, as in v0.4.1. The [v0.4.2 known issues](https://github.com/glade-sh/glade/blob/main/docs/KNOWN-ISSUES.md)
  cover DataWeave, ConnectApi and Slack, the heap limit, Flow and SOQL
  limitations, API response gaps, and Windows.

### DataWeave, ConnectApi, and Slack

- Local Apex runs DataWeave scripts through the optional native Go helper; no
  JDK is required. Install the helper with
  `glade toolchain install dataweave`. Script resource metadata selects the
  DataWeave language level and controls cross-namespace visibility. The
  runtime supports typed Apex and Blob inputs and results, including typed
  collection output.
- The DataWeave core language supports infix function calls, parameter
  defaults, lookbehind in `find` and `replace`, a single field case in an
  `update` block, and top-level function overloads with `String`, `Number`,
  `Date` and `Any` parameters resolved in declaration order. `every` returns
  true on an empty array, and `contains` uses substring matching for numeric
  and mixed string/number operands. Engine gaps report an unsupported-feature
  error.
- ConnectApi supports local Account, Case, and Opportunity record feeds,
  including Account mentions and owned files, and configured Einstein, CMS,
  and Commerce responses in project previews.
- Local Apex Slack tests and the `/slack` preview run project slash commands,
  shortcuts, modals, and App Home. The preview supports context blocks and
  editing or deleting the app's own messages.

### Apex and queries

- Repeated heap checks stay incremental when Apex calls a String method on a
  stored record field, such as `row.Name = row.Name.trim()` in a loop, instead
  of walking the full heap for each row. Strict static heap accounting from
  v0.4.1 is unchanged.
- Saved-test heap throws follow the captured cutoffs at APIs 50–66 and 67–68
  for Blob, List, and Map on synchronous, future, and Queueable routes.
  Absolute heap readings in saved Apex tests can still differ from Salesforce.
  [Capture and replay details](https://github.com/glade-sh/glade/blob/main/docs/native-captures/heap_throw_point/saved_tests/native-run.md)
- At APIs 50–61, a public no-argument subclass constructor raises
  `System.FinalException` when it initializes an inherited private final
  Integer twice. Apex rejects an inner-class literal qualified by an
  unavailable namespace, and saved classes and triggers reject metadata API
  versions below 9.0.
- Legacy Apex Id conversion checks the fifth and seventh characters across
  assignment, casts, and method calls. Dynamic SOQL reports version-specific
  `FIELDS` errors in parent and child projections, and user-mode
  `Database.query` rejects a second level of child relationships.
- Payment gateway tests retain `SaleResponse` retry settings, recognize the
  response through gateway interface reflection, and can initialize a
  `PaymentGatewayContext` with a `SaleRequest` and
  `RequestType.AuthorizationReversal` at APIs 51–68.
- Tests can use `test.eventSubscribers` to replay the observed delivery order
  of a platform event's Flow and Apex trigger. `glade test
  --tooling-api-version` runs named tests with the specified Tooling request
  version.
- Static `Blob.toPdf` in saved Apex tests at APIs 50.0–68.0 matches the
  captured single-page layouts and emits distinct document and revision
  identifiers. The built-in PDF renderer wraps text by glyph width, keeps
  bold and Helvetica changes within a line, and lays out simple tables.
- At Apex APIs 50.0–57.0, an atomic `Database.upsert` in explicit user mode
  raises `SecurityException` for an oversized external ID. From API 58.0 it
  raises `DmlException`. Before-insert and before-update triggers see textarea
  and long-text values with edge tabs and LF or CRLF line breaks trimmed.
- In Person Accounts orgs, explicit user-mode Account upserts raise
  `SecurityException` through API 57 for denied updates, a missing last name,
  or an invalid null record type. Partner and Customer Community Lead reads
  in saved tests follow the captured sharing results.

### Transactions and APIs

- At APIs 50–68, REST `query` and `queryAll` return Number and Currency
  values and their aggregates in Salesforce's decimal spelling, accept HEAD
  and OPTIONS, and return the native 405 and 404 responses. Paginated,
  ordered Account queries with an unusable URL batch size use the
  query-options header or a default page of 2,000 records.
- Account record reads return the stored modification timestamp after a REST
  PATCH. Apex and REST reject an OpportunityLineItem update that changes both
  prices.
- A logged Flow email runs EmailMessage after-insert triggers with its linked
  Task visible. A trigger that throws fails only its parent row, and a partial
  bulk save retries and saves the other rows.
- Tooling anonymous Apex points inheritance errors at the missing superclass
  or the class named as its own interface, and reports the failing call when
  a saved class is invalidated by a changed method signature. Wildcard Apex
  REST handlers receive the percent-encoded path in `requestURI`.
- Captured one-step manual approval submissions validate the selected
  approver. Owner-assigned steps use the configured owner. AccountShare
  inserts persist `Manual` when `RowCause` is omitted.

### Local development

- At APIs 62.0 and 67.0, a deployed Visualforce Site exposes one `SiteDetail`
  row to Apex, queried by an equality or `IN` filter on `DurableId`. Project
  Sites follow the Salesforce source converter: a `.site-meta.xml` file is a
  `CustomSite` only below a `sites` directory that no static resource,
  Document or component bundle directory claims first.
- Visualforce keeps the last accepted page definition by metadata member and
  resolves nested component output in the component's binding scope.
  Visualforce remoting saves writes at the Apex commit boundary.
- Private local HTTP listeners require an owner credential or a server-issued
  token. Local org commands send the capability only to a verified loopback
  listener enrolled through `glade org start`, and `glade org token` and
  `glade org status` stop at redirect responses.
- Developer scratch definitions that omit the country set the organization
  and default user country to US. Named debugger launches check the selected
  Apex test and its source dependencies before execution.

### Release validation

Required CI and the glade-tools Salesforce Correctness check ran on the tagged commit.

### Performance

- The Apex test runner allocates fewer objects when registering passive
  platform classes. The registration benchmark used 38,270 allocations per
  run, down from 39,874 on Go 1.27.4.

### Known issues

- At API 67, a REST custom lookup insert with reserved characters in a
  missing parent ID reports `MALFORMED_ID`. Salesforce reports
  `INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY` for the captured request.
- At APIs 62–68, a Tooling GET whose Account child query projects
  `toLabel(...) AccountId` returns HTTP 200 for the Opportunities and Cases
  user-mode probes and for the default-mode Contacts probes at APIs 62 and
  67. Salesforce returns HTTP 500 for those captured requests.

<a name="v041"></a>

## v0.4.1 - 2026-12-08

### Behavior changes / upgrading

- Local Apex tests enforce governor limits by default again, including the
  heap limit. v0.4.0 defaulted to permissive limits; use
  `glade test --limit-mode permissive` to run without enforcement. Strict
  heap accounting can make tests that build large collections run noticeably
  slower. The [v0.4.1 known issues](KNOWN-ISSUES.md) cover the heap limit,
  DataWeave and Slack, and Windows.
- Stop local servers and test daemons and back up writable SQLite stores
  before upgrading. After upgrading to v0.4.1, the first save of a
  project-bound SQLite store, and any save of local Tooling API metadata or
  a permanently purged record, makes the file unreadable by v0.4.0. To roll
  back, restore the backup you made before upgrading. The
  first run rebuilds the derived caches: the release uses `sema-v107`,
  `salesforce-platform-v84` and `apextest-runtime-v66`, up from `sema-v106`,
  `salesforce-platform-v83` and `apextest-runtime-v65` in v0.4.0.
  [Upgrade guide](release/v040-upgrade.md)

### Apex and queries

- Saved Apex uses the caller’s API version to resolve standard lookup fields in
  dynamic `SYSTEM_MODE` queries. For missing fields and invalid method calls,
  `glade check` identifies the offending occurrence even after a valid call on
  the same line.
- Saved tests on the default Developer shape honor field and tab grants,
  record type visibility and active standard duplicate rules. An explicit
  `duplicateRules.standard` setting takes precedence. Tests using
  `test.permissionSetGroups` apply the group’s muting permission set.
- SOQL applies field access to grouping, sorting and `TYPEOF` in user mode.
  Restricted picklist sorts honor explicit null placement starting at API 66.0.
  Inline SOSL can project a parent field and filter on a date literal in the
  same `RETURNING` clause.
- In saved Apex tests, `SObject.get` returns null for an unset standard
  checkbox on a new record. Reading the field directly or querying the
  inserted record returns false.
- Integration test methods can read records created in `@BeforeClass` and
  start with fresh SOQL and DML counters. Saved Apex heap samples include
  startup and source-line costs. Set `test.heapBaselineBytes` when replaying a
  measured startup heap. A schema type token shared by a local and a static
  field counts once toward the strict heap limit.
- In a `SeeAllData=false` test, backdating a live record created by the
  test with `Test.setCreatedDate` refreshes `SystemModstamp` and preserves
  `LastModifiedDate`.
- Cart tests can follow a stored item to its delivery group. Buyer action
  details retain item, coupon and delivery group changes during calculation.

### Transactions and APIs

- A failed Queueable rolls back its own writes and email. Independent
  publish-immediately subscribers retain their committed work. Apex REST runs
  queued callbacks after the request commits and persists their resulting
  records and job statuses across server restarts.
- Partial user-mode inserts report denied fields in the affected row’s
  `SaveResult`. If a before-delete Flow rejects a record, its writes roll
  back, including queued email. Rolling back a savepoint restores the
  pending Queueable jobs and their duplicate signatures.
- A Flow Send Email action that logs an email with a recipient address and
  a related record also creates a completed Task.
- Historical REST Account query pages and Contact-to-Account links preserve
  the requested API version. SOAP Apex and Tooling GET run anonymous Apex
  at the requested API version. Tooling GET returns debug output from both
  `@future` and Queueable callbacks.
- Bulk ingest responses include the CSV delimiter. Bulk query result pages
  can be read across API versions that use the same CSV column order. A
  read across the API 50.0 format boundary returns HTTP 409.

### Local development

- Fixture loading reserves explicit record IDs before generating missing
  ones, so a generated ID cannot overwrite a later fixture row.
- Reopening a Visualforce Site preserves a guest user’s saved inactive state.
  Visualforce stops an external PDF renderer when its output exceeds the PDF
  size limit.
- VS Code retains test results when a local data refresh fails and protects
  SQLite companion files during local data export. The language server can
  finish shutting down if the client stops reading responses.
- Playground reports a database load error before an edit can overwrite saved
  data.
- The LWC toolchain recognizes an outdated installation stamp even when the
  pinned files still match.

### Performance

- Batching bundles by API version reduced the measured LWC compiler window
  test from 124.81 seconds to 13.74 seconds with the same 19 passing subtests.
  [Fresh-process measurements](performance/lwc-compile-conformance.md#fresh-process-profiles)

### Release validation

- The release candidate passed the real-project corpus gate with no new outcomes, and the full host run of the candidate passed with zero failures.

<a name="v040"></a>

## v0.4.0 - 2026-12-08

Since v0.3.19, Glade has expanded coverage of saved Apex, local Salesforce
API requests, and Visualforce pages. The conformance tests exercise specific
source versions, execution routes, and org features for each change.

### Behavior changes / upgrading

Apex tests at source APIs 50–61 now check field permissions for the default
System Administrator when reading or writing optional custom fields on ordinary
custom objects in user mode. In v0.3.19, this rule started at API 62. When the
profile has no `fieldPermissions` for a field and no assigned permission set
grants access, field Describe can return `false` for `isAccessible()`,
`isCreateable()`, and `isUpdateable()`, matching Salesforce. Tests that assume
access can fail assertions. A `WITH USER_MODE` query can report `No such column`,
and a user-mode insert or update can raise a `DmlException` for an inaccessible field.

List the API names of project permission sets that grant the required field
read or edit access under `test.permissionSets` in `glade.yml`. For example, if
your project has `Synthetic_Access.permissionset-meta.xml`, this entry assigns
that set to the user running `glade test` before `@TestSetup`.

```yaml
test:
  permissionSets: [Synthetic_Access]
```

[Test user permissions](CONFIG.md#test-user-permissions)

### Apex, SOQL, and DML

- Saved classes and triggers carry their own API version into helpers and
  asynchronous work. Historical source versions select the captured behavior
  for operations such as savepoint rollback, mocked callouts, and hierarchy
  custom settings. `glade doctor` shows the requested and effective project
  versions when an older project uses the local compatibility floor.
- Record access checks follow the running user's grants and sharing mode in
  the covered `System.runAs`, user-mode DML, and SOQL cases. Partial writes
  preserve successful rows and return field-specific errors for rejected rows.
  Child-subquery results retain the parent lookup used by a later update.
- SOQL respects the API version of fields in filters and qualified projections.
  Pagination cursors charge their scope at creation and fetched rows at
  `fetchPage`. SOSL supports a lookup semi-join in `RETURNING` and highlights
  matching words in Case snippets.
- Duplicate matching recognizes a company email domain and its immediate
  subdomain when the other rule fields match. A Case save that requests the
  default assignment rule avoids an extra update-trigger pass when no rule is active.

### Apex tests, async work, and Flows

- Rolling back a savepoint cancels Queueables submitted after it. Repeated
  child submissions from an uncapped Queueable during test completion raise
  the captured stack-depth exception. Platform events published after
  `Test.stopTest()` wait for explicit delivery in the test.
- Record-triggered Flows resolve parent fields and the running profile in
  decisions. A rejected delete rolls back writes made by its before-delete
  automation. An after-save Flow that bypasses a Get Records step follows the
  empty-collection branch of its loop.
- The Apex test org now uses REST API 68.0 by default. Use
  `--runtime-rest-api-version` to select another REST version independently
  of the API versions in your project and class metadata.
- Local Apex tests default to permissive governor limits. Use
  `glade test --limit-mode strict` to enforce the supported limits. Strict heap
  accounting can still be slow with large static collections. The governor
  tests check the captured exceptions with strict mode enabled.
  [Governor conformance tests](../internal/apextest/g12_governor_defaults_native_conformance_test.go)
- The [v0.4.0 known issues](KNOWN-ISSUES.md) cover test heap accounting,
  safe VS Code local data exports, and Windows installation.
- Test runs, warm-ups, and daemon requests verify recently saved sources
  before using cached code. JSON failure reports and JUnit output retain the
  Apex error message. Debug replay can select one logged call by entry index.
- `glade --help` lists the global flags, including JSON output and sibling
  package discovery.

### Local Salesforce APIs

- REST describe uses the resolved org feature profile. Record writes,
  Composite requests, and job creation reject trailing JSON before changing
  state. UI API preserves decimal input precision.
- Bulk API 2.0 supports paged queries and ingest results for update, upsert,
  and delete. Upsert preserves a stored value for an empty CSV cell and
  clears it for `#N/A`. Query results can be read across API versions that
  share a CSV column order.
- Tooling queries paginate on the covered endpoints. Empty project compile
  requests, built-in symbol options, and the Salesforce CLI's User lookup
  follow the behavior of the requested endpoint version.

### Visualforce, Lightning, and project metadata

- A controller-backed Visualforce page can resolve a custom label by name
  inside `apex:repeat`. The page remains available through `Page`, and
  rendering uses the label value for each iteration. This is covered by a
  synthetic regression test; no native capture exists for this render.
- Preview and `PageReference.getContent()` use the same set of accepted pages
  when resolving includes. Standard set controller pages load the readable
  fields referenced by their markup.
- Visualforce validates versioned component attributes against the page's
  declared API. LWC compilation uses the effective bundle version for
  module availability and checks that the installed toolchain has the
  GraphQL parser it needs. URL-addressable Lightning components can open at
  their local navigation URL.
- Glade distinguishes CustomSite metadata from ExperienceBundle metadata and
  SiteDotCom exports that share its file suffixes. All three remain project
  inputs. Only CustomSite files contribute Site metadata to the local org.

### Editor, debugger, and local services

- Private local HTTP listeners require an owner credential or a
  server-issued credential. Managed org commands verify the enrolled
  listener before sending its credential.
- The language server clears diagnostics for closed files after a fix on disk
  and handles Windows paths in file URIs. DAP checks anonymous launch source
  before opening the project database.
- The VS Code extension requires Workspace Trust before starting services or
  running commands. Local previews bound the expanded size of ZIP resources,
  and Apex ZIP readers check archive and entry limits. External Visualforce
  PDF renderers use the process-level `GLADE_PDF_COMMAND` setting.

### Upgrading and performance

- Stop local servers and test daemons and back up writable SQLite stores
  before upgrading the binary and toolchain together. Glade reuses the project
  configuration and database and rebuilds derived caches on demand. Restart
  the test daemon and editor after the upgrade. The
  candidate uses `sema-v106`, `salesforce-platform-v83`, and
  `apextest-runtime-v65`. [Upgrade guide](release/v040-upgrade.md)
- Release archives target macOS and Linux on AMD64 and ARM64. The installer
  verifies the archive checksum. With the GitHub CLI installed it also
  verifies the provenance and CycloneDX attestations. Set
  `GLADE_REQUIRE_PROVENANCE=1` to require both attestations.
  [Installation and verification](https://github.com/glade-sh/glade/blob/v0.4.0/docs/INSTALL.md#security-verification)
- In the bulk DML benchmark that inserts and updates 100 detail records with
  triggers, duplicate checking, and a parent SUM, the median fell from
  52.32 ms to 42.78 ms per transaction. The benchmark checks the parent SUM
  after both writes. [Workload and measurements](perf/v040-phase4-dml.md)

### Known issues

- The [v0.4.0 known issues](KNOWN-ISSUES.md) cover test heap
  accounting, safe VS Code local data exports, and Windows installation.

### Release validation

- The release candidate passed the real-project corpus gate with no new outcomes, and the full host run of the candidate passed with zero failures.

## v0.3.19 - 2026-12-01

<a name="v0319"></a>

- Glade recognizes Homebrew-managed installations, uses the LWC and editor assets in the installed keg, and directs `glade update` to `brew upgrade glade-cli`. The public tap follows after its package checks and maintainer review.
- The same stable archives serve the shell installer and Homebrew. The macOS archives target macOS 15.0 on Apple Silicon and Intel. The Linux archives cover arm64 and x86_64. Each archive has a SHA-256 checksum, build provenance, and a CycloneDX attestation.
- `glade org auth` works with current Salesforce CLI access-token login. Glade supplies the org ID prefix and answers the User lookup route the Salesforce CLI needs.
- Updated the installation, quickstart, and reference pages to follow the same sample project.
- The terminal UI preserves command output when a subprocess exits quickly and continues reporting progress after long diagnostic lines.
- New GitHub release drafts disclose CodeQL analysis timeouts in their notes. Retries surface timeouts in the workflow warning and job summary.

<a name="v0318"></a>

## v0.3.18 - 2026-11-29

v0.3.18 republishes v0.3.16 from the cleaned repository history. The product code is the same as v0.3.16 and v0.3.17. Only the commit IDs changed.

### Upgrading

- Run `glade update` to install v0.3.18.
- v0.3.17 is no longer published on GitHub.

<a name="v0317"></a>

## v0.3.17 - 2026-11-28

v0.3.17 republishes v0.3.16 from the cleaned repository history. The product code is the same as v0.3.16. Only the commit IDs changed.

### Upgrading

- Run `glade update` to install v0.3.17.
- Earlier releases are no longer published on GitHub.

<a name="v0316"></a>

## v0.3.16 - 2026-11-26

v0.3.16 improves VS Code test workflows and release verification, expands captured Salesforce behavior for Apex, Flow, and sharing, and reduces work during Apex test startup and execution.

### Highlights

- Fixed VS Code Test Explorer discovery, selector failures, excluded tests, and Debug Current Test. Run Failed clears a class when its only failing methods disappear from discovery, including during a run.
- When Glade selects one source file for a duplicate Apex test class within a project, it runs that file’s test methods and setup.
- The installer and `glade update` check for corrupted downloads with SHA-256 and verify release provenance and SBOM attestations when `gh` is available. Set `GLADE_REQUIRE_PROVENANCE` to `1`, `true`, or `yes` to require `gh` and provenance verification. Download failures include a short curl diagnostic.
- GitHub Releases include a verified `.sigstore.json` build provenance bundle for each platform archive.
- Updated the Quickstart, CI examples, and release evidence on the site. Added a guide to known limitations.

### Upgrade notes

- **Upgrading from v0.3.15 without `gh`.** Run the official installer once (`curl -fsSL https://glade.sh/install.sh | sh`). The v0.3.15 updater requires `gh`; v0.3.16 and later can update without it.
- **VS Code.** Run `glade editor install vscode --force`, then reload VS Code to get the Test Explorer fixes.
- **Caches.** The first run after upgrading rebuilds the semantic and Apex test-runtime caches. The semantic cache uses `sema-v105` and `salesforce-platform-v82`, up from `sema-v104` and `salesforce-platform-v81` in v0.3.15. The test-runtime cache uses `apextest-runtime-v58`, up from `apextest-runtime-v57`.

### Apex and Salesforce compatibility fixes

- Fixed a false `Date.getTime()` diagnostic when a `Datetime` method chain is the first argument to a dotted Apex call.
- Fixed false Apex overload errors when an enhanced-for loop variable shadows a field or SObject type referenced in its iterable.
- At Apex APIs 62.0 through 68.0, a named test that declares an uninitialized local of an absent custom object type now reports the Salesforce compile error.
- Apex `Map.put` and `Map.remove` now match existing project enum keys passed as method parameters or obtained from `Enum.values()`.
- Apex `Datetime` patterns use hybrid-calendar weekdays before 1583 for the captured Chinese, French, German, Japanese, Norwegian, Spanish, and Swedish locale settings.
- Added Salesforce conformance coverage for inactive Visualforce Site methods with and without a Site record in anonymous Apex and tests.
- Matched captured org-wide sender errors and current-user activity validation when sending email with partial success enabled.
- Matched Salesforce compilation for direct anonymous `BatchApexErrorEvent` inserts at API 62.0 and 67.0 and added coverage for share-object and custom-metadata queries.
- Matched captured Flow profile comparisons and parent lookup filters at API 62.0 through 67.0. A before-save lookup of an 18-character reference to a deleted parent reaches the `ENTITY_IS_DELETED` save error at API 62.0, 63.0, and 67.0.
- Custom-object inserts reject missing parents for optional lookups that clear on delete and wrong-type IDs in those lookups to custom objects in Apex, and oversized external ID upsert keys report `isCreated() == false`. Before triggers for Apex inserts and updates see trimmed Text, Text Area, and Long Text Area. This also applies to non-key fields on inserts from partial external-ID upsert lists.
- Partial external-ID upserts keep results in input order and save surviving rows when an oversized key and an after-save automation failure occur in the same batch.
- Customer Community users respect the private external default for Case when a project declares only its internal public sharing model. Anonymous Apex returns the captured named Standard and Community UserRecordAccess rows for Case and Lead records with public internal sharing.
- EntityDefinition reports the captured internal and external sharing defaults for Case and Lead in Developer scratch orgs with Communities enabled.
- Payment adapters can use the captured sale and authorization reversal request and response shapes, and the captured authorize, capture, sale, refund and reversal request constructors match Salesforce in tests and anonymous Apex.
- Id-only attachment subqueries on custom records preserve imported view rows, apply child record visibility to synthesized view rows, and respect relationship schema edits between queries, including changes to object labels.
- JSON-deserialized Apex objects evaluate computed get-only properties when read. JSON decoding accepts captured standard child relationship envelopes on unnamespaced custom objects and reads back year-1 Datetime values serialized with Gregorian year zero.
- **Event subscriber parent visibility (Apex API 62.0, 67.0).** In the captured one-record/two-share and two-record/four-share shapes, a platform-event trigger can count the private custom record referenced by its event in user mode, and the second publisher-owned record in the two-record shape. The test class and trigger have matching API versions, and an administrator publishes and delivers the event inside the same `System.runAs` block.

### Maintenance

- Pinned the playground container’s Debian runtime image by digest and enabled weekly Dependabot version checks for Go modules, GitHub Actions, Docker, and shipped npm components.
- Removed obsolete benchmark cache references from CI policy tests.

### Performance

- Cold Apex test runs reuse more of the standard object catalog during org setup.
- Reduced repeated work when choosing native Apex return-error text and scanning test sources for runtime fields.
- Glade builds the qualified-name index for gated Apex classes on first lookup, reducing startup heap for projects that never need it.
- Reduced allocation overhead when Apex writes values back to object fields.

Performance: a cold full test run of a 4,565-test private project took 434.8 s (median of three) against 432.3 s for v0.3.15, within measurement noise, with identical test outcomes.

<a name="v0315"></a>

## v0.3.15 - 2026-11-24

v0.3.15 adds SOQL ordering conformance coverage and improves runtime build recovery, debugger cache validation, and Visualforce cache guidance.

### Upgrade notes

- **Caches.** The test-runtime cache uses `apextest-runtime-v57` and the debugger project cache uses version 24 (`dapCacheVersion`), up from v56 and 23 in v0.3.14. The first run after upgrading rebuilds those caches.

### Apex

- Added native conformance coverage for locale-specific SOQL text ordering at API 62.0 and 67.0.

### Changes

- The experimental runtime build uses the sequential path for Visualforce projects. Cancellation joins compile and scan workers, and cache publication is coordinated with recovery.

- DAP startup detects changes to dependency artifacts and Flow metadata while validating the frontend cache, and retries with consistent inputs.

- **Visualforce digest cache.** When the project root is not private, Glade warns once that persistent digest caching is disabled and explains how to make the directory private.

### Performance

- **No measurable change.** On an 8 GiB Apple-silicon Mac, a cold full `glade test` run of a 4,565-test application took 435.1 s in v0.3.15 and 432.7 s in v0.3.14 (median of three interleaved runs each, within run-to-run variation), with the same peak memory (about 4.0 GiB) and identical test outcomes.

<a name="v0314"></a>

## v0.3.14 - 2026-11-24

v0.3.14 adds captured Salesforce behavior for Site methods, share rows, custom metadata access, record type defaults, Flow and commerce cart shapes, and `Comparable` sorting, and makes the test daemon, the local LWC shell and several runtime paths faster.

### Upgrade notes

- **Caches.** The semantic, platform and test-runtime caches carry new versions (`sema-v104`, `salesforce-platform-v81`, `apextest-runtime-v56`). The debugger's project cache stays at version 23 (`dapCacheVersion`, unchanged from v0.3.13). The first run after upgrading rebuilds the semantic, platform and test-runtime caches.

### Apex

- **Share rows in a platform event trigger (Apex API 62.0, 67.0).** An after-insert event trigger that a test publishes from inside `System.runAs` reads the custom object's `__Share` rows in `USER_MODE` again, as captured, instead of seeing none. The rule that share rows follow their parent record's visibility covers the runAs user, not the Automated Process user the trigger runs as.

- **Site methods without a Site request context (Apex API 62.0, 67.0).** `Site.getPathPrefix()` returns the empty string in anonymous Apex and in tests, whether or not `org.features` declares Sites, instead of the seeded local Site's `local`. A project whose test built a URL from the prefix now sees `/SiteLogin...` as in Salesforce. Captured at 62.0 and 67.0 in a plain org and an org with Communities and no Site, both routes. `Site.getSiteId`, `getMasterLabel`, `getAdminEmail`, `getOriginalUrl` and `getAnalyticsTrackingCode` return null, as captured, instead of answering from the seeded Site.

- Classes can implement `CommercePayments.PaymentGatewayAdapter` and dispatch its captured `processRequest` method at Apex APIs 62.0 and 67.0.

- **Share tables, custom metadata access and `BatchApexErrorEvent` in tests (Apex API 62.0, 67.0).** A custom object's `__Share` table is accessible, with its columns, exactly when its parent object is, and its rows show exactly when the parent record does, for a runAs user. A runAs user reads a custom metadata type in `USER_MODE` (MasterLabel, DeveloperName and custom fields, with no field permission) only with the Custom Metadata Types grant, and `ORDER BY MasterLabel` or `Label` on such a type keeps the default record order. A named test publishes a `BatchApexErrorEvent` with its fields set, from `EventBus.publish`, `List` publish and `Database.insertImmediate`, as the captured rows show: enqueued with the trigger run below API 67.0, a failed result at 67.0, and an exception thrown by the event trigger stays out of the test.

- At Apex API 62.0 and 67.0, object sorting follows captured `Comparable` declaration and rejection rules, `Type.isAssignableFrom` throws the captured null-pointer exception for a null argument, and direct static integer recursion observes the captured anonymous and test-entry stack limits.

- **Record type defaults, UnitOfMeasure.Type and test carts (Apex API 62.0, 67.0).** A record type's default picklist value now applies on insert to standard objects whose record type Id Glade stores in 15 characters (`Account.Industry`, `BusinessLicenseApplication.Category`), so the required `Category` check no longer fires first. `UnitOfMeasure.Type` is filled on insert when the org has Health Cloud (`Custom`) or `PublicSectorAccess` (`Period`); a plain org still requires it and an org with both is not defaulted. A `CartItem` whose `Product2Id` names no record fails with `INVALID_CROSS_REFERENCE_KEY`. `CartExtension.CartTestUtil.createCart()` and `createCart(B2B)` create the default cart: account, store, cart `My Cart`, one delivery group and one product item.

- **Flow follow-ups: custom prices and `$Api` templates (Apex API 62.0, 67.0).** Inserting an active price into a custom price book for a product with no standard price now fails with `STANDARD_PRICE_NOT_DEFINED` in anonymous Apex, isolated tests and record-triggered Flows, in a single-currency org or at the default currency; other currencies, inactive prices and unseen shapes keep their earlier behavior. Record-triggered after-save Flow text templates (create and update) render `$Api.Partner_Server_URL_*` and `$Api.Enterprise_Server_URL_*` references, including the endpoint-host formula, as the SOAP path shapes seen in test context, and a Create Records output assigned to a same-object custom lookup on the triggering record populates it. Captured at 62.0 and 67.0.

- Default-value formulas built from `NOW()`, `TODAY()`, `DATEVALUE`, `TIMEVALUE`, `MINUTE`, `MOD`, `FLOOR` and arithmetic (for example `NOW()+(30-MOD(MINUTE(TIMEVALUE(NOW())),30))/1440`) now evaluate for `newSObject(recordTypeId, true)`, `newSObject(null, true)` and insert instead of returning null (a loaded numeric default carries the field's declared scale, such as `7.00`), matching captured Salesforce results at API 62.0 and 67.0.

- **Record-triggered Flow criteria.** Several more Flow shapes now match captured Salesforce behavior at API 62.0 and 67.0. After-save decisions compare `$Profile.Name` with literals and record text fields (EqualTo and NotEqualTo), and NotEqualTo reads String constants. Get Records follows a parent's lookup field, filters custom metadata by a formula value, hides the test-isolated standard price book, and faults on relationship-path filters. Send Email renders text-template subjects and bodies, including captured API endpoint references in test context, and rejects an unknown org-wide sender. A custom price for an active product requires an existing standard price for that product in the captured single-currency and default-currency cases.

- **Commerce cart, permission and Flow create follow-ups (Apex API 62.0, 67.0).** A Create Records element that reads an unset record variable creates with null and fails a test with the native `REQUIRED_FIELD_MISSING` text. The System Administrator profile and its permission set carry the captured `Permissions*` flags, and a record type that the Admin profile hides is available when an assigned permission set grants it. Cart calculators run the executor's default callbacks from `super.calculate`, loaded carts keep quantity scale, stored validation outputs, an empty selected delivery method and an unset address, and a delivery group keeps its method list and selection. A flow that creates a `PricebookEntry` (or `Pricebook2`) that the anonymous script never names now creates it. Calling `super.validate` from a subclass of `CartExtension.CheckoutPlaceOrder` in a test fails with a NullPointerException, as in Salesforce. `commerce_inventory.UpsertReservationRequest.getItems()` and `InventoryLevelsRequest.getItemInventoryLevelRequests()` return the collections the constructor took, and a null associated-products list reads as empty. `getCustomField` and `setCustomField` work on cart items and delivery groups, with the Salesforce errors for a missing `__c` suffix or a null name. Outside a test, `CartTestUtil.createCart` and `getCart` throw `TypeException` ("Cannot call test methods in non-test context"), and building a `commerce_inventory` request (`UpsertItemReservationRequest`, `UpsertReservationRequest`, `InventoryLevelsItemRequest`, `InventoryLevelsRequest`) throws `UnsupportedOperationException`. In a test, calling an inherited `validate` on a `CheckoutPlaceOrder` subclass fails with a NullPointerException, like `super.validate`.

- A child-query WHERE may now hold one or two IN or NOT IN semi-joins beside up to two text, boolean, bind or null comparisons, with or without a literal LIMIT, and beside any number of sibling child queries, as captured at Apex API 62.0 and 67.0. OR and nested-group semi-joins stay rejected, as in Salesforce.

### Changes

- **The runtime build beside the semantic gate is off by default.** `glade test` builds the project runtime after the semantic gate again, as in v0.3.13; `GLADE_EXPERIMENTAL_BESIDE_GATE=1` opts in to the concurrent build. With the opt-in, a rejected or failed run waits for the build it started, which stops at its next compile phase, and a panic in that build no longer fails the run: it is logged to stderr on one bounded line with the build id, the panic type and its original stack (the value only for a runtime error), the run discards every cache and startup-cache entry that build could have written, and it builds its runtime sequentially from a clean state.

### Performance

On an 8 GiB Apple-silicon Mac, a cold full `glade test` run of a 4,565-test application took 435.7 s in v0.3.14 and 453.3 s in v0.3.13 (median of three interleaved runs each, 3.9% faster), with the same peak memory (about 4.0 GiB) and identical test outcomes.

On a Linux host, a method-body edit through the test daemon took 23.3 s in v0.3.14, down from 142.5 s in v0.3.13. A signature edit took 52.7 s instead of 138.7 s, and adding a method took 49.0 s instead of 135.3 s. Outcomes were identical.

- **LWC preview bundle ownership.** Preview configuration indexes multiple bundle roots instead of comparing every source with every root. On a synthetic 1,000-bundle preview, Go allocations fell from about 2.05 million to 52,000 with identical compiled artifacts.

- **LWC runtime assets.** The local shell names its stylesheet and entry script by content (`?v=` with a content hash), so browsers keep them without revalidating. Unversioned URLs still work and revalidate with an ETag taken from the file's stamp, so an unchanged asset costs no body transfer, no disk read and no hashing. The hash is computed once per content version.

- **Visualforce Lightning bootstrap.** A project with no LWC sources no longer starts Node on every page request. The empty manifest is written directly, with the same bytes the compiler wrote.

- **Field describe results build faster.** A field describe result is built into a pre-sized map from a static defaults table. First-use describes of a wide object ran about 10 percent faster and allocated about 16 percent fewer bytes. Results are unchanged.

- **Repeated SOQL child subqueries.** A query with a child subquery now reuses the child relationship index built by an earlier query in the same org generation, after checking it against the current child rows. Repeated point queries ran 15 to 30 percent faster and allocated about 90 percent fewer bytes on 1,000 to 10,000 parents. Results are identical, and any write to the child object rebuilds the index.

- **LWC stylesheet compilation.** Reuses selector scoping when native and synthetic shadow output match, reducing repeated compilation work.

- **Scalar list writebacks.** Repeated writes to growing instance-field lists avoid unnecessary escape-tracking work for scalar elements.

- **Scalar-typed list alias walks.** Nested-collection alias checks no longer visit every element of a List or Set declared with a scalar element type, which removes quadratic work when large pixel or number buffers sit beside other collections.

- **SObject field lookup.** Alias lookup avoids allocating for unrelated fields while retaining explicit-field and namespace precedence.

- **Startup and ConnectApi symbol loading.** Setup-advice patterns and fuzzy name dictionaries load on first use, and one-shot `glade test` runs skip runtime-patch proofs that only a later transition could use. Loading the captured ConnectApi shape avoids a full copy of the inflated archive; a local decode benchmark used about 13.6 MiB instead of 19.9 MiB per operation.

- **JSON output.** Encoding large parse, check, test and report results uses less temporary memory while preserving their JSON. A synthetic parse benchmark used about 5.3 MiB instead of 19.2 MiB per operation.

- **Test daemon edits.** A method-body edit refreshes the reference graph and rechecks only the types it can affect, including types whose checks read fields that other types loaded. A save that a request already applied no longer triggers a second update and warm. Project-wide source scans and Visualforce expression parsing reuse per-file results for unchanged files. A body edit rechecks the edited class and its subclasses, and a served daemon writes the startup cache after returning results.

- **Faster bulk inserts under Exact duplicate rules.** A custom duplicate rule whose items are all Exact now checks whether a stored record was inserted by the same statement only when that record matches, instead of for every stored record, and no longer builds a candidate index over highly distinct values only to switch it off. Bulk inserts under such rules are up to about 12% faster than v0.3.12 and use v0.3.12's memory; fuzzy and standard rules are unchanged. Duplicate outcomes are unchanged. The 2-5% slower plain text-equality `WHERE` scan reported for v0.3.13 does not appear in a benchmark binary built from product code only, where the hot functions are the same machine code as v0.3.12; it is attributed to test-binary layout, and its exact cause is not identified. (local contract, benchstat against v0.3.12)

<a name="v0313"></a>

## v0.3.13 - 2026-11-23

v0.3.13 adds captured Salesforce behavior for sharing, permission set groups, lookup ordering, namespaced field maps, imported record identity and Apex text handling, extends the local LWC shell, and makes `glade test`, the test daemon and the language server faster.

### Upgrade notes

- **Caches.** The semantic, platform and test-runtime caches carry new versions (`sema-v100`, `salesforce-platform-v78`, `apextest-runtime-v52`), and the debugger's project cache moves to version 23. The first run after upgrading rebuilds them.

### Apex

- **Imported record identity (Apex API 62.0, 67.0, 68.0).** Records imported with their source-org Ids (`glade db import sf`, fixtures with explicit `id`) keep resolving to their own object: a custom object whose local key prefix differs from its imported records' prefix adopts that prefix, so `Id.getSObjectType()` and describe `getKeyPrefix()` agree with the Id, as in Salesforce. A prefix shared by records of two objects is left alone. A fixture `orgId` replaces the seeded Organization row instead of adding a second one, so `[SELECT Id FROM Organization]` returns one row whose Id is `UserInfo.getOrganizationId()`. `glade db` schema refresh keeps the adopted prefixes. Captured at 62.0, 67.0 and 68.0.

- Sharing behavior now matches captured Salesforce results for entity sharing models, Lead and Case public sharing, private queue member access, and without-sharing direct record access.

- Messaging session campaign fields now follow the captured API version and package-qualified field routes in describe, compile, query and REST describe.

- Authentication flow default objects now follow the captured API version, field access and query clause boundaries for static and dynamic access.

- System.runAs argument errors now report the captured Salesforce diagnostics without hiding unrelated syntax errors.

- **Lookup null ordering.** SOQL `ORDER BY` on additional standard lookup fields places nulls as the captured Salesforce rows show at API 62 and 67.

- Permission set group status, group permission calculation and read-only field muting now match captured Salesforce results.

- **`Map.deepClone` compiles only on SObject value maps.** Captured rows at API 62.0 and 67.0 (review_round11): a map whose values are not SObjects fails to compile with `Operation only applies to SObject value map types: <type>` instead of failing when the call runs. Sema now rejects every statically typed non-SObject value map at compile (`Map<String,Integer>`, `Map<String,Object>`, `Map<String,List<Account>>`, nested maps, the global describe and field maps); SObject-valued maps, including `Map<Id,SObject>`, org and namespaced custom objects, `Schema.`-prefixed objects and trigger maps, keep compiling. A receiver whose value type is not statically known still fails only when the call runs. `List.deepClone` keeps its run-time-only check: no captured row or public document backs its message at compile.

- JSON deserialization and parser errors retain the captured missing-value diagnostics and existing typed malformed-input diagnostics with Go 1.27.

- Captured uncaught direct throws of nested custom exceptions from anonymous Apex retain the caller frame and its call line for the captured API 62.0, 67.0 and 68.0 cases; the supported server endpoints report the captured stack.

- **Namespaced field maps.** In a namespace owner context, `containsKey` on a custom object field map rejects an unqualified custom text field key written with its declared case at Apex APIs 62.0, 67.0 and 68.0, matching the captured Salesforce results.

- French and German date-time weekday tokens for pre-1583 dates now follow captured hybrid-calendar results at Apex API 62.0 and 67.0.

- Captured zero-width matcher searches and replacements, split-surrogate regions, and default-limit empty-pattern splitting now follow UTF-16 boundaries at Apex API 62.0 and 67.0.

- A Standard User’s denied change to Lead.Company under Read sharing reports the captured DML exception in Apex tests at API 67.0 and in anonymous Apex at API 62.0 and 67.0. Customer Community Case delete describe, test-context delete denial, anonymous compile denial, Visualforce and Apex REST exceptions follow the observed API 62.0 and 67.0 results.

- A Partner Community user’s Lead visibility, Manual Read share and named access rows in anonymous Apex and Visualforce follow the captured private external default.

- In anonymous Apex, the captured administrator-to-Standard-User access queries return read rows for private custom records, including the observed denied projections and Manual Read grant and revoke.

### Changes

- **LWC record pages in namespaced projects.** The local record page shell matches a FlexiPage and a component's supported objects that name a project object without its namespace prefix (`Widget__c`) to the namespaced object from navigation (`acme__Widget__c`), and keeps the namespaced name in the record context. Navigation without `objectApiName` (the `Record` placeholder) takes the object from the record Id. Another namespace's object still reports `GLADELWC004`. (local contract, no native capture)

- **Conditional SLDS classes in base components (LWC API 59.0, 67.0).** `lightning-input`, `lightning-textarea`, `lightning-combobox`, `lightning-radio-group` and `lightning-button-stateful` no longer render every conditional class at once. As in Lightning Experience, `slds-has-error` appears only after a failed `reportValidity()`, `slds-is-open` only on an open combobox, a radio group has no `slds-combobox`, inputs carry `slds-input` and textareas `slds-textarea`, and a stateful button carries `slds-is-selected` or `slds-not-selected` by state. The LWC engine applies every `classMap` key regardless of its value, so conditional classes now use `className`. Captured at 59.0 and 67.0 (browser).

- **Go toolchain.** Source builds and release binaries use Go 1.27.4.

- **Language server references and rename.** References and rename now find the same textual matches in files containing Unicode whether buffers are open, closed, or reopened after a language server restart.

- The language server refreshes workspace symbols when `.forceignore` or legacy `.object` files change.

- Test daemon watchers now detect restored files whose size and modification time are unchanged, keeping test selection current.

- Test daemon requests immediately after a save retry when their source snapshot has drifted, avoiding a spurious compile error. Compile progress remains paired if a save happens after compilation starts.

- **Duplicate matching limitations.** The duplicate matching guide now summarizes known divergences and why unmeasured shapes remain limitations.

### Performance

On a large private application's full test suite, v0.3.13 finished 14.6% faster than v0.3.12 (median of 3 cold runs, identical outcomes, peak memory within noise).

- **Duplicate-rule and record-write performance regressions fixed; text `ORDER BY` is faster.** The duplicate-rule term memo added in this release no longer allocates per scan, scores distinct values twice or adds per-record calls to Exact rules, so inserts under unique Exact or Company Name rules use v0.3.12's memory and time again while the indexed bulk speedup stays. Field access checks on record writes no longer allocate when they look up versioned feature objects. Duplicate outcomes are unchanged. `ORDER BY` on text that is not plain ASCII, or under a non-English locale, now compares each row's text or locale sort key in place instead of copying both values and looking both keys up on every comparison; the order is unchanged. (local contract, benchstat against v0.3.12) Known remaining cost versus v0.3.12: a bulk insert under a Report-mode duplicate rule with matching rows takes about 4-6% longer (memory unchanged), and a plain text-equality `WHERE` scan about 2-3%; both are tracked for v0.3.14.

- **Test daemon requests read each source once.** A warm `glade test serve` request re-read and re-hashed every captured Apex source and companion metadata file at each validation boundary when the file was saved inside the racily-clean window: on this release's request shape, 10 reads per source and 8 per companion per request. Each request now reads and hashes each file once and reuses that digest at its later boundaries, while a save between boundaries still changes the file's stat stamp and invalidates the captured snapshot. On a medium 100-class project measured right after a same-content save, one warm request fell from 28.3 ms to 22.1 ms. The executable digest is already remembered per process and on disk under the executable's stat stamp, so requests after the first add no binary hashing.

- **Language server name lookups.** Go-to-definition, references and rename resolve a symbol name through a name index built once per analysis generation instead of scanning every project symbol on each request. On a 2,500-class synthetic benchmark project, one lookup falls from about 535 µs to about 32 ns and a hit's allocations from 6 to 0. Results, including which of several same-named symbols wins, are unchanged.

- **Apex parsing and CLI startup.** The parser uses an updated native allocator and makes fewer calls while checking declarations. The SQLite driver and runtime are updated to reduce startup overhead on macOS.

- **Locale sorting startup.** The first root-locale SOQL text sort loads a prebuilt collation table, reducing first-use work while preserving the existing ordering.

- **Apex AST parsing.** Full syntax tree conversion visits named children directly and reuses node kinds within each parse, reducing allocations while preserving trees and diagnostics.

- **Redirected test startup.** `glade test` skips formatting the startup cache status when automatic progress is suppressed.

- **Wide test classes.** The test runner prepares sibling methods once per class and source file, then shares them with isolated test VMs. In a synthetic 256-method class, measured allocations fell from about 174 MB to 43 MB per run.

- **Repeated Apex matcher searches.** A matcher can reuse decoded input across repeated searches in the same transaction. In a 4,096-match benchmark, one transaction used about 6.3 MB instead of 174 MB and took 49–63 ms instead of 278–314 ms.

- **SOQL semi-joins.** Large ID-based semi-join and anti-join subqueries use a query-local membership set. On a 2,000-by-2,000 synthetic workload, the measured semi-join fell from about 278 ms to 3.6 ms while returning identical ordered results.

- **SOQL ID point queries.** In-memory ID equality queries filter physical record keys before evaluating and sorting matching rows. A synthetic 72-method Apex workload with 3,000 additional setup records fell from about 778 ms to 617 ms with identical results and governor counts.

- **API version parsing.** Parsing common version strings avoids a temporary allocation.

- **Setup advice after test failures.** Source and metadata scans reuse intermediate work when producing setup suggestions.

- **Visualforce page validation.** Large pages use a forward position cursor while checking presentation tags.

- **Language server schema analysis.** Scanning sources without schema field references and computing incremental digests now allocate less memory.

- **Semantic cache performance.** Warm test-daemon requests reuse the identity of an unchanged generation, and warm checks reuse the encoded semantic result for checksum verification and memory accounting. Cached results and diagnostics are unchanged.

- **Warm test daemon validation.** Request-local digest lookups avoid a redundant file metadata check on their first lookup. In a 1,531-class source-and-companion benchmark, allocations fell from about 61,270 to 55,150 per request-shaped validation.

- **Source positions in large Apex files.** Building the source-line index allocates its newline offsets once instead of growing the table repeatedly.

- **Lexical type resolution.** Resolving a type from the current execution context avoids allocating a temporary owner list.

- **Runtime value layout.** Values have a smaller in-memory layout while retaining the existing serialized field order.

- **Class lookup construction.** Building a class-name index uses less temporary memory for large test suites.

- **Child relationship descriptions.** Large schemas avoid preparing unrelated child objects when describing a parent, reducing work across test runs.

- **JSON parser memory.** Parsing and skipping a 65,537-byte numeric array allocated 23.42 MiB instead of 126.11 MiB in a local benchmark. Token storage is released at EOF while parser results remain unchanged.

- **JSON generator writes.** Building large JSON output avoids repeatedly copying the accumulated text.

- **Sharing policy lookups.** Class sharing checks avoid repeated class-name normalization while retaining the same inheritance and cycle handling.

- **Incremental semantic checks.** After a body edit, identifier boundaries avoid rechecking unrelated classes whose names or source contain the edited type name as part of a longer identifier. Semantic results remain unchanged.

- **Read-only persistent execution.** `glade exec --db` avoids rewriting the database when the reconciled state is unchanged.

- **Language server edits.** The language server reuses an edited syntax tree for open documents and falls back to a fresh parse when the document snapshot cannot be reused. On a synthetic 2,048-method file, the measured diagnostics parse path fell from 41–44 ms to 34–35 ms per edit, with identical results.

- **Test startup.** API 68 describe profiles and restricted picklist catalogs decode only the profiles and objects that are used.

- **Duplicate matching.** Scans can reuse match decisions for repeated values of required matching terms, reducing work on large sets while retaining the existing match results.

- **Debugger startup cache.** Stale snapshots are rejected using a small manifest before reading the cached runtime.

- **Test suite time.** The semantic reference-scanner tests reuse each offset's query result, the strict heap matrix and trigger tests reuse isolated setup, and the L12 browser checks run independent rows on two pages.

- **Language server references after saves.** Per-file word postings are reused across generations, with disk content still checked before excluding a file. On a 1,500-file synthetic workspace, the first reference query after an unrelated save measured 37–55 ms instead of 65–74 ms, with ordered results unchanged.

- **Standard object names.** Repeated catalog-wide schema lookups reuse exact standard-object spellings instead of repeatedly evicting them from the bounded name memo.

- **Repeated field scans and diagnostics.** Reuse literal matches within runtime field inference and compiled test bodies while selecting native diagnostic text. In focused synthetic benchmarks, the repeated diagnostic case used 143 allocations instead of about 2,171, and the large field scan used 34,315 instead of about 35,540.

- **Incremental frontend edits.** Reuse captured source and sidecar digests for compatibility and edit discovery while retaining live generation checks. In a synthetic 1,500-class project with sidecars, allocations fell from about 266,000 to 230,000 per edit.

- **Platform symbol memory.** Excluded platform types reserve a full symbol only when first accessed, reducing retained startup heap.

- **Nested enum lookup in test runtimes.** Cloned runtimes reuse an unchanged frozen class index. Runtimes with later registrations or other class-map writes use a full index.

- **Built-in calls.** Repeated calls avoid redundant normalization for canonical built-in names while retaining runtime precedence checks.

- **Scalar object describes.** Direct scalar reads from object type describes avoid copying the describe root when it cannot escape. On a synthetic object with 64 generated fields, a warm read used 272 bytes and 17 allocations instead of 14,112 bytes and 90 allocations.

- **Test org setup.** Already-prepared standard object templates avoid a redundant preparation pass when building a test org.

- **macOS file watching.** Local projects with one source root use a recursive event stream to reduce open file descriptors. Pending changes are delivered even when excluded directories remain busy. Complex scopes and linked files retain a fallback that continues to detect changes.

- **Bulk duplicate matching.** Required custom matching terms reuse candidate groups across a bulk operation, including Last Name match keys, while preserving the existing scores, access checks and outcomes.

- **Partner Lead sharing.** When two live non-owner shares rule out the captured single-share policy, repeated Lead visibility checks reuse their lookup keys and verify both current rows. Public Lead reads skip the share scan when the reader owns the Lead or its owner and creator differ. A fixed-reader pass evaluates the Partner sharing policy once.

### CI

- **Declared resource contracts for the race routes.** The gladecli parallel-route test (`TestRunTestMemoryLimitsParallelMethodAndClassRoutes`) now states its requirement up front: two tests in flight needs two processors, because the runner caps simultaneous test execution owners at `GOMAXPROCS`, so the early race route (one processor) reports the shortfall as a declared, summary-accepted skip instead of failing its overlap assertion — normal lanes, which run with two processors, still run and enforce the overlap. The storage stub-reference allocation budget (`TestStandardStubReferenceFieldsAllocationBudget`) keeps its no-full-decode assertion under the race detector but enforces its one-third byte budget in normal builds only, since race instrumentation inflates the lookup's many small allocations far more than the full decode's buffers (the race lane measured 18,082,104 of 52,252,216 bytes, about 34.61%).

- **Shared repository-guard scans and a per-blob record store.** `internal/repoguard` now decodes each tracked asset once and feeds every decoded member to both public-data rulesets, parses each in-scope working-tree Go file once for the cookie-sink review and the record-write funnel, and stores each file's public-data findings under the git blob hash of its content and the ruleset version — one JSON store under the Go build cache, which the CI lanes already persist, falling back to a full scan when it is missing or corrupt. Unchanged files are therefore not rescanned across runs; files without a record (new, modified, or after a ruleset bump) are scanned on a bounded worker pool following GOMAXPROCS. The ruleset version is no longer a manual constant: it is derived at test time as a SHA-256 over every Go source of the guard package — the rules, matchers, normalizers, name tables and the asset decoder all live there — plus the running Go toolchain, so editing any of them always invalidates stored records instead of silently keeping cached 'clean' records suppressing the new ruleset's findings, and a warm store built under one version is never read under another. Findings, categories, line locations and redaction are unchanged: warm scans are asserted identical to the uncached engine, and regressions catch violations in a newly added file, a modified file and inside a compressed member with a warm store, and rescan after a ruleset change. On one machine at GOMAXPROCS=2 the package fell from 606.7s mean to 322.4s cold and 27.2s warm, with a warm run's matching CPU at 20.2s against 589.5s before; the scanning the pool parallelizes is a larger share under the race detector, where this package's public-data scan has hit the hour limit.

- **Transitive affected-test selection.** The fast PR lane now selects the changed Go packages plus every package that transitively imports them, walking reverse production, internal-test and external-test import edges to a fixed point instead of stopping at direct importers, so an `internal/apexversion` change also runs `internal/vm` and `internal/apextest`. A changed path in the nested Apex parser module selects the root packages that import the parser and their consumers, a path that no longer maps to a package (deleted, renamed or removed) still selects the full set like `go.mod`, `go.sum` and other unowned inputs, and a malformed package graph or lane manifest fails the selection instead of producing an empty one.

- **Leak-scan hardening.** `scripts/leak-scan.sh` now fails when `LEAK_SCAN_DENYLIST` has no entries, so a missing secret cannot silently disable the private-name check; only fork pull requests, which cannot see repository secrets, pass `LEAK_SCAN_ALLOW_EMPTY_DENYLIST=1` and skip the denylist with a warning while the path checks still run. The new `scripts/leak-scan-commits.sh A..B` scans every commit of a range on its own and names the commit with a finding, for release checks.

- **Shorter ordinary PR CI.** The repository guard batch (CLI build, repoguard, scripts tests and the vendored-parser check) moved from PR worker 22, which ran it after its own selection and made that worker the ~30-minute long tail, to a dedicated `pr-guards` worker that starts immediately and is required by `Required CI`. The VM, CLI and sema shards of the fast PR lane now plan from the same shared duration-history artifacts the full suite uses, and workers 12-23 split the remaining packages by the measured per-package durations recorded in `scripts/ci-package-lanes.json` (`storage` 370 s, `lwcbrowser` 124 s and the rest of the train measurement) instead of by list position, so the memory-heavy packages never share a worker. The selected test inventory and the required check name are unchanged.

- **Race prerequisites for the LWC compiler and runtime routes.** The nightly Race workflow now installs Node, the vendored LWC compiler toolchain, the lwcruntime browser dependencies and Chromium for the `internal/lwc` and `internal/lwcruntime` generic routes, which previously stopped before their tests ran (`TestStandardFieldPolicyConfiguredLWCSchemaImportRoutes` could not find the LWC compiler, and `TestBrowserRuntimeSuite` reported a missing source checkout that root validation could not pass without it). Pure-Go routes still skip browser setup, and the scripts tests now pin which packages each prerequisite route must cover.

- **PR pool workers balance against their dedicated load.** The fast PR lane's pool balancer now seeds each pool worker's load with the measured seconds of the dedicated route it already runs when that route's package is selected — the VM shards on workers 12-15, CLI shards on 16-19, sema shards on 20-21 and worker 22's CLI doctor authority, all measured in the PR 253 `Required CI` run — before placing the remaining packages longest-first onto the least total load. The heaviest pool package (`storage`, 370 s) no longer stacks on the worker that also carries VM shard 0 (717 s), the 24m18s tail of that run; a manifest whose dedicated table is missing, out of range or otherwise invalid fails the assignment instead of silently ignoring the dedicated work.

- **Test-only changes select only their own package.** The fast PR lane's selector now classifies each changed Go file before walking importers: a changed `*_test.go` file directly in a package directory compiles only into that package's own test binary — the internal test package or the external `<P>_test` package — so it selects that package alone instead of every transitive consumer; a sema test-only change that used to select 49 of 79 packages and launch all 45 workers now selects only `internal/sema`. Production files keep the transitive reverse-import walk, including a test helper package's production files that other packages' tests import and testdata under a package, whatever the file is named; a `*_test.go` path below a non-package directory such as testdata keeps that walk too, and a nested parser module test file selects nothing, because no root lane executes parser packages while the `pr-guards` worker runs the parser module's own tests whenever any parser path changes. A path outside every package still selects the full set.

- **Race runs only concurrent coverage nightly, with a weekly full backstop.** The nightly Race workflow is five jobs instead of about 74: every package outside the six conformance-heavy ones and the browser set whole in two halves; the packages whose tests drive Node, the vendored LWC toolchain and Playwright (`internal/lwc`, `internal/lwcbrowser`, `internal/lwcruntime`) whole, with those prerequisites installed the way the weekly browser routes do; the concurrency-bearing packages (`storage`, `sema`, `gladehome`, `playground`, `testdaemon`) whole; the concurrency-named tests of the big six plus the repoguard scan-cache tests, which run with Node and the vendored LWC compiler because the matched `internal/server` tests serve compiled Lightning modules and would otherwise skip every night (no matched test drives Playwright, so that job installs no browser); and a fixed 1-in-25 sample of apextest and vm conformance chosen at run time by `scripts/ci-race-sample.py` from `go test -list`, the packages' checked-in normal durations and their own `t.Parallel()` tests — so parallel conformance subtests, where the dml activity-refresh race appeared, stay under the detector. A weekly Sunday backstop runs every package whole, one job per big package (split by test-name initial if one outgrows its 330-minute timeout) and one for the rest. The plan job, duration histories, hash-bound manifests, shard evidence and aggregate jobs are gone, along with `scripts/ci-race-*` and their tests (about 5.6k lines); `go test`'s exit status is the verdict. The real race the old runs found — the package-level activity-refresh scan counter in `internal/dml/task_priority.go` — is now atomic, with a concurrent test in `internal/dml`, and the allocation-budget and public-database tests that only failed under race instrumentation state their per-build contracts.

- **PR race pilot.** Pull requests select affected concurrency-bearing packages and run their concurrency-named tests under the race detector. This pilot uses heuristic selection; nightly race coverage and the weekly full backstop remain in place.

- **CI tree receipts.** A main push can reuse a train pull request’s full CI coverage when its receipt, trusted workflow, merge parents and tree match. Missing or incomplete proof runs the full push checks. Push leak scanning and history maintenance still run, and releases require exact-SHA push CI.

- **Lean PR workers.** The PR lane starts only workers with selected tests, and installs browser dependencies only on workers that need them.

- **PR CI path selection.** Documentation, site and editor-extension changes avoid unrelated Go test suites; site changes run the site checks, and Playwright installer changes run Browser checks.

### Flow

- **Batched Apex action faults and refires.** Record-triggered Flows that call an Apex action over a batch report the captured fault row indices, formula precedence and update-trigger refire behavior.

<a name="v0312"></a>

## v0.3.12 - 2026-11-18

v0.3.12 adds captured behavior for feature-enabled scratch orgs, API 68.0 (Winter '27) Apex and the local LWC shell, test-runner surfaces, code coverage, `hashCode`, dates before 1583, typed flow merges, default query order, regular expressions, and standard and custom duplicate matching. Permission sets assigned to the running user inside a test now behave as in Salesforce, `@TestSetup` runs the async work it enqueues, and numeric results match on macOS arm64 and Linux amd64.

### Upgrade notes

- **Caches.** The semantic, platform and test-runtime caches carry new versions (`sema-v94`, `salesforce-platform-v74`, `apextest-runtime-v44`), and the debugger's project cache moves to version 22. The first run after upgrading rebuilds them.
- **Permission sets assigned in a test.** A permission set that a test assigns to the running user now grants nothing outside `System.runAs`. Wrap the code that needs the grant in `System.runAs(new User(Id = UserInfo.getUserId()))`, or deploy a profile grant. See the permission set entries below.
- **Global describe is read-only.** `put`, `putAll` and `remove` directly on `Schema.getGlobalDescribe()` now throw an uncatchable `System.FinalException: Collection is read-only`, as in Salesforce. Code that edited the map in place must copy it first (`new Map<String, Schema.SObjectType>(Schema.getGlobalDescribe())`, or `clone()`). See the key set entry below.
- **Typed flow merges follow the locale.** A flow String assignment that merges a Number, Date or Boolean resource now renders it by the running user's locale for the 19 captured locales. Flow text built from such merges can change for those users. See the typed flow merge entry below.
- **Default order and text writes.** An Account query filtered only by `Name LIKE 'prefix%'` returns ascending Name order without ORDER BY, and plain Text writes trim tabs. See the default order entry below.
- **`@TestSetup` work and failures.** A Queueable, `@future` call, batch or scheduled job enqueued in `@TestSetup` now runs at the end of setup, so tests that relied on the work never running may fail. An exception in `@TestSetup` fails every test method of the class.

### Changes

- **Feature-enabled orgs.** A project whose scratch definition lists `PlatformEncryption` runs the EC key pair, `ES256`, `ES384` and `ES512` sign and verify, `Crypto.parseJwe` and the nine-argument JWE `Crypto.encrypt` and `Crypto.decrypt` as captured (key sizes, token sizes and error text). A project that lists `ApexIntegrationTests` deploys `@IntegrationTest`, `@BeforeClass` and `@TearDown`; `glade test` runs each `@IntegrationTest` method with the `@BeforeClass` data visible and `@TearDown` after each passing method (a product-path test covers this; `@BeforeClass` is setup only in an `@IntegrationTest` class). Of 41 second-pass rows, 34 are replayed (2 partial) and 7 elastic rows are inventory only. The 2 partial rows, `INTEGRATION-RUN-67` and `-68`, match only with the `COUNT` and `STATIC` values masked: the fixture `COUNT` is org history, and native shares the `@BeforeClass` static with the first method only. Known gap: glade runs `@TearDown` inside the test's transaction, while native gives it its own limits. Orgs without those features keep the feature-off behavior below. Elastic Apex executions and managed-package namespace collisions are not modeled, and Data Cloud cursor execution is not modeled (the `Limits` Data Cloud getters return the captured values, see the API 68.0 entry).

- **Test-runner surfaces.** Captured rows at API 62.0 and 67.0: `EventBus.fail()` discards the platform events pending at the call; an unmapped `MultiStaticResourceCalloutMock` endpoint throws a catchable `NullPointerException`, an unconfigured `StaticResourceCalloutMock` answers 200 with status `OK`, and `Test.setMock(HttpCalloutMock.class, ...)` refuses a source class that does not implement `HttpCalloutMock`; `Test.loadData` raises a `StringException` for a bad number, keeps a space-only cell distinct from a blank and takes Ids in an Id column; a custom setting instance with no row applies no field defaults and a scale-zero Number setting field keeps its stored text; a sum, minimum or maximum roll-up over a Number field carries its scale (`60.00`); `Test.createStub` refuses a `Database.Batchable` class; and a batch `finish` that calls an `@future` method in a test fails with an uncatchable limit exception. `WebServiceMock` mismatches and Currency or Percent roll-ups keep earlier behavior.

- **Default order and text writes.** An Account query whose whole WHERE clause is a `Name LIKE 'prefix%'` filter returns rows in ascending Name order without ORDER BY, and an Account-to-Contacts child subquery whose whole WHERE clause is a `LastName LIKE 'prefix%'` filter returns descending LastName, as captured. Other shapes keep Id order. Plain Text writes trim tabs as well as spaces, and a tab-only value becomes null. A zero Decimal with scale 7 or more prints in exponent form (`0E-7`), and captured `Double.format`, Decimal division and long `Decimal.valueOf` rows match. `ORDER BY` resolves each sort value once per record. On 10,000 Account rows, sort time fell from 128 ms to 20 ms for `ORDER BY Name`, from 150 ms to 33 ms for `ORDER BY Active, Name`, from 117 ms to 11 ms for `ORDER BY Name LIMIT 50` and from 26.5 ms to 19.9 ms for `ORDER BY Name DESC`. See [KNOWN_GAPS.md](KNOWN_GAPS.md) for the unfitted shapes.

- **Roll-up timing, trigger depth, describe order and GROUP BY.** A child after-trigger reads the parent roll-up (COUNT, SUM, MIN, MAX, filtered) as it stood before the statement, on insert, update, delete and undelete, single and bulk; the recalculated value is visible once the statement returns. The depth-16 trigger failure unwinds every nested activation: no Apex catch in an inner trigger sees it, the DML statement in the outermost trigger raises the catchable `DmlException` (or the failed `SaveResult` for a partial call) at its own line, and the caller's `Limits` DML and query counters drop the aborted chain. A roll-up change lands when its statement finishes, so a nested statement's trigger reads the value without the enclosing statement's change, then the enclosing trigger reads it with the inner change. After an insert, updating the same record with its unchanged non-reparentable master-detail value no longer fails at 67.0. `GROUP BY` on a custom Number, Currency or Percent field raises `System.UnexpectedException: field '<name>' can not be grouped in a query call`. A custom object's `fields.getMap().keySet()` lists the nine system fields in platform order and then the custom fields. `ORDER BY` over 600 punctuation, digit and letter names already matched the captured permutation. Without `ORDER BY`, rows inserted in separate transactions come back in an order that differs between orgs, so Glade keeps Id order there. The `GROUP BY` group order, the Account field map order and the global describe order repeat natively but are not fitted; a default-mode update of a record hidden by sharing keeps its earlier status codes where the native rows and Glade's existing rows disagree on the record's origin. A mixed upsert fires each parent's after-update trigger once per group whose children it owns and whose roll-up the group changes, with the new record holding the landed COUNT, SUM, MAX and MIN values and the old record the values before; Trigger.new and Trigger.old read the held COUNT and SUM. A SOQL query passed as a single-row argument to a static method inside a concatenation no longer fails the native overload check. Known limits: the anonymous-block master-detail exemption also matches record-triggered flow and process DML, which has no class, stack or trigger and has no captured row; the `runAs` sharing rule is captured at 62.0, 66.0 and 67.0 only, and that code called from the block keeps its own sharing declaration is inferred. Whether record-triggered flows and workflow read the frozen or the fresh roll-up is not captured.

- **Map key sets and the global describe.** Captured rows at API 62.0 and 67.0. `remove`, `clear`, `removeAll` and `retainAll` on a map's key set write through to that map and its local, static, field and parameter aliases, and a saved key set sees the change; a second holder and a fresh `Schema.getGlobalDescribe()` are unchanged. `put`, `putAll` and `remove` directly on `Schema.getGlobalDescribe()`, typed or chained, now throw an uncatchable `System.FinalException: Collection is read-only` for any key, as on Salesforce. Code that edited the map in place must copy it first (`clone()` or `new Map<String, Schema.SObjectType>(...)`). `clear()` empties only that holder, and a `clone()` stays writable. `Map.deepClone()` runs only on a map whose values are SObjects; on any other map, the global describe included, Glade raises the native compile message `Operation only applies to SObject value map types` when the call runs.

- **Company Name duplicate matching.** Two parenthesis forms on one two-word base whose one-word suffixes start with a vowel and differ only in that letter (`(East)`/`(Oast)`) now report match confidence 100, as captured for E, O and U; the match verdict is unchanged.

- **ConnectApi `setTest` test doubles.** ConnectApi stays unsupported. Only the documented `setTest*` test doubles are recorded locally for `@IsTest` code: a registered `ConnectApi.ChatterFeeds.getFeedElementsFromFeed` result is matched by exact overload and argument values, now also in `@IsTest(SeeAllData=true)` classes. The getter validates `subjectId` first (`Parameter required` for null, `Illegal value` for a malformed id; `'me'` stays distinct from the user id). No ConnectApi service runs in glade; creating a favorite and moderation reads are not covered.

- **API 68.0 (Winter '27) captured behavior.** `Database.QueryOptions` and its builder, and SOQL `SET OPTIONS :bind` (null bind and wrong bind type errors; only `withDataspace('default')` and `withHonorEmptyStrings(true)` on Account run, and other options, including `explicitNamespace`, stay unsupported). `Limits` Data Cloud cursor, cursor-row and flex-credit getters at 67.0 and later return the captured values for an org without Data Cloud (usage 0, 50 cursors, 50,000,000 cursor rows, flex-credit cap 2147483647), and the pagination cursor counters at 62.0. Data Cloud cursors themselves are not modeled. In an org without the `PlatformEncryption` scratch feature, the EC key and JWE `Crypto` methods raise the captured `SecurityException`; `System.JweToken` constructs and prints as captured. A UserMode Flow saved below API 68 is a deploy error, and a UserMode Flow started from Apex skips records the running user cannot see. With `enableKeepManualSharesOnTransfer` off, an Account owner change removes its manual shares. `@IntegrationTest` without the `ApexIntegrationTests` feature, `SF_Archive.ArchiverAccessorResponse` and an inline Account sharing reason report the captured deploy problems, and a class saved at API 19.0 gets the retirement warning.

- **Standard and custom duplicate matching, residual fits.** The standard Contact and Lead rules score a phone line difference at item 91 (country digit `1` on both numbers) or 88 and report the mean with the rule's exact items, one of which is a first name the name dictionary lists: 96 and 97, one point more with such a first name or with the country digit. The standard surname item finds `Kovalski`/`Kowalski`, `Smyth`/`Smiht`, `Smth`/`Smiht`, `Garsia`/`Gracia` and `Kowalsky`/`Kowalczyk` through the Metaphone 3 key and a raw keyboard score with floors of 93 (one length) and 91 with 93 at the best position of the extra letter (one letter apart). A custom Title item matches a single-letter title such as `A B C` to a title with a word starting with one of its letters, the article `A` aside, at 93, 89 or 88 by word count. Company Name matching no longer matches 33 captured non-matches: long glued-digit runs against short ones, a base that extends the other with another qualifier, the same unlisted qualifier across a dash and a parenthesis, a spaced slash against a parenthesis on a base under 12 letters, and a plain `West`/`East` pair on a two-letter first word. New native panels (`fuzzy_residual_panels`) pin the pairs Glade still misses.

- **Permission sets assigned to the running user in a test.** A permission set that a test, a `@TestSetup` method or code they call assigns to the running user grants nothing outside `System.runAs`, as in Salesforce (APIs 62.0 and 67.0, field and custom permissions). A `runAs` block entered after the assignment applies it until the block ends; the block that makes the assignment does not see it. Another user's `runAs` block, asynchronous jobs another user started and `glade.yml` `test.permissionSets` keep the immediate grant. Test classes that relied on the earlier behavior now need `System.runAs(new User(Id = UserInfo.getUserId()))` around the code that uses the grant, or a deployed profile grant. Explicit `insert as user` by the administrator below API 62.0 now needs a field grant, and a user-mode field-denial exception reports `System.DmlException` when uncaught. An upsert, a list insert with the assignment last, and Queueable, `@future` and Batch jobs the test starts run as the test user, and `Version` runAs hide a test-made self assignment like an insert. A Flow `$Permission` formula, a partial `Approval.lock` (`MIXED_DML_OPERATION`) and `UserRecordAccess` follow the captured rows.

- **Apex surface rows.** Captured rows at API 62.0 and 67.0 now drive `String.format` with an unmatched brace, `String.join` with a null separator, `Time` text, `formatLong` in more locales and half-hour offsets, the Adelaide, Auckland and Kathmandu time zones and the DST overlap choice, `Date.parse` for `en_GB` and the captured `ja_JP` shape, several `JSON` edge cases, `AsyncInfo` diagnostics, and callouts from a Queueable or a Finalizer. Rows outside these shapes keep their earlier behavior.

- **`hashCode` values.** Captured rows at API 62.0 and 67.0 drive `hashCode` for an SObject (the sum of each assigned field name's hash XOR its value's hash), Decimal (as a Double alone, and with its scale inside a List, Set or SObject field, using a queried field's declared scale), Id (its 18-character text), Date, Datetime (including the term that depends on the user locale's first day of week and minimal days, which a Datetime keeps from the locale it was built under, so its hash survives a `runAs` boundary), Time, Integer, and child and parent relationship values on an SObject. An empty child list hashes the same as an absent one, so such records also compare equal and dedupe together in a Set or Map. Double `+0.0` and `-0.0` hash differently, alone and inside a List, Set or Map.

- **Dates before 1583.** Date and Datetime follow the Julian and Gregorian hybrid calendar in builders, readers, text, `format()`, `formatLong`, hashes, `addMonths` and `addYears`, with the captured zone offsets before 2008. `Date.parse` and `Datetime.parse` read no date before 1700. Insert enforces the DateTime field range and Percent and Number integer overflow, and `List<Decimal>` equality compares scale, as captured.

- **Typed flow merges.** A flow String assignment that merges a Number, Date or Boolean resource renders it as native does by the running user's locale, for 19 captured locales (a blank or uncaptured locale keeps the earlier text). Merges into a non-String variable are compile errors only for the captured shapes: a Number, Boolean or Date resource into a variable of the same type, and a Number formula into a Number variable, for every captured Number scale pair from 0 to 17. A target with scale above 17 or no declared scale, and other pairings, compile as before.

- **Numeric results match across architectures.** Floating-point products in Apex math, SOQL and duplicate-matching scores are no longer fused into one multiply-add on arm64, so macOS arm64 and Linux amd64 return the same bits. Duplicate match results with equal shown confidence sort by creation order, as captured natively at API 62.0 and 67.0.

- **Street duplicate matching.** Street names with a spelled hundred follow a single-digit multiplier, and ordinal-first and hundred shapes outside the captured rows keep their earlier scores.

- **API 68 LWC base components.** The local LWC shell follows captured API 68 behavior: toasts from `ShowToastEvent` and `lightning/toast` carry the captured roles, live regions and Close buttons, and dismiss after the measured durations; `lightning-input` date, time and datetime read typed times, report invalid input on the time half, label the date and time parts and link help text through `aria-describedby`; the date picker button carries its assistive text; and `lightning-tabset` moves tabs that do not fit into the More menu as captured. The time format message follows release 68 text at saved API 67.0 and later.

- **Exception constructors on platform stubs.** Exception constructors on project-linked platform stubs keep their message and cause for every constructor shape.

- **Apex code coverage.** `glade test --code-coverage` records which lines of each class and trigger the tests ran, per test and for the run, with the executable lines, carried per-test rows, unions and percentages Salesforce reports (`sf apex run test --code-coverage` at APIs 62.0 and 67.0). `--coverage-gate RunLocalTests|RunSpecifiedTests` applies the deployment coverage rule and fails the run when it is not met; RunLocalTests needs every local test and refuses selectors and shards. `--synchronous` lists every trigger in every test's rows, as a synchronous sf run does; the default follows an asynchronous run. JSON, the console summary and JUnit properties carry the result, from the local route, the daemon and a test server alike. Runs without the flag are unchanged. See `docs/CODE_COVERAGE.md` for the rules and known gaps.

- **Async work enqueued in `@TestSetup` runs.** A Queueable, `@future` call, batch or scheduled job enqueued in `@TestSetup` now runs at the end of setup, as Salesforce runs it, so its records are in every test method's data, and the test methods' Queueable, future and async-call limits start from the setup's counts. A setup whose job throws, or whose Queueable chains another (`Maximum stack depth has been reached.`), fails every test method with that exception. Scheduled Apex queued in setup and a Queueable that a setup batch's `finish()` enqueues run too; a platform event published in setup and change data capture from setup DML are not delivered before the tests, as in Salesforce. Tests that relied on the work never running may now fail.

- **`@TestSetup` failures.** An exception in a `@TestSetup` method fails every test method of the class with the setup exception, as native test runs report it.

- **Every selected test method runs in long-lived processes.** In the test daemon, the test server and watch loops, a whole-class run after a single-method run of the same class reported its other methods as passed without running them. Those methods now run and may fail. One-shot `glade test` runs, the usual CI shape, were not affected. A test whose invocation is missing now fails as a runner error instead of passing.

- **Same-named test classes from two package directories.** Each runs in its own group with its own custom metadata and only its own `@TestSetup`; before, the second class used the first class's org and ran both setups.

- **Apex regular expressions follow Java.** `Pattern` and `Matcher` validate patterns with Java's syntax rules and error text, read numeric escapes, `\p{...}` property names, `\N{name}` (Unicode 15.0 names), `(?x)` comments and whitespace, extended-flag classes, Java case folding, line terminators and the ASCII word boundary as Java does, and report `hitEnd`, `requireEnd` and stack overflow like the platform. Replacement strings and null arguments follow Java. Captured native rows at API 62.0 and 67.0 back each rule.

### Performance

- **Custom duplicate matching.** A custom matching rule reads its candidate side once per scan and scores an item only while the filter can still change, so bulk inserts under fuzzy rules run faster. Match outcomes are unchanged.

- **Growing Sets and static collections.** Adding to a Set of numbers, SObjects or other non-String, non-Id elements no longer copies the whole Set on each add, and a static List or Set of scalars no longer rescans every element after each change. 6,000 adds to a Set<Integer> took about 2.3 s and now take about 50 ms; a test whose helper grows a static Set and List once per call, 6,000 times, used 79% fewer instructions. Results are unchanged.

- **Strict-mode heap checks.** With `--limit-mode strict`, `Math.mod`, `abs`, `min`, `max`, `floor`, `ceil`, `round` and `signum`, `size()` and `isEmpty()` on a local collection, `String` length and blank checks, field reads, local Map puts, enhanced-for variables and loop-variable rebinds no longer force a full heap walk. Heap counts and limit errors are unchanged.

- **Default Name LIKE order and Decimal division.** The default-order Account `Name LIKE` query reads each value once and skips the extra record copy, and a terminating Decimal quotient finds its scale from the divisor's factors. Results are unchanged.

- **Set equality and `retainAll`/`removeAll`.** Set equality, `retainAll` and `removeAll` bucket scalar, Double and SObject elements by key instead of comparing every pair, and the Set Decimal scale check runs in linear time. Results are unchanged.

<a name="v0311"></a>

## v0.3.11 - 2026-11-16

v0.3.11 brings user-mode DML and field access under `System.runAs` closer to Salesforce, extends custom duplicate matching for street, title, company and name rules, and matches more captured governor-limit, SOSL and Apex release-note behavior. The debugger starts from a consistent set of project files, and test runs reuse unchanged Visualforce input digests.

### Upgrade notes

- **Caches.** The semantic, platform and test-runtime caches carry new versions (`sema-v93`, `salesforce-platform-v73`, `apextest-runtime-v43`). The first run after upgrading rebuilds them.
- **Master-detail updates at API 67.0.** Under the default user mode, `update` now fails for a record that carries a non-reparentable master-detail field, even when the value is unchanged. `update as system` is not affected. See the Apex release-note gates entry below.

### Changes

- **Access modes under `System.runAs`.** Captured explicit `USER_MODE` DML on a readable object without the operation's permission now raises `DML operation <OP> not allowed` (or the field-access `DmlException` for upsert) and returns failed rows for partial Database calls. User-mode DML on a record hidden by sharing reports the platform's row error instead of a `SecurityException`. Each `runAs(User)` block counts one DML statement. Captured `COUNT()` queries on unreadable objects, clause and `AccessLevel` conflicts, `stripInaccessible` root and relationship results, user-mode undelete without the delete permission, inherited sharing in Batchable, `@future` and finalizer callbacks, and `Search.suggest` in tests follow native rows. User-mode DML on an inaccessible custom field raises `DmlException` from source API 55.0.

- **User-mode field access.** Test-runner DML reports inaccessible custom fields on standard objects as captured, including partial inserts with scoped permission sets. API 67 default-mode administrator DML and dynamic queries honor captured access to newly deployed Account Text fields.

- Default Developer eager orgs omit three standard objects whose absence was observed in native lookup and query results.

- **Debugger startup checks a consistent set of project inputs.** A cold `glade dap` start now builds its org, runtime and startup cache entry from one set of observed project files, including optional files found absent and directory listings. If a file changes while the debugger starts, Glade rebuilds, up to three times. When the project is still changing after the third build, the debugger stops with a message naming the file instead of starting from a mix of old and new files. Finder files and common editor temporary files do not trigger rebuilds where they are not project inputs. Startup cache entries from earlier releases are rebuilt once.

- **Visualforce test startup.** Test runs keep the digests of unchanged Visualforce input files in the project's test cache and reuse them on the next run. A missing, damaged or untrusted cache file is ignored and rebuilt, and the disk cache setting that turns off the runtime cache also turns this one off.

- **Custom duplicate matching.** Fuzzy street and title matching covers additional captured cases at APIs 62.0 and 67.0. Some variants and confidence scores remain unmatched; see the duplicate matching guide for the measured limits.

- **Line-break errors.** Apex reports the captured line-break errors beside a receiver dot in more places: loop, do-while, else-if and switch headers, member headers of nested classes, local methods in anonymous code, and trigger loops. Only the captured forms change; other code keeps its earlier diagnostics.

- **Duplicate rule match keys.** Match keys follow the matching rule. A custom rule that pairs a fuzzy First Name with a fuzzy Last Name keys the first name on its initial, and the standard Contact and Lead rules score both names without a key when the email addresses agree, so initials, phonetic first names and spaced surnames such as `Mc Allen` now match as they do in Salesforce.

- **Custom First Name initials.** A custom First Name fuzzy rule no longer matches a single initial against a short one-word name (for example T and Ty) where Salesforce does not; the alias key follows the first word of a longer name, and a lone initial finds a longer name as captured. This fixes the v0.3.10 known issue.

- **Duplicate matching, Title and First Name.** Fuzzy Title matching covers word order, stop words, punctuation and word subsets from native panels, and the First Name Name Variant table gains the pairs those panels confirm (`docs/DUPLICATE_FUZZY_MATCHING.md`).

- **Company duplicate matching.** Custom Company Name rules score numbered names and glued digit runs, first words that differ past the match key, selected legal suffixes, hyphen joins and trailing qualifiers with captured directional confidences.

- **Custom street matching.** Fuzzy Street rules follow four native captures at APIs 62.0 and 67.0: the match key (number and name, street words such as Park or Plaza left out), a match at edit similarity 87 whatever the section score, line breaks, number signs, hyphens, letters and directionals after the number, PO boxes, leading suites and number words. Standard rules are unchanged.

- **Duplicate matching.** Between two plain ASCII values, City rules count inner spaces as typed. Custom ZIP rules also split the code at a period or slash. The standard Account rule accepts the captured ZIP extension shapes, and its ZIP item matches a value that is not a ZIP code only as typed.

- Custom Last Name duplicate matching recognizes more names with multiple keyboard substitutions or trailing characters, based on native captures.

- **Governor limits and SOSL match more captured behavior.** Limit exhaustion text, `Limits.getFindSimilarCalls`, the savepoint and `System.runAs` counters, test-boundary savepoints, the trigger depth failure, async aggregate and finalizer caps, SOSL wildcard, escape and `NAME FIELDS` matching, and the `WITH SPELL_CORRECTION`, `WITH SNIPPET(target_length)` and `WITH METADATA` clauses follow native rows at APIs 62.0 and 67.0. Other wildcard shapes and `WITH NETWORK` still report that they are unsupported, and a nested subquery in a SOSL `WHERE` clause is still rejected.

- **Duplicate rule behavior.** `Datacloud.MatchRecord.getFieldDiffs()` lists the compared fields as Same, Different or Null for the builtin Account, Contact and Lead rules and for custom rules of Exact items. `FindDuplicates` and `FindDuplicatesByIds` throw a `HandledException` for a custom object with no active duplicate rule, and for Opportunity by id. Exact items compare the first 99 characters. A custom rule's `objectMapping` matches another object's fields. An Exact MatchBlanks item gates updates when its value changes. Allow+Report commits one record set for records that match each other and records an update into a match for such a rule. Within a set, Glade lists the matches enforcement found first and then the records inserted earlier by the same statement; this order is a design choice, because no native row pins the order inside a set. A record inserted as an allowed duplicate is compared with its insert-time values when it is updated again in the same transaction, so moving back to them saves, as it does natively. Other records keep the stored-value comparison, which no native row covers. An empty custom-object result reports a stable 01I id as its entity type, as the platform reports the object's definition id. The fuzzy confidence scores behind some field differences are not modeled yet.

- **Apex release-note gates.** Captured rows now drive several API 62 to 67 behaviors: exception JSON stops at API 63, scheduled jobs pause and resume, multiline strings strip common indentation and read escapes, `String.template` follows the platform messages, Shift-JIS and Windows-31J are separate charsets, `getRelationshipOrder` answers for standard master-detail fields, updates that carry a non-reparentable master follow the API 63 and user-mode rules, nested child subqueries count at every depth, exception classes may override `equals` and `hashCode`, and `OrgLimits` no longer lists the elastic async entries that a default org does not have. At API 67.0 this includes a user-visible change: under the default user mode, `update` fails for a record that carries a non-reparentable master-detail field, even when the value is unchanged (for example a queried record that selected the field, or a record updated right after its insert); `update as system` is not affected. Some rows stay unmatched; see `internal/apextest/apex_release_gates_native_conformance_test.go`.

### Performance

- **Strict-mode list building runs in linear time.** With `--limit-mode strict`, a loop that adds records or scalars to a local list no longer re-measures the whole heap after every statement, so building 10,000 records takes about as long as in permissive mode instead of growing with the square of the list size. The heap count, the statement where a heap LimitException is thrown and its message are unchanged. A loop whose body calls methods or reads fields still takes the full heap walk.

### Release validation

- The release candidate passed real-project comparison gates with no new outcomes against v0.3.10, and all eight paired shards passed with no additions.
- Captured behavior is covered by the access-mode, duplicate matching, governor-limit, SOSL and Apex release-gate conformance tests in `internal/apextest`, `internal/dml`, `internal/sema` and `internal/vm`.
- Archives support macOS and Linux on amd64 and arm64. See [installation and checksum verification](INSTALL.md#manual-install) for the archive and `SHA256SUMS.txt` instructions.

<a name="v0310"></a>

## v0.3.10 - 2026-11-15

v0.3.10 improves Apex compatibility, language server diagnostics, debugger responsiveness, and test startup and memory use.

### Upgrade notes

- **Caches.** The semantic, platform and test-runtime caches carry new versions (`sema-v90`, `salesforce-platform-v71`, `apextest-runtime-v40`). The first run after upgrading rebuilds them.

### Changes

- Apex reports captured receiver and type-name trivia errors in anonymous code, classes, and triggers at API versions 62 through 67. It also rejects vertical tabs beside dots in the captured anonymous call forms.

- **Debugger responsiveness.** Large variable previews now limit rendering work, and a test launch can reuse the project index immediately after the first debug launch.

- **Async test ordering.** Eligible Future, Queueable, Batch Apex and scheduled work follows the captured stopTest ordering.

- **Language server refresh.** Diagnostics follow unsaved edits and retry after project refreshes. Deleted files leave the index, hover starts analysis when needed, and closed files with syntax errors publish parse diagnostics while other files retain the last good semantic view. External changes refresh through watched files or on save. Reference searches detect edits with unchanged metadata, and stale semantic diagnostics are not republished. Client responses no longer receive a second response.

- **Standard object startup memory.** Test runs retain a smaller projection of standard-object describe data while preparing stub fields.

- **Unresolved assignments.** Parallel semantic analysis avoids repeating method-body checks when an unknown assignment target cannot be affected by another type. Diagnostics stay unchanged.

- **Lower retained memory after a completed schema spread.** The CLI now frees the decoded describe catalog after completing the standard object spread and periodically frees decoded entries while a lazy org grows.
- **Bounded schema template memory.** Long-lived processes evict least recently used standard object template groups above a field budget; evicted templates rebuild on demand.
- **Test startup.** Building the child relationship lookup avoids installing
  standard objects solely to resolve parent names, reducing startup work. A
  source reference to a child relationship of a standard object the test org
  has not loaded yet is no longer inferred as a field, matching a fully loaded
  org.

- **Faster global describe.** Object names are listed without loading every standard object definition.

- Email fields reject captured malformed addresses on inserts, including trailing or consecutive domain dots and quoted local parts containing spaces.

- **Duplicate matching.** Custom phone rules recognize captured seven-letter vanity numbers via [ITU-T E.161](https://www.itu.int/rec/T-REC-E.161/en) keypad digits. Custom name rules use captured first and last name keys.

### Performance

- **Full schema describe walks.** Describing every token from global describe completes the standard object spread in bulk after repeated individual lookups.

- **Unknown object names keep the lazy schema lazy.** Unanswerable SOQL object names return the same error without building every standard object.

- **Cheaper per-test org copies.** A test class's org copy now shares the rows of read-only setup objects (type implementors, licenses, stage and status values, duplicate and matching rules) with the base org until a test writes them, and a cloned runtime shares its method-table overlay until it registers a method.

- **Smaller platform tables.** `glade test`, `exec`, `check` and `server` load the unsupported ConnectApi and Slack stub types only when a project names those namespaces or looks one of their types up dynamically. Results and errors are unchanged.

### Known issues

- Custom First Name fuzzy rules can match a single initial against a short one-word name (for example T and Ty) where Salesforce does not; fixed in v0.3.11.

### Release validation

- The release candidate passed real-project comparison gates with no new outcomes, and all eight paired shards passed with no additions.
- Captured behavior is covered by the receiver-trivia, async ordering, email validation and fuzzy-name conformance tests in `internal/sema`, `internal/apextest` and `internal/dml`.
- Archives support macOS and Linux on amd64 and arm64. See [installation and checksum verification](INSTALL.md#manual-install) for the archive and `SHA256SUMS.txt` instructions.

<a name="v039"></a>

## v0.3.9 - 2026-11-14

v0.3.9 adds opt-in standard duplicate rules, locale-aware SOQL ordering, criteria-based Case sharing and more native-matched Apex, SOQL and SOSL behavior. It lowers memory and startup cost for tests, and `glade doctor` no longer hangs on a busy toolchain.

### Upgrade notes

- **Caches.** The semantic, platform and test-runtime caches carry new versions (`sema-v87`, `salesforce-platform-v68`, `apextest-runtime-v36`). The first run after upgrading rebuilds them.
- **Standard duplicate rules are opt-in.** The standard Account, Contact and Lead duplicate rules run only with `duplicateRules.standard: on` in `glade.yml` (or `GLADE_STANDARD_DUPLICATE_RULES=on`). A project's `duplicateRules` metadata for a standard rule is honored whatever the setting says. Custom duplicate rules stay always on. With the setting on, large Account scans with many same-city, similar-name records cost more per insert.
- **Garbage collection floor for standalone test runs.** A `glade test` run that executes tests in its own process no longer collects garbage while its heap is under a floor of up to 256 MiB. Peak memory can rise up to about 10% on small runs. Test servers, daemons, watch and debug runs, an explicit `GOGC` and `--gc-aggressive` keep the default.
- **Binary size.** Locale-aware SOQL ordering adds approximately 2.9 MiB to the binary.

### Duplicate rules

- **Standard rules.** With `duplicateRules.standard` on, an Account matches on its name and a city or ZIP code, or its website, a city or ZIP code and a street or phone number. A Contact or Lead matches on last and first name with an email address, a phone number, or the same company (or email domain) with a title or street. The cross-object Contact and Lead rules and Person Account rules are enforced when active. Match confidences, surname substitution and far-key boundaries follow native captures at APIs 62.0 and 67.0.
- **Matching and limits.** Every matching rule caps results at the earliest 100 created members and orders them by confidence, then creation. `FindDuplicates` by Id rejects batches larger than 50. Changed matching fields on edits and upserts, Person Account rules and Account street and local-phone matches follow captures. A custom rule with OR groups reports the mean over its filter, as Salesforce does.
- **Access.** Duplicate scans check record access only after matching, and Contact record sharing applies. At API 67, a single Contact insert returns `CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY` when a retrieved profile marks a custom Contact field used by its duplicate rule as `readable=false` and no effective grant permits it.
- **Settings survive reloads.** Saved orgs and warm test runtimes honor the current standard-rule setting, including after upgrading an older saved org.

### SOQL, SOSL and sharing

- **Locale-aware SOQL ordering.** Captured locale tables support locale-aware ordering and grouping, ranges, and MIN/MAX. HAVING text ranges use the execution locale, consistent with WHERE, and REST and Bulk queries pass the selected user's locale. The English GROUP BY representative rule remains provisional outside the captured case pairs.
- **Restricted picklist ordering.** Source APIs 62-65 apply the legacy picklist null-order policy to restricted picklists with configured values. API 66.0 and later honor explicit NULLS clauses.
- **Queried formula fields.** SOQL preserves blank operands in calculated Number and Currency fields marked `BlankAsBlank`. Number formulas preserve blank results through `ROUND` and return their declared scale.
- **SOSL.** SOSL distinguishes invalid queries from counted searches, rejects anonymous `WITH SYSTEM_MODE`, divides the result limit among `RETURNING` objects, caps multi-object searches at 250 rows per object outside tests, and rejects a positive `OFFSET` in multi-object searches. Name searches match word prefixes and the interior `?`, `??` and `*` forms. A user-mode search reports an unreadable field used to sort a `RETURNING` group.
- **Criteria-based Case sharing.** Matching Case sharing rules grant access at commit. Reconciliation preserves unrelated Rule shares, applies to persisted anonymous debug sessions, and ignores unsupported criteria rules while retaining supported rules.

### Apex

- **French numeric formatting.** `Decimal.format()`, `Integer.format()` and `Long.format()` use narrow no-break spaces for grouping and a decimal comma for the `fr_FR` user locale.
- **Double signed zero.** Equality and typed List membership distinguish positive and negative Double zero in the captured cases. Sorting Double and Object lists places negative Double zero first.
- **User-mode DML and secure queries.** For named runAs Standard User tests at source APIs 62 and 67, denied object access in explicit partial `USER_MODE` inserts returns failed `SaveResult` rows, and explicit all-or-none inserts return the captured exception and DML counters. At API 67, the omitted-mode partial insert returns native `SaveResult` failures. These results apply to the captured Text Name object and record shapes. Captured API 62 dynamic `SECURITY_ENFORCED` projections report the native inaccessible-permission message.
- **Test and async boundaries.** `Test.stopTest()` outside a test reports the native `System.FinalException`. Future callbacks drained by `Test.stopTest()` report the native default queueable-job limit, and failed Queueable callbacks retain their test-visible Processing status.
- **Exception stacks.** Exception stacks keep the caller frames and lines the captures show: trigger getter call sites, property getters, setters and field initializers, and anonymous Apex helper chains including constructed causes.
- **Roll-up validation.** Inserting child records for a single unfiltered COUNT roll-up rechecks parent validation after before-update triggers. A parent failure reaches the contributing child rows, and database writes from failed attempts roll back.
- **Standard describes.** The captured default Developer configuration exposes the observed Account field map and standard picklist values at APIs 62 and 67.

### Performance

- **Memory and startup.** Reading an unset field no longer builds every standard object (peak memory on a save-and-read test project fell from about 560 MiB to about 340 MiB, instructions about 45 percent). The standard platform type table is smaller (about 35 MB allocated instead of 65 MB). Method bodies are lexed once per process (about 6 percent less allocation on a 500-class project). Source-digest hashing uses pooled buffers, and the static reference index is shared between tests (about 8 percent less peak memory on a 500-class project). Results are identical.
- **Fewer collections at startup.** See the garbage collection floor under Upgrade notes. Instructions fell about 18% on a small project and 1% to 2% on larger ones.

### Doctor

- A busy toolchain installation no longer blocks `glade doctor` indefinitely. The toolchain check reports that it was skipped and advises retrying. Discovered toolchains are checked under their own install lock.

<a name="v038"></a>

## v0.3.8 - 2026-11-13

v0.3.8 turns more Salesforce compile and runtime differences into matching errors, enforces fuzzy duplicate rules, makes dependency resolution deterministic, and cuts test startup time, memory and check time.

### Upgrade notes

- **Caches.** The semantic, platform and test-runtime caches carry new versions (`sema-v86`, `salesforce-platform-v67`, `apextest-runtime-v35`). The first run after upgrading rebuilds them.
- **Sibling-directory dependency scanning is now opt-in.** Dependency resolution is deterministic: a project resolves the same alone and beside other checkouts. Glade no longer looks in the parent and grandparent directories, or in sibling project directories, for declared SFDX package dependencies unless you ask. Turn it on with `project.siblingDependencyScan: true` in `glade.yml`, the `--sibling-dependencies` flag, or `GLADE_SIBLING_DEPENDENCIES=1`. Without it, a dependency that only a neighboring directory would supply reports `dependency_missing`. The test daemon is keyed on the mode. See `docs/CONFIG.md`.
- **Unknown custom fields are compile errors.** A field that does not exist on an object with a captured full field list (including `Case`, `User` and the captured `WebStore` rows) now fails at compile time with the Salesforce message, where it used to compile. `Case.SourceId` is accepted when Social Customer Service is enabled.
- **Daemon directory checks.** An unsafe daemon directory is refused and replaced with a per-user cache directory (see Test daemon).

### Apex

- **Unknown fields and namespaced fields.** Compile-time field errors match Salesforce for unknown fields on objects with a captured field list. An undefined namespaced field on a standard object is accepted only for a declared package namespace that has no source, and only when the project declares dependencies.
- **Local scope.** Variables declared in a `while` or `do`-`while` body are scoped to that body.
- **Dynamic SOQL binds.** `Database.query` binds to String locals whose block has ended follow the captured visibility rules.
- **Case field access.** Standard-field access on `Case` for the default administrator follows captured rows, and two Case reference fields were added to the catalog.
- **Describe and relationships.** `getChildRelationships()` and `Schema.getGlobalDescribe()` results are shared across tests of one schema and copied only when a test writes them (see Performance).

### Automation

- **Flow fault paths.** `$Flow.FaultMessage` carries the native text for more DML error codes and for Update, Delete and Get Records. Record-triggered and autolaunched flows raise on an unhandled fault. Flows that are not event-triggered publish the platform events they create.
- **Platform-event-triggered flows.** Faults in an event-triggered flow are swallowed and roll the interview back. Rollback, publish timing and chained events follow captured rows.
- **Flow batches.** Action batches keep per-interview fault indexes, run the after-update trigger once per batch, handle filtered self-updates, and give `ReadWriteTransfer` records public read, as captured for Lead sharing.
- **Duplicate rules with fuzzy matching items.** A custom matching rule whose items use the fuzzy methods for first name, last name, company name, phone, city, street, ZIP or title is now enforced by duplicate rules on insert and update, and returned by `Datacloud.FindDuplicates`. The scorers follow captured Salesforce verdicts and match confidences. Last Name uses a Metaphone 3 encoder (`github.com/dlclark/metaphone3`, BSD 3-Clause) for the sounds-alike score, so dropped vowels, silent letters and name-specific spellings match as natively (unbiased holdout 99.0% recall, no false matches). Name-variant and acronym dictionaries cover only the pairs the captures prove. Fuzzy input is length-capped and blank input is rejected. Standard-rule fuzzy equations, cross-object rules and Person Account rules are still not enforced; `docs/DUPLICATE_FUZZY_MATCHING.md` lists the formulas and the gaps.

### LWC and Visualforce

- **Aura and LWC action parameters.** Parameter conversion for `@AuraEnabled` calls follows captured behavior.
- **LWC dynamic imports.** The compile preflight validates dynamic imports in utility modules and sibling modules, not only in the component entry.
- **Visualforce.** Behaviors ported from captured Visualforce rows. The controller gate is also computed once per project state (see Performance).
- **Shared LWC compiler dependencies.** `GLADE_LWC_DEPS_DIR` selects one prepared `node_modules` tree for both compiler passes.

### Performance

- **Lower memory.** Platform type and method indexes load lazily, stub overlay members are released, standard objects spread lazily from source, and class templates are built on first use. Retained heap and peak RSS fell about 7% from lazy class templates alone, with 1.5% fewer instructions on a warm run. Results are unchanged.
- **Faster semantic checks on large projects.** Declaration checks no longer rebuild the type-member model once per overriding class, and method bodies are checked on up to `GOMAXPROCS` workers (at most 8). `glade check`, test startup, the language server and the Tooling API `executeAnonymous` route skip the repeated work. Diagnostics keep their order and content.
- **Fewer source re-reads and a cached binary digest.** A warm test daemon request no longer reads and hashes every source and `-meta.xml` file at each stage. A file that has not changed since it was last hashed, and was already two seconds old then, is trusted by device, inode, size, mtime and ctime, on file systems with a real ctime. Each process also remembers the SHA-256 of its own executable, which removes about 0.7 s from every cached `check` and `test`. Edited and recently written files are always hashed again.
- **Visualforce controller gate computed once per project state.** A Visualforce page request, `glade exec` with a project and each warm one-class `glade test` no longer compile the whole project again to decide which controllers a page may use. The result is keyed by the project value and the content of every file it names, so any edit recomputes it.
- **One-shot test runs.** A single `glade test` process no longer encodes every object definition to fingerprint the org for a runtime patch it cannot make. This saves about 0.1 s per cold process.
- **Id lookups.** `SObjectType.newSObject(id)`, `Id.getSObjectType()`, delete by Id and other lookups from an Id to its object no longer sort every object name on each call. One lookup takes about a sixth of the time and allocates nothing.
- **Collection mutation in rollup loops.** `List.add` no longer rescans every unchanged list and map in scope after each add. A rollup loop over 400 SObjects that groups records into a `Map<String, List<SObject>>` runs about 35% faster in the vm benchmark.
- **Global describe maps.** `Schema.getGlobalDescribe()` no longer copies the 5,400-entry map three times for every test. Tests of one schema share the map until one writes it. On a project whose tests call it, instructions fell about 3%.
- **Child relationship describes.** `getChildRelationships()` no longer clones every relationship value for each test. On a describe-heavy suite, instructions fell about 7% and peak memory about 8%.

Results are unchanged by every item in this section.

### Editor

- **Language server.** `initialize` no longer waits for the index to load, so the editor connects at once and features fill in as the index completes. The server honors `$/cancelRequest` and debounces `didChange` diagnostics by 250 ms.
- **Debug adapter.** A launch can be cancelled while it starts.

### Test daemon

- **Unsafe daemon directories.** `glade test serve` and the commands that find it now check owner and mode of the daemon directory on every use. A directory that is not yours or is group- or world-writable (for example a group-writable volume root) is refused with one warning line, and Glade uses the per-user cache directory instead.
- **File stamps.** The daemon skips re-hashing unchanged files, as described under Performance.

### CI

- **Shared inputs.** Duration-history, npm, Playwright and test binaries are produced or restored once and shared across shards, and Apex shards plan from one shared history.
- **Train and release checks.** Train and release pull requests run the full suite and enforce an Apex and semantic shard-balance check. The concurrency inventory also catches helper-backed test re-execution.
- **Conformance split.** The Visualforce conformance test is split into row-range parts.

### Toolchain

- Build with Go 1.26.11 (net/http fix GO-2026-6859).

<a name="v037"></a>

## v0.3.7 - 2026-11-12

v0.3.7 fixes more differences from Salesforce found with captured org behavior, runs Lightning action async work, and shortens test and CI time.

### Upgrade notes

- **Caches.** The semantic, platform and test-runtime caches carry new versions (`sema-v85`, `salesforce-platform-v66`, `apextest-runtime-v34`). The first run after upgrading rebuilds them.

### Apex

- **Advisory CPU risk report.** `glade test --cpu-risk` prints, and `--cpu-risk-json <path>` writes, an estimate of how close each test and Apex method comes to the 10 s synchronous and 60 s async CPU limits. It counts DML rows, SOQL rows, loop iterations, triggers, flows and callouts and weights them with approximate Salesforce costs (only the row weights come from captured rows). Glade does not emulate Salesforce CPU time; the report never changes a test result and is off by default.
- **Account deletion and restricted picklists.** Deleting an account with child records and writing restricted picklist values follow captured behavior at API 62.0 and 67.0.
- **Schema describe and field sets.** Schema shorthand, describe default values and field set lookups follow captured behavior. Field sets with the same name in different namespaces no longer collide.
- **External ID upsert.** Upserts by external ID on standard objects, and their access checks, follow captured behavior at API 62.0 and 67.0.
- **Seeded profiles and licenses.** Seeded profiles link to the user licenses and management permissions seen in captured rows. Customized profiles from older saved orgs are preserved, and license ID collisions are resolved.
- **Accessors and labels.** Property getters and setters, including recursive and cyclic ones, run as Salesforce runs them. Custom label translation, whitespace and missing translations match captured results.
- **Formula and checkbox fields.** Checkbox fields in formulas, grouped queries, inserts and updates follow captured behavior.
- **Standard controllers.** Standard controller and record page ID handling follows captured behavior.
- **`ObjectPermissions.PermissionsViewAllFields` at API 62.0.** The field is rejected at compile time when it is named through `Schema.ObjectPermissions`, through a chained `getDescribe()` or `getSObjectField()`, or through an `SObjectType.fields` member, as for the plain token. API 63.0 and later still accept it.
- **Guest user access.** Guest-type profiles read, create and update `User` records as captured at API 62.0 and 67.0.
- **Describe names and standard-field access.** Licensed describe names, namespaced custom fields on standard objects in SOQL, and field-level security for Case entitlement fields follow captured behavior.

### Flow and Process Builder

- **Flow record mapping and collection filters.** Autolaunched flows can map references and string literals into single records, keep mapped nulls in returned records, and use In and Not In filters with collection inputs in Get Records. This is captured at API 62.0 and 67.0.
- **Custom Error merge fields.** Merge fields for `$Record` Number, Currency, Percent, DateTime and Time values in Flow Custom Error messages follow captured formatting at API 62.0 and 67.0.

### LWC and Lightning

- **Lightning action async work (API 62.0 and 67.0).** Queueable, `@future` and platform-event work enqueued by an `@AuraEnabled` method called from an LWC or Aura component now runs after the action commits and sees its changes. The work is discarded if the action throws or rolls back to an earlier savepoint. A failing job rolls back only itself and does not change the action's result. Under strict limit mode the 50-job caps apply to the action. This replaces the previous unsupported-feature rejection. `Database.*Async` DML in an action is still rejected.
- **Historical overloaded Apex actions.** A component call to an `@AuraEnabled` method whose single-parameter overloads still compile (Apex API before 55) now runs the overload Salesforce selects, instead of reporting the overload as unsupported. Other overload shapes keep the unsupported result.
- **Action overloads and arity.** Lightning method selection by argument count and type follows captured behavior.
- **Action argument conversion.** Arguments of `@AuraEnabled` calls from Lightning web components convert as Salesforce does for Boolean (any string), `List<String>` (a string becomes one element or the parsed JSON array; numbers, booleans and objects become an empty list), Decimal, Double, Integer, Datetime, Object, Account and SObject parameters. A `Date` parameter that receives a UTC Datetime string is still rejected.
- **Component imports and styles.** Currency, dynamic and namespaced imports, and shared and cyclic stylesheets follow captured platform behavior.
- **Components and navigation.** Navigation, list views, modals, buttons and icons render as captured.

### Performance

- **Faster loops in anonymous Apex.** `for` loops in anonymous code keep loop-body variables bound between iterations instead of re-creating them, which cut instructions about 7% and peak memory about 11% on a loop benchmark. Results are identical.
- **Faster test runs on large projects.** Results are identical. A describe-heavy library ran in 48 s instead of 158 s, and a large trigger framework in 20 min instead of 42 min. The gains come from fewer repeated lookups, shared schema views, cheaper SOQL filters and one dependency-error parse per run. Strict-mode heap accounting also sums static fields once per check.

### CLI and CI

- **Faster Process Builder host tests.** The tests share one project load per API version, and review scenarios run in parallel. Test time is about half.
- **Pull request lane.** Pull requests run a fast lane that includes the delegated CLI tests. The full suite runs in the merge queue.
- **LWC conformance test split.** The L07 LWC conformance test runs once per API version, plus a prerequisites test. Each writes its own report.
- **Wider Apex shards.** Main-branch CI runs Apex tests in 16 shards, within a 58-job budget that a test enforces.
- **Public corpus check in CI.** Required CI runs a tier of pinned public Salesforce projects and compares the results with stored expectations.
- **Shorter CI graph.** The apextest binary is built in its own job and the Go test matrix is split so shards start sooner. Every test still runs once.
- **Test robustness.** Timing-sensitive test bounds scale with the test deadline, and the race workflow runs nightly.

<a name="v036"></a>

## v0.3.6 - 2026-11-11

v0.3.6 fixes more differences from Salesforce found with captured org behavior, and makes pull request CI faster.

### Upgrade notes

- **Caches.** The semantic, platform and test-runtime caches carry new versions (`sema-v84`, `salesforce-platform-v65`, `apextest-runtime-v33`). The first run after upgrading rebuilds them.

### Apex

- **Declarations and scope.** Declaration parsing, local variable scope and nested static member lookup follow captured Salesforce behavior.
- **Namespace diagnostics.** A type or static receiver reference to a namespace that the source shows is invalid now gets the matching diagnostic.
- **Describe and namespace controls.** Describe results and namespace handling follow captured behavior.

### Flow and Process Builder

- **Process Builder.** Record updates, related records, dates and metadata-backed rules run with the captured shapes.
- **Automation insert status.** Records inserted by automation report the captured status.
- **Flow relationship loops.** Flow loops over related records follow captured behavior.

### REST and server

- **Composite responses.** Collection and tree rollback return the captured status codes, error messages and result shapes.

### CLI and CI

- **Faster pull request CI.** Pull requests reuse the build caches saved from the main branch, and the LWC conformance test is split by API version (59, 67 and 68). No test or budget was removed.

- **Flow record mapping and collection filters (62.0 and 67.0).** Autolaunched flows can map references and string literals into single records, retain mapped nulls in returned records, and use In and Not In filters with collection inputs in Get Records.

- **Lightning action async work (Apex API 62.0 and 67.0).** Queueable, `@future` and platform-event work enqueued by an `@AuraEnabled` method called from an LWC or Aura component now runs after the action commits, sees the action's changes, and is discarded if the action throws or rolls back to an earlier savepoint. A failing job rolls back only itself and does not change the action's result. Under strict limit mode the 50-job caps apply to the action. This replaces the previous `UnsupportedFeature` rejection. `Database.*Async` DML, `Database.executeBatch` and `System.schedule` in an action are still rejected. Captured at 62.0 and 67.0.
- **REST composite responses.** Missing-field errors and collection or tree rollback responses now follow the captured Salesforce status codes, error messages, and result shapes.

<a name="v035"></a>

## v0.3.5 - 2026-11-09

v0.3.5 extends the supported Apex window to API 68.0, tracks the Salesforce Winter '27 release, and closes a large set of differences found by running real projects: field-level security for the default administrator, user-mode queries and DML, platform events, Flow, Visualforce markup, locale-aware strings and SOQL, and org-shape gating of standard objects. It also requires authentication on every API route of an exposed `glade server` listener. API labels list the source versions checked against captured results. The supported windows and hosted boundaries are in [release policy](RELEASE_POLICY.md#salesforce-api-versions).

### Behavior to check when upgrading

- **Salesforce Winter '27 tracking.** Glade follows the current release. The reference-only surface rows at API 62 to 66 (reflection hidden, static and dynamic SOQL throwing, an empty field map) were captured again on 2026-11-05 on a fresh Winter '27 scratch org and equal the 2026-11-02 and 2026-11-04 answers, so no row is pinned as a divergence. API 68 answers like API 67 on all 51 cases. Two orgs on 2026-11-03 answered like Summer '26; that set is kept as an unreplayed outlier. This replaces the v0.3.4 known issue on Winter '27 drift. Still open: LWC record-error ids are random UUIDs natively, so those rows compare with the id masked.
- **Supported window.** Apex source API 62.0 through 68.0 is now supported (68.0 was admitted but not supported in v0.3.4). LWC and Visualforce stay at 59.0 through 67.0. Where API 68.0 rows were captured they equal 67.0 unless an item says otherwise.
- **Caches.** The semantic, platform, test-runtime and debug-adapter caches carry new versions (`sema-v83`, `salesforce-platform-v64`, `apextest-runtime-v32`, debug-adapter cache 18), the startup cache moves to version 16, and the test cache format moves to version 4. The first command after upgrading rebuilds them and runs slower once. If an old result persists, run `glade test clear-cache` once.
- **Default administrator field access (Apex API 62.0 to 68.0).** The default test administrator now needs an effective field grant for optional custom fields on ordinary custom objects, as a fresh Salesforce org does. This affects field describe, `WITH USER_MODE` and `WITH SECURITY_ENFORCED` queries, `Security.stripInaccessible`, and user-mode DML. Explicit `USER_MODE` queries and DML are affected at every API from 62.0; plain statements only at API 67.0 and later. At API 67.0 and later plain DML in triggers and classes defaults to user mode, so an ungranted field fails with `DmlException`; `Database.insert/update(records, false)` returns `CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY` row errors with the field names. Standard fields, required fields, custom settings, system mode and Standard User behavior are unchanged. A permission set in the project is not assigned to the test user on its own: list it under `test.permissionSets` to grant its fields, or grant them in `Admin.profile-meta.xml`. Standard profile file names now map to the real profiles (`Admin` is System Administrator, `Standard` is Standard User, and so on). See [config](CONFIG.md#test-user-permissions). Captured at 59.0 (floor), 62.0, 66.0, 67.0 and 68.0.
- **Absent custom metadata (Apex API 62.0 and 67.0).** A field read through `X__mdt.getInstance('absent')` or `getAll().get('absent')` now throws `NullPointerException`, as captured. It used to return the field's default.
- **`glade exec`, server, LWC and Visualforce routes run as the default administrator.** The `test.permissionSets` setting applies to test runs. For field grants without a record-type grant on the same object, `glade exec` has a deployment fallback. See Known issues.
- **Exposed `glade server` listeners require authentication on every API route.** A non-loopback listener, or one behind a configured public proxy, now requires the server capability or a token the same server issued on every API route, including project Apex REST, Visualforce controllers and Lightning actions. Loopback use is unchanged. `--allow-public-demo` opts out for a disposable demo. `GLADE_SERVER_TOKEN_TTL` sets an optional token lifetime (a Go duration). The versionless OAuth revoke endpoint accepts GET query and POST form and returns 200 for a valid server-issued token and 400 otherwise (shape captured at 62.0 and 67.0). This closes the v0.3.4 known issue.
- **Playground listener checks.** A non-public playground listener rejects unrecognized Host and cross-origin requests with 403. A direct browser open shows an **Open local preview** confirmation; select **Continue**. HTTP clients without browser origin metadata send `X-Glade-Client: 1`. Public mode keeps its ingress policy. (no native capture)
- **Org shape gates standard objects.** When a project declares an org shape (a scratch definition, `glade.yml` features or settings), standard objects and fields the shape does not enable are absent, as in Salesforce. Static references fail at compile time ("Invalid type", "Variable does not exist"), `Type.forName` returns null and dynamic SOQL fails at run time. Projects with no declared shape stay ungated. Covered: multi-currency, Territory, Account and Opportunity Teams, Forecasts, Omni-Channel, Survey, Knowledge, Network and NetworkMember, Commerce and Order Management, Fundraising, Document Generation, Public Sector Access, Opportunity Splits and Campaign Influence. Captured at 62.0 and 67.0 (68.0 for Commerce contract pricing). Expect classes that reference an object the shape lacks, and their dependents, to become compile errors.
- **Settings files and new feature names.** `settings/*.settings-meta.xml` in the project and scratch-definition settings switch the gated objects on. `packageDirectories[].definitionFile` is read. Only files inside the project root are used and symlinks that escape it are refused. New feature names: `NetworksEnabled` (Communities alone no longer enables Network objects), `CommerceContractPricing`, `Forecasts` and `OpportunityTeam`; feature names are case-insensitive. Unreferenced `*scratch-def.json` files under `config/` relax only the compile-time absence check and do not change the runtime org. See [config](CONFIG.md).
- **`Type.forName` and nested types (Apex API 62.0 and 67.0).** `Type.forName` returns null for a private, default-access or `@TestVisible` nested class when the calling class is at API 28.0 or later; only public and global nested classes resolve. A nested type without `public` or `global` is "Type is not visible" from anonymous Apex and from other classes (new diagnostic `GLADESEMA036`). Tests that relied on the old lookup now fail as they do in Salesforce. See Known issues.
- **Standard Boolean fields read through `get` (Apex API 62.0 and 67.0).** `SObject.get` on a standard Boolean field the code never set returns null on a new, cloned or inserted record; a dot read stays false. `new User()` no longer defaults `IsActive` to true.
- **Text formulas (Apex API 62.0 and 67.0).** A text formula whose result is empty or whitespace-only reads null everywhere. Formula fields on `Trigger.new` follow the new inputs and on `Trigger.old` the old values. `BR()` renders as `<br>` in SOQL and as a line feed in finished Flow and workflow values; inside a formula `LEN(BR())` is 12, as natively.
- **`String ==` and case-insensitive methods (Apex API 62.0 and 67.0).** `==` on strings compares full Unicode case in the running user's locale: `'ß' == 'SS'` is true, the Kelvin sign equals `k`, and Turkish dotted and dotless `i` follow the `tr_TR` rules. `startsWithIgnoreCase`, `endsWithIgnoreCase`, `containsIgnoreCase` and the remove variants work on whole code points. SOQL `LIKE` uses Unicode case folding, and `tr_TR` users compare with Turkish folding. The `ß` comparison is slower than an ASCII one.
- **Scratch country defaults.** The country in a scratch definition (captured for NO, DE and GB) now sets the default user's locale, time zone and the Organization and User country for `glade exec`, server anonymous execution and the debugger as well as `glade test`. Explicit `test.user` settings win.
- **Visualforce input names.** Every `inputText`, `inputSecret`, `inputTextarea`, `inputCheckbox`, `selectList` and `inputHidden` renders `name` as the component's client ID (for example `j_id0:f1:j_id2`), bound or not, as Salesforce does. Inside `apex:repeat` the ID carries the row index. Postback maps the client ID back, so existing bindings keep working. Scripts or tests that read the old bare names must use the client ID. Captured at 59.0, 62.0, 67.0 and 68.0, with native postbacks at 62.0 and 67.0.
- **Visualforce strictness.** A page whose profile access entries name a missing class or page, or carry a non-boolean `enabled`, is rejected, as permission sets already were. An entity inside `{!...}` outside a string literal, a literal or empty input `value`, and an `id` that is an expression are compile errors with the native messages. One failing page no longer hides the other pages in the project, and `glade test` reports rejected pages on stderr as `visualforce: <file>: <message>` (progress mode on the local run path). Captured at 59.0, 62.0, 67.0 and 68.0.
- **Muting permission sets.** Project `*.mutingpermissionset-meta.xml` files are loaded. A muting set that Salesforce would reject at deploy is reported as the new error diagnostic `GLADEPERMMUTE001` with the native text (for example "To mute Edit, first mute Delete and Modify All Records."), and a group that names it gets the native group error. Muting applies only to members of the muted group. Captured at 62.0 and 67.0. See Known issues for uncaptured muting shapes.
- **Fresh-org data.** A fresh test org seeds the 18 native roles with parent links, and the default user has no role, so `UserInfo.getUserRoleId()` is null and resolves overloads as `Id`. Captured at 62.0 and 67.0.
- **Test clock.** The default test clock moves from 2026-05-02T12:00:00Z (a Saturday) to 2026-05-13T12:00:00Z (a Wednesday), so weekday-dependent tests behave like a weekday run. To keep the old clock, set `test.clock.start: 2026-05-02T12:00:00Z` in `glade.yml`. (no native capture)
- **Compile-error output.** A compile error with no file no longer repeats the full diagnostic list in every test result. The first result keeps the list; later ones show the first line and "(N more compile diagnostics; ...)". The JSON schema is unchanged.
- **Dependencies.** Two `project.dependencies` entries with the same `path` and no `package:` key select the package named by each entry's `name`. Missing declared dependency source still fails only the code that references it; `dependency_ambiguous` stays project-wide (docs/CONFIG.md "Dependency paths").
- **`glade org suggest`.** New command: `glade org suggest [--project <root>] [--json]` prints the org setup a project needs (for example `NetworksEnabled` for Network references). It does not change configuration.
- **Toolchain home.** A relative `GLADE_HOME` or `GLADE_ROOT` resolves to an absolute path once, including `../` forms from a child directory. When both `HOME` and `XDG_DATA_HOME` are absent, Glade refuses an implicit shared LWC toolchain under the temporary directory and reports a missing-home diagnostic; an explicitly selected root still works.

### Apex runtime and compile

- **API 68.0 deltas.** `JSONGenerator` writes after close raise the native uncatchable category; constructing `AuraHandledException` and four other platform exception types outside a test or UI context aborts with `LimitException`; root `JSON.deserialize` of `null` into a Date throws at 68.0 too; `ObjectPermissions.PermissionsViewAllFields` compiles from 63.0 and is rejected at 62.0. Captured at 62.0, 67.0 and 68.0.
- **DML messages (62.0 and 67.0).** `Database.insert/update/upsert/delete/undelete` with `allOrNone` true report the native "First exception on row N; first error: CODE, msg: [fields]" form. `REQUIRED_FIELD_MISSING` lists fields in native order. Deleted records say "entity is deleted", a null list element says "DML statement found null SObject at position N", and multi-field partial failures carry `fieldNames` in assignment order with `getDmlId` on update and upsert.
- **Triggers (62.0 and 67.0).** An assertion failing in a trigger surfaces as `DmlException` with `CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY` and "caused by: System.AssertException", and fails every record of a partial `Database.insert`. Trigger bodies see reference-only sObject types as Salesforce does (also 66.0 and 68.0). An unknown `X.SObjectType` in a trigger is a compile error (also 68.0).
- **JSON (62.0, 67.0, 68.0).** Doubles serialize as `String.valueOf` writes them (`5.0`, `1.0E20`, bare `Infinity` and `NaN`); Decimal keeps its scale. Typed SObject deserialization reports native scalar-mismatch messages, maps integers to Checkbox, Date and Datetime as natively, and `JSON.deserialize` into `System.Address` works.
- **Strings, dates and numbers (62.0 and 67.0).** `Date.daysBetween`, `Datetime.getTime` past 2262, Decimal beyond the Double range, `Decimal.valueOf` hex rejection and 33-digit precision, `toLowerCase` final sigma, UTF-16 sort order, `Asia/Singapore`, and locale `Date.parse` layouts (de_DE, en_GB, no_NO, en_CA, fr_FR) follow native rows. `Map` and `Set` keys hash SObjects by every field; `Set`, `Map` and `List` `hashCode` match native (a one-element `Set<String>` hash changes by 1).
- **Lone surrogates and two-digit years (62.0 and 67.0).** A lone UTF-16 surrogate in a string survives `substring` and `JSON` as captured. `Date.parse` and `Datetime.parse` apply the native two-digit-year pivot for the captured locales and keep the earlier grammar for others. `String ==` fixes the locale at the start of the transaction.
- **Event triggers and approvals (62.0 and 67.0).** Exceptions thrown by event-trigger subscribers are consumed by `deliver`, as captured. Change Data Capture triggers that skip or throw, and event triggers that fire during batches, follow captured rows. Approval history, recall by the submitter and closed work items answer as captured (`ProcessResult` errors are null on success).
- **Load defaults and field-key upserts (62.0 and 67.0).** `newSObject(null, true)` keeps whitespace in Text formula results (only an empty result is null) and resolves `$Label` references; a loadDefaults Account no longer sets `IsCustomerPortal` in a Developer-shape project. A second anonymous `User` upsert by field key succeeds at 67.0 and 68.0, as natively.
- **Anonymous blocks and inner types.** Anonymous Apex compiles and runs local methods. Class and trigger bodies reject them. An inner `Batchable` class gets one native diagnostic.
- **Record types and describe (62.0 and 67.0).** A record type is available to the default administrator when any System Administrator profile in the project or its loaded dependencies grants it, so `getRecordTypeInfosByName` finds dependency types the project's own profile does not list. Record type visibility, explicit null and absent `RecordTypeId` follow captured rows, including dynamic SOQL. The standard restricted-picklist facet, the plain Developer global describe, the `PrivacyRTBFRequest` describe and reference targets, and custom address fields follow captured describes. Activity `AccountId` derives from the related Account, and the isolation journal clones moved activities.
- **Portal users (62.0 and 67.0).** A Customer Community, Community Login or Community Plus user created for a Contact reads its own Account and Contact at once, and child Accounts stay hidden. A Contact object's external sharing model carries into portal sharing.
- **Process Builder and Flow waits.** A captured Process Builder record process runs, and a `WaitDuration` wait pauses the interview. Other Wait shapes are not modeled.
- **Exception stacks.** The structured stack of a thrown exception drops the active method's entry frame, as captured.
- **Collections and aliasing.** A collection held in a static and changed by a callee is the same object in the caller, and an object changed through a supertype variable keeps its declared view for overload dispatch. About 40 platform methods that return null now return a null of their declared type, so overloads resolve as in Salesforce (no native capture for the new types).
- **Clock.** Back-to-back `System.now()` reads share a millisecond; the clock advances after a query, DML, callout, email or async enqueue, or after 256 reads. A busy-wait on `System.currentTimeMillis()` no longer hits the loop guard (local model, no native row).
- **Async (62.0 and 67.0).** Future and batch calls from batch `start` or `execute` throw `AsyncException`; batch scope above 2000 is capped; `scheduleBatch` from `finish` follows the batch class API; a multi-chunk `executeBatch` in a test throws the native uncatchable exception; batch limit getters follow native defaults; a callout from `@future` without `callout=true` throws `CalloutException`.
- **Platform events and Change Data Capture (62.0 to 68.0).** Subscriber triggers and their queueable and future jobs run as the Automated Process user; jobs enqueued from an event trigger run only after an explicit `Test.getEventBus().deliver()`. At API 67.0 and later `EventBus.publish` by a user without read or create access to the event returns a failed `SaveResult`. A CDC trigger runs at `stopTest` only after `Test.enableChangeDataCapture()`. `CreatedById` on a delivered event is the publisher. Subscriber triggers run in their own transaction, so a User insert before delivery no longer raises `MIXED_DML_OPERATION`.
- **Namespaces (62.0, 67.0, 68.0).** A type qualified with the project's own namespace no longer binds a class that only another loaded namespace owns ("Invalid type"). `Type.forName('ns.Outer$Inner')` finds a public nested class in the caller's own namespace. Anonymous Apex in a namespaced project runs in the org namespace, and tooling `executeAnonymous` links project classes.
- **Custom settings and metadata.** An inserted org default stores the 18-character org Id. A field read on a null custom setting value throws `NullPointerException`. Custom metadata describe flags, `MetadataRelationship` field types and namespaced `Field__r.QualifiedApiName` values follow native rows. `$Setup` formulas resolve for the executing user (user, then profile, then organization).
- **Quotes, approvals and record locks (62.0 and 67.0).** Quote and QuoteLineItem totals are computed and rolled up. Approval processes load from project metadata, honor entry criteria and skip flags, and lock records; a Standard User update of a locked record fails with `ENTITY_IS_LOCKED`.
- **Commerce, Industries and Reports (62.0 and 67.0).** CartExtension lists and Commerce service overrides behave natively; Industries child relationships resolve when the feature is on; `RegulatoryCode.IsActive` is computed; `ReportManager` runs the captured tabular and summary shapes; Salesforce Knowledge publishing and `DATA CATEGORY` queries follow the captured lifecycle.
- **`System.runAs` with an unsaved User** inserts the user, as natively. Lead conversion copies the standard mapped fields. DML on seven setup objects is refused with per-object messages. `Database.insert/update/upsert/delete(list, false)` on a setup object returns one failed row per record (62.0, 66.0, 67.0, 68.0); the single-record form raises through 66.0 and returns a row from 67.0.

### SOQL, SOSL and sharing

- **User mode (62.0, 66.0, 67.0, 68.0).** The inaccessible-field error lists every denied field a `WITH USER_MODE` query names (select, aggregate, `GROUP BY`, `HAVING`, `WHERE`, `ORDER BY`, `TYPEOF`, subqueries) with the native text. A user-mode upsert by an ungranted external-id field throws `SObjectException`. A Standard User SOSL query that names an inaccessible field throws `QueryException` at 67.0 and 68.0.
- **Locale-aware SOQL (62.0 and 67.0).** Week date literals follow the user locale's first weekday, `FORMAT(Datetime)` renders in the user's zone, case-only ties no longer sort by bytes, and `MIN`/`MAX` over a picklist use setup order. `DAY_ONLY(Date)`, `TYPEOF` overlap and `COUNT()` misuse give native errors.
- **Sharing (62.0 and 67.0).** `LIMIT` and `OFFSET` inside `System.runAs` apply sharing before the row window. Owner sharing rules and direct public-group members grant Read on Private custom objects; role-hierarchy read needs the explicit `org.hierarchyAccessObjects` key. Child-Id semi-joins and anti-joins are accepted for the captured shapes. `UserRecordAccess` for junction objects controlled by two parents matches native across the captured matrix.
- **`UserRecordAccess` direct queries.** Direct queries match all six fields for Asset, Contract, Order and Pricebook2 (captured at 62.0, 64.0, 65.0, 66.0 and 67.0). A system-mode relationship query warms the direct Order and Contract rows, and an async job starts with none warm. A named-user check for a user other than the actor answers only for captured portal users. See Known issues.
- **Muting and profiles.** Partly satisfied muting sets keep their dependencies, `Profile.UserType` is seeded, and a user may update its own record where captured. Standard profiles whose profile permission set carries no Account read row (for example Work.com Only User, Identity User and Force.com - Free User) now deny Account and `Account.Name` access under `System.runAs`, as native orgs do; explicit profile, permission set and permission set group grants still apply. Captured at 62.0 and 67.0. An `ObjectPermissions` insert fails with `INVALID_CROSS_REFERENCE_KEY` only when the `0PS` parent is missing.
- **Permissions.** `withPermissionSetId` augments the running user's grants; `$Permission` in formulas uses the running principal including `runAs`; permission-set assignment active and revoked states follow captured expiry states; managed-dependency permission sets and custom permissions are seeded per namespace and can be named in `test.permissionSets`; Standard User and Standard Platform User object access matches native.
- **Captured ordering and cursors (62.0 and 67.0).** `Database.query` as a for-loop iterable raises the ungrouped-field rejection as a catchable `QueryException`. The three pagination cursor factories compile at class API 61.0 to 65.0. The `WhatId` target list follows the captured tiebreak at API 67.0. Aggregate `toLabel` follows the captured rules.
- **Standard permission inventory.** A deployed Salesforce or Salesforce Platform profile carries the license-default `ObjectPermissions` rows (Platform includes Account and Contact access; Salesforce does not). `COUNT()` on Account is denied for a `runAs` user with no Account access at API 67.0 and later. The standard permission set and profile inventory is seeded with native shape and order (39 profiles, 31 user licenses), `User.ProfileId` and `User.UserRoleId` follow native field access, and an `ObjectPermissions` insert with an unknown parent fails with `INVALID_CROSS_REFERENCE_KEY`.

### Flow

- Before-save Assignments ahead of a routed Decision apply with the chosen outcome; Text-collection loops are admitted; Custom Error text renders formula resources and names the field; after-save Decisions read cross-object formulas. Captured at 62.0 and 67.0.
- A before-save flow that reads a `$Record` formula field in a Decision, Assignment, formula resource or Custom Error is rejected with the native deploy message as diagnostic `GLADEAUTO004`.
- Apex actions named `ns__Class` resolve, output parameters populate Flow variables, and a String input binds to a `List<String>` parameter. API 68.0 integer-input action errors use `INVOCABLE_ACTION_EXCEPTION` when both flow and request are at 68.0.

### Visualforce and LWC

- Visualforce: custom component uses and `pageBlockSectionItem` are id scopes, so the same `id` in sibling scopes is accepted while true duplicates are still rejected. Component attribute types and expression lookups accept unprefixed own-namespace objects, interfaces, enums and lookup fields. `URLFOR($Action.<Object>.<verb>)` compiles for New, View, Edit, Delete and List (and Tab where a tab exists) on Account and custom objects; other verbs are rejected as natively. `apex:repeat` inside a `script` element is processed. Captured at 59.0, 62.0 and 67.0.
- Visualforce: `apex:repeat` inputs bind on postback and post the rendered input names; view state is written only inside `apex:form`; an included page with its own controller does not take part in the outer postback; `URLFOR` and native include, iframe and section markup follow captured rows.
- Visualforce render markup matches captured bytes or attributes for `pageMessage`, `sectionHeader`, input attributes, `outputLabel for`, `outputLink` parameters and URL encoding, `actionStatus` text and styles, and HTML entities in expressions (59.0, 62.0, 67.0, 68.0). Controller-less pages accept `$User`, `$Profile` and `$Organization` picklists, `$Label.site.*` has the native names, and `apex:variable` scoping, table parsing and `$ObjectType[x]` subscripts follow native.
- LWC: the console workspace API rejects on a Standard app and models tabs and subtabs on a Console app; `lightning/navigation`, RefreshView statuses, GraphQL `executeMutation`, and click-to-dial, empty-state and rich-text button components follow captured rows; UI GraphQL `LIKE` honors backslash escapes (59.0, 62.0, 67.0, 68.0).

### Speed

- The standard-describe catalogs are released after the first org build, lowering retained heap and peak RSS on larger projects (no output change).
- DML-heavy loops are about 3 to 10% faster; `glade exec` builds standard objects lazily; a project with invalid Visualforce pages no longer re-parses all Apex once per page; user-mode SOSL and the global describe change-event table reuse cached work.
- `.forceignore` rules are prefiltered by literal text, edits at any depth are reported as project config changes, and a package `.forceignore` edit invalidates the startup cache. Package source follows `.forceignore` like a source deploy.
- The API 68 describe profile resolves from generated features and stays off the startup path.
- ConnectApi shapes are decoded only when a project names ConnectApi.
- No whole-project speed claim is made here.

### Contributor and CI changes

- **CodeQL.** Required CI no longer waits on CodeQL. The fast profile runs in Security and keeps a path filter for tests. A full-scan timeout is a warning, and tag releases gate on the full scan. A fail-closed tree attestation and a Required CI tree receipt are added. Shard counts are checked against the checked-in duration tables.
- Doctor, home-install and dependency-watch tests no longer depend on the host.

- Concurrent analyses on a shared index no longer race (fixes the v0.3.4 concurrent anonymous-execute known issue).
- Test waits scale with `GLADE_TEST_TIME_SCALE`; the Visualforce V09 suite can be sharded with `GLADE_V09_ROW_RANGE`; V15 chart conformance tolerates fallback fonts on Linux hosts.

### Known issues

- **ConnectApi.** ConnectApi services remain unsupported. The namespace's types, enums, JSON output and feature gates carry captured shape so code compiles and data-siloed tests behave natively, but no service is implemented. Slack and DataWeave stay excluded.
- **`String.abbreviate` on surrogate pairs.** Not modeled; Glade strings cannot hold a lone surrogate, so results differ when the cut falls inside a surrogate pair.
- **`NULLS FIRST`/`NULLS LAST` on standard lookups.** Salesforce ignores the clause on 31 captured standard lookups (nulls first ascending, last descending) and honors it on custom lookups and other fields. Glade follows the captured list. A standard lookup outside it keeps the clause.
- **Visualforce server-relative links.** Salesforce writes the org host before server-relative links; Glade keeps them relative. Tests that compare full link text see the difference.
- **Stricter `Type.forName`.** The nested-class rule above is native for unpackaged code at caller API 28.0 and later. Behavior when the code runs as an installed managed package in a subscriber org was not captured.
- **`glade exec` permission sets.** `glade exec` assumes a deployed field grant is assigned to the running administrator when the set has no record-type grant on the same object. Project-backed `glade exec --db` uses saved assignments for record-type visibility and defaults. Use `glade test` with `test.permissionSets` to control the assigned sets in a test.
- **Test clock.** Tests that pinned dates to the old default Saturday clock need `test.clock.start: 2026-05-02T12:00:00Z`.
- **Uncaptured shapes kept pinned.** Some rows have no native answer yet and keep earlier behavior or a recorded gap:
  - `UserRecordAccess` anonymous direct rows and API 63.0 non-owner rows.
  - Permission-muting sets that are only partly satisfied (wording and per-rule error count inferred), several rejected sets in one group error, read-only field muting, and the anonymous route.
  - `RecordTypeId` is described on objects without record types.
  - SOSL over an inaccessible field in default mode at API 66.0 and below, `getQueryLocatorWithBinds` user-mode errors, and anonymous Standard User SOSL.
  - Change events of installed package objects are missing from a subscriber's global describe.
  - Visualforce: Salesforce writes some markup that Glade renders differently where no row was captured.
- **Hosted surfaces.** Host, Visualforce and LWC rows for shared-engine behavior are local transport tests, not hosted Salesforce UI parity.
- The Visualforce browser conformance tests need Node, Playwright and Chromium.
- The known-failure ledger shrank in this release; the remaining carried security, locale and crypto differences still apply.

<a name="v034"></a>

## v0.3.4 - 2026-11-05

v0.3.4 hardens the local server, the installer and the managed toolchain. It tightens several Apex, Flow and Visualforce results to captured Salesforce rows, speeds up common runtime paths, and makes the repository's own test and CI runs faster. API labels list the source versions checked against captured results; where a label names two versions, no other was captured. The supported windows and hosted boundaries remain in [release policy](RELEASE_POLICY.md#salesforce-api-versions).

### Behavior to check when upgrading

- **Caches.** The semantic, platform, test-runtime and debug-adapter caches carry new versions (`sema-v79`, `salesforce-platform-v60`, `apextest-runtime-v26`, debug-adapter cache 17), the test cache format is 3, and the startup cache stays at version 15. The first command after upgrading rebuilds them and runs slower once. If an old compile error persists, run `glade test clear-cache` once.
- **Server authentication on exposed listeners.** When `glade server` listens on a non-loopback address, anonymous Apex execution needs the server capability (`GLADE_SERVER_CAPABILITY`, sent as `X-Glade-Capability`) or an issued token. Issued tokens are random, revocable and bound to the server that issued them. A token stops working when the local user it names is changed, replaced, deleted or reset, and when it expires. `glade org` prints a login command that carries an issued token. Loopback use is unchanged. A same-origin browser client can present an issued token. See [install](INSTALL.md) for host, origin and proxy settings.
- **Server host and origin checks.** Local server, database UI and development listeners reject unrecognized HTTP Host values and browser requests from another origin. For a wildcard listener, set `GLADE_SERVER_ALLOWED_HOSTS`. Behind a TLS proxy or a different external port, set `GLADE_SERVER_PROXY_ORIGINS`; Glade does not trust `Forwarded` or `X-Forwarded-*` for authorization. Scripted reset calls from non-browser clients send `X-Glade-Client: 1`.
- **Installer and updater.** The installer verifies the release archive's provenance and SBOM attestation before extraction and stops if verification fails. It needs the GitHub CLI (`gh`) and Python 3. For private releases, sign in with `gh` or set `GLADE_GITHUB_TOKEN`. `glade update` runs the installer embedded in the installed binary.
- **Managed toolchain lock.** If Glade cannot open or create the installation lock, it refuses to use the managed installation rather than read files during a possible update. For a shared installation, ask the owner to make the lock readable to each user. Updates also need permission to acquire it. Runtime assets served from a toolchain are checked against the trusted source root.
- **Toolchain scripts.** LWC compiler and runtime scripts no longer use project markers as authority. Select a trusted root explicitly, or opt in to legacy discovery with `GLADE_ALLOW_PROJECT_TOOLCHAIN=1`.
- **Playground hosting.** Sessions are limited to eight per client and 64 in total, mutating requests and database reads are rate limited by the direct peer address, session cookies are `Secure`, `HttpOnly` and `SameSite=Lax`, and public database snapshots are capped at 512 KiB. Add `--trusted-proxy <IP>` only for a proxy you control that overwrites `X-Forwarded-For`. The container example now binds to loopback and sets an explicit local-cookie option. See [playground hosting](PLAYGROUND_HOSTING.md).
- **String literals (Apex API 62.0 and 67.0).** A quoted literal keeps its exact bytes, including mixed case, Unicode, empty strings and escapes. Native rows show no change in any observable result.
- **Compound local types (Apex API 62.0 and 67.0).** Names such as `System.String`, `System.Integer` and `System.List` as local types keep their v0.3.3 analysis. No new Salesforce behavior is claimed.
- **Person Account record types and merges (Apex API 62.0 and 67.0).** A project's own Person Account record type label is kept when the test org is built, so record types looked up by that label resolve as person types, and merging two Person Accounts no longer fails with `bad field names: Name` when the merge loads stored fields.
- **Queried Person Account `Name` (Apex API 62.0 and 67.0).** Updating a Person Account whose `Name` was selected in a query and not assigned is rejected with `INVALID_FIELD_FOR_INSERT_UPDATE` and the captured message, before any trigger runs. Updates that select only `Id` or `RecordTypeId` still succeed. Captured shapes only. Other Person and business Account shapes keep their earlier behavior. Upserts with an explicit Person Account type report the captured error details.
- **Reference-only `SObjectType` reads (Apex API 62.0 and 67.0).** A bare read of a reference-only `SObjectType` in anonymous Apex is rejected as captured. Named classes keep their earlier behavior.
- **Flow null comparisons (Apex API 62.0 and 67.0).** Decisions that compare a null value now run on the Currency action route and on before-delete flows, as captured.
- **Notifications and page references (Apex API 62.0 and 67.0).** Notification precedence, page reference shape, and `ViewAllFields` hiding at API 62.0 follow the captured rows.
- **`System.runAs` (Apex API 62.0 and 67.0).** Describe snapshots are restored when `runAs` exits, and revoked permissions are observed only in the captured test context.
- **Visualforce.** Installed-package components resolve by `namespace__Name` in access metadata. A request reuses the user's time zone across record display requests. Rendering reuses bounded expression syntax between renders.
- **LWC URL and HTML sanitizers (Apex API 59.0 and 67.0 rows).** `javascript:` URLs, including mixed-case and encoded forms, receive the captured `https://` prefix. HTTP, FTP, relative, protocol-relative and empty values are unchanged, and other schemes keep their earlier handling. The local HTML-purify helper import fails closed, as native deployment rejects it. Stock `formattedRichText` is unchanged.
- **Warm test cache.** The warm test cache now keeps false field flags. Before, a warm single-worker run could differ from a fresh run on those fields. Run `glade test clear-cache` if a result looked different between warm and fresh runs.
- **`glade dev` selectors.** Selectors match full test names, and help says so.
- **Scratch features.** The feature list Glade reads from scratch definitions is one registry, deduplicated without regard to case. `glade.yml` features are unchanged.
- **Database commands.** A project mismatch keeps its diagnostic ahead of the Flow identity guard.

### Speed

- Parsing, schema and semantic analysis: adapter line starts are searched instead of rescanned, XML repair is skipped when a file has no ampersand, schema members and namespace scans are indexed and shared, and repeated field scopes in method bodies are reused.
- The startup cache is reused when only file timestamps change, and the semantic cache publishes a shared snapshot.
- Building the test org no longer decodes each standard object's describe twice: key prefix and triggerable flags come from a generated table. On a two-test project this removes about 20% of the instructions a run retires; v0.3.4 startup is within about 2% of v0.3.3.
- String operations stream UTF-16 conversion, scalar describe results no longer keep full graphs, popped VM stack slots are cleared, and fixture records avoid one extra clone.
- No speed claim is made for whole projects beyond the appendix measurements.

### Contributor and CI changes

- **Test parallelism and sharding.** Tests for the VM, command line, semantic analysis and Visualforce can be sharded (`GLADE_VM_SHARD`). Child processes re-executed by a test drop the shard selector. A duration table plans shards, and new tests get a nonzero estimate. The Visualforce suites run 64 V13 rows per worker and check the V09 heap every 20 rows.
- **Race workflow.** A `main` push starts Race after CI completes. Push runs skip full preparation, and provisioning steps are named and bounded.
- **CodeQL.** The fast pull request job uses complete diff ranges. An incomplete scan still warns and does not fail.
- **`scripts/ci-local-all`** runs every required CI lane locally. Cancelling it stops the CodeQL evaluator and its child.
- **Conformance guards.** A test-first conformance test may merge only with its fix or a counted carried record. Skip-guard callers and pinned gap-guard files are audited.
- **Release gates.** The tools build is checked before release gates, extension tests run before the shared payload build, and release authority is gated.
- **Visualforce prerequisites** are documented in `docs/AI_SETUP.md`: Node, Playwright and Chromium.

### Known issues

- **Exposed listeners and project routes.** On an exposed listener, project Apex routes (Apex REST, Visualforce controllers and Lightning actions) still accept the `X-Glade-Client` header without a token. The docs list them as unauthenticated. v0.3.5 will require the capability or an issued token on every API route of an exposed listener, with an explicit opt-out for intentional public demos.
- **Concurrent anonymous execution.** Concurrent anonymous-execute requests to the local `glade server` can race in semantic analysis on a shared index. This predates v0.3.4 and is fixed in v0.3.5. Send anonymous-execute requests one at a time until then.
- **Salesforce Winter '27 drift.** v0.3.4 conformance tracks Summer '26 captures. Rows where Winter '27 behaves differently are pinned as known divergences, and tracking the current release is planned for v0.3.5. One drift set (reference-only surfaces at API 62 to 66) was captured on one org on 2026-11-02. Two later fresh orgs did not reproduce it and answered like Summer '26, so it may be uneven rollout and not a stable change.
- **CodeQL.** The fast job reports an incomplete analysis on very large changes as a warning, not a failure.
- The Visualforce browser conformance tests need Node, Playwright and Chromium; on a runner without them they cannot pass. That is an environment limit.
- The known-failure ledger is unchanged from v0.3.3; the carried security, locale and crypto differences recorded there still apply.

<a name="v033"></a>

## v0.3.3 - 2026-10-31

v0.3.3 adds asynchronous SOAP callouts and the captured CPU-limit message. It
tightens upsert, Person Account, locale, and record-access behavior to captured
Salesforce results, and it extends Flow formula and action-output handling. API
labels list the source versions checked against captured results; where a label
names two versions, no other was captured. Changes that applied a captured row
only to its own shape say so, and other shapes keep their earlier behavior. The
supported windows and hosted boundaries remain in
[release policy](RELEASE_POLICY.md#salesforce-api-versions).

### Behavior to check when upgrading

- **Caches.** The semantic, platform, test-runtime, and debug-adapter caches
  carry new versions (`sema-v74`, `salesforce-platform-v59`,
  `apextest-runtime-v16`, debug-adapter cache 13), and the startup cache is at
  version 15. The first command after upgrading rebuilds them and runs slower
  once. If an old compile error persists, run `glade test clear-cache` once.
- **CPU limit message (Apex API 62.0 and 67.0).** When a synchronous run
  exhausts the CPU limit, the uncatchable `System.LimitException` now carries
  the captured message `Apex CPU time limit exceeded`. The reported limit stays
  10,000 ms and the 60,000 ms asynchronous cap is unchanged. The estimate is
  still work-based, not wall-clock time.
- **Standard pricebook in tests (Apex API 62.0 and 67.0).** With
  `SeeAllData=false`, a test no longer sees a standard pricebook that existed
  before the test started, and calling `Test.getStandardPricebookId()` does
  not make it queryable. A pricebook the test creates is visible. With
  `SeeAllData=true` the pre-existing pricebook is visible.
- **Person Account fields (Apex API 62.0 and 67.0).** A project that reads or
  sets Person Account fields, such as `FirstName` on `Account`, must declare
  the `PersonAccounts` feature. Set it under `org: features:` in `glade.yml`,
  list it in the scratch definition Glade reads, or ship Person Account
  metadata (a Person Account record type or `__pc` fields). Without that
  evidence Glade reports `GLADESEMA019` ("Field does not exist") the way
  Salesforce does in an org without Person Accounts. Some projects that
  compiled under v0.3.2 now report this at compile time. Glade does not infer
  the feature from field references in source. State and country code fields,
  such as `Order.ShippingStateCode`, likewise need `StateAndCountryPicklist`
  in the scratch definition.
- **Upsert and duplicate rules (Apex API 62.0 and 67.0).** An upsert by custom
  external key that inserts a record now evaluates the active duplicate rule. A scalar upsert that updates a
  record evaluates it when the matching value changed and the prior value was
  not blank. This applies to the captured shape only: one active, same-object,
  exact-match rule on a non-blank Contact `Email` with `NullNotAllowed`. A test
  that relied on such an upsert passing silently can now fail with
  `DUPLICATES_DETECTED`.
- **Person Account upsert (Apex API 62.0 and 67.0).** `Database.upsert` that
  creates a Person Account with an explicit null `RecordTypeId` is rejected
  with `INVALID_CROSS_REFERENCE_KEY`. Omitting the field is accepted. Upserts
  that update an existing record are unchanged.
- **User locale (Apex API 62.0 and 67.0).** `User.LocaleSidKey` values outside
  the captured list are rejected with the captured diagnostic. Update was
  captured. Insert and upsert use the same engine check and are inferred.
- **Unknown custom fields (Apex API 62.0 and 67.0).** When a project pins a
  hash-verified schema snapshot that asserts `fieldsComplete` for an object,
  reading an undeclared custom field on that object is a compile error.
  Without that assertion the object stays open.
- **Hash codes and JSON maps (Apex API 62.0 and 67.0).** `System.hashCode` on
  a directly built record returns the captured value for an empty record and
  for one with Name, LastName, or Industry set. `JSON.serialize` on a Map with a null key
  throws `System.JSONException: Unable to serialize a map with a null key.`
- **Checkbox reads (Apex API 62.0 and 67.0).** For a custom Checkbox field with
  a default of true, an omitted or null value reads `false` through the field
  and `null` through `get()`. Inserting an explicit null is rejected with
  `INVALID_TYPE_ON_FIELD_IN_RECORD`.

### Apex semantics and queries

- **Asynchronous SOAP callouts (Apex API 62.0 and 67.0).**
  `System.WebServiceCallout.beginInvoke` and `endInvoke` run. A continuation
  builds its request, mocks time, counts the callout, and delivers a String
  response to its callback. The captured null arguments, option lengths,
  missing or empty bodies, escaped values, and namespace mismatch follow the
  native rows. The four-argument form is rejected before it is deferred.
- **Record access in queries (Apex API 62.0 and 67.0).** `UserRecordAccess`
  fields such as `MaxAccessLevel` come from the running user's assigned
  grants, including Modify All Records, and not from the profile name. At API
  67.0 the source policy applies even when a query names `SYSTEM_MODE`; at
  62.0 an explicit `USER_MODE` keeps its captured result. Invalid fields keep
  the earlier error order.
- **Translated queries (Apex API 62.0 and 67.0).** With a French user language,
  `FORMAT` on currency and date fields, `toLabel` on a translated standard
  picklist value, and predicates on translated labels follow the captured
  rows. Currency scale and sign are kept. A language without the translation
  falls back to the stored value. Translations apply only when `glade.yml` lists the language under
  `org.features`, as `TranslationLanguage-fr`, and the project carries the
  matching standard value set translation metadata. Captured rows cover `Account.Industry`; other
  fields and languages are not generalized.
- **Describe field maps (Apex API 62.0 and 67.0).** A copy of a describe field
  map normalizes reads and keeps the keys you supply when you write. `clear()`
  on the original `getMap()` result is allowed, and copies made after a clear
  are empty. `put`, `remove`, and `putAll` on the original are rejected, as
  captured.
- **Required fields on insert (Apex API 62.0 and 67.0).** A failed insert that
  lacks a required field, such as Account `Name`, Contact `LastName`, or
  Opportunity `Name`, reports the captured row details in the exception.
  Inserts from asynchronous Apex keep their earlier exception behavior.
- **FileEvent publication (Apex API 62.0 and 67.0).** In a named class,
  publishing a single `FileEvent` compiles, with or without a null callback.
  Anonymous publication is still rejected. Other event types and callback types
  are not changed.
- **Commerce cart helper (Apex API 62.0 and 67.0).** A `CartExtension`
  calculator class can call the public `shippingPromotions` helper with a
  `CartCalculateCalculatorRequest`. Overriding it, or passing another argument
  type, is rejected.
- **Duplicate class keys (all source API versions).** When two sources define
  the same class key, load order is now stable: namespace and name ascending,
  with equal keys kept in append order. This is local ordering. Which
  duplicate Salesforce would pick is not established.

### Runtime, DML, and platform APIs

- **AutomatedProcess user (Apex API 62.0 and 67.0).** The
  AutomatedProcess user is seeded with the `America/Los_Angeles` time zone,
  as captured. A user that already has an explicit time zone keeps it.
- **Visualforce and Lightning Apex requests (Visualforce API 59.0 and 67.0,
  Apex API 62.0 and 67.0).** Requests reuse the frozen project runtime instead of rebuilding it for each
  render. Methods registered in a request overlay appear in the remoting
  script. Captured page projection and remoting rows are unchanged.
- **Plugin manifests.** On Linux, reading a plugin manifest retries up to five
  times, 25 ms apart, when the executable is briefly busy. Other errors and
  cancellation return at once.

### Schema, metadata, and projects

- **Metadata names (Apex API 62.0 and 67.0).** `QualifiedApiName` on
  `EntityDefinition` and `FieldDefinition` for project-owned custom schema
  matches the describe name, so namespaced and `__c` filters find their rows.
  Standard objects and non-project metadata use the earlier names.
- **Schema snapshots (Apex API 62.0 and 67.0).** A snapshot that omits
  `fieldsComplete`, a partial schema, an external-package schema, and a
  project metadata overlay stay open to unknown fields. Writes and safe
  navigation keep their earlier behavior.

### Flows

- **Formula bindings (Apex API 62.0 and 67.0).** In record-triggered
  before-save and after-save Create flows, a String variable without a default
  starts as null. An Assignment resolves a bare name shared by a String
  variable and a record field to the variable. Create and Custom Error
  formulas use the same binding. An explicit record reference stays distinct.
  Subflows, invocable interviews, other trigger modes, and non-String
  variables keep their earlier handling.
- **Apex action outputs (Apex API 62.0 and 67.0).** Copying an unassigned text
  collection output gives null. Adding a null text element gives a one-element
  list holding null. An unassigned text output reads null. An undeclared
  assignment target is rejected at deployment.

### Performance

Measured changes are small. The table compares v0.3.3 with the v0.3.2 source
on full project test runs over unchanged inputs: three rounds of base, head,
head, base per project, on one macOS host, medians of retired instructions and
peak memory from `/usr/bin/time -l`. Normalized test outcomes were identical in
all 36 trials, and each admitted trial started with at least 35% free memory.
The change measured is the optional-field gate index for standard objects.

| Open-source project | Instructions | CPU time | Peak memory |
| --- | ---: | ---: | ---: |
| Sample-code project | 348.6B to 331.4B (-4.9%) | 27.6 s to 26.7 s | 2,021 to 2,018 MiB (-0.1%) |
| Rollup library | 752.8B to 747.5B (-0.7%) | 66.7 s to 65.0 s | 2,081 to 2,101 MiB (+1.0%) |
| Logging framework | 1,177.8B to 1,171.1B (-0.6%) | 119.6 s to 113.7 s | 1,851 to 1,854 MiB (+0.1%) |

Block-scope bindings keep a two-slot local snapshot for small blocks and fall
back to the earlier map for larger or case-colliding ones. On one VM
hot-loop test, measured on a quiet host with three base, head, head, base rounds and six processes per side,
median instructions fell from 35.29B to 33.45B (-5.2%) and median peak memory
from 242.6 to 218.6 MiB (-9.9%). Every round favored the new build. This is one
loop shape, not a project run.

Two other changes are not claimed as gains. Sharing the project runtime across
Visualforce requests showed -5.2% median instructions on one project, driven
by one round (-5.7%; the other two were -0.1%), with a +20.6% median
peak-memory rise. An identical-binary control moved by up to 0.7% between
rounds. The other two projects moved by less than 1% in instructions. A change
that tried to cut global describe scratch storage and one that discarded
oversized idle workers were both reverted after they missed the bar.

### Development and CI

Required CI now runs twelve Apex test shards and runs the VM and CLI packages as
isolated jobs. A gofmt gate checks every tracked Go file and fails when the file
list cannot be built. A nightly job runs the timing-sensitive tests 20 times on
Linux and macOS and fails if a listed test is missing or any run fails. New
data-driven conformance tests record captured behavior for abstract interface
overrides, merge-conflict markers, missing-dependency receivers, metadata
dependency shapes, Flow loop relationships and action dependencies, async stack
depth, and `Date.parse` shapes. They change no product behavior. The generated
capability and known-gap reports and the release-evidence wording were
refreshed. They remain selected summaries, not a full inventory.

### Known issues and verification limits

The CodeQL scan on large changes does not finish its queries within its time
budget. On pull requests and tags that change many files, about ten of thirty
queries complete before the budget ends, and the job reports the analysis as
incomplete. The v0.3.2 release had the same result. The scan is complete for
small changes. Release verification does not treat an incomplete CodeQL scan as
proof of absence of findings. Finding the cause is planned work.

The Race workflow on `main` is red on every push because of timing. The
`internal/vm` CI lane runs close to its 20 minute limit and has timed out on
first attempts. The Visualforce V09 clicked-controls conformance case at API
59 flaked in CI before passing. The Visualforce
V-series tests fail on some remote hosts but pass in CI.

The permissive custom-object CRUD/FLS defaults described under v0.3.0 remain.
Do not infer default-deny equivalence from local Standard User tests.

Asynchronous SOAP callouts return String responses only. Other response
schemas and hosted transport are not captured and stay unsupported.

`UserRecordAccess` follows direct assignments. Permission set group grants, and
nested projections on `Asset`, `Contract`, `Order`, and `Pricebook2`, keep the
earlier result because no capture covers them.

Duplicate-rule checks on upsert cover the one captured rule shape. Other rule
shapes, list and bulk upserts, and multi-item or `MatchBlanks` rules keep their
earlier behavior. A duplicate report is queued only for one matching report
rule and one matched record. These are local choices, not a claim that
Salesforce behaves this way. The Person Account change covers one record per
call. Mixed and larger lists, the API 67.0 denial message, limit accounting, and
installed namespaced record types were not captured.

`User.LocaleSidKey` rejection rests on sampled values. An undescribed alias that
Salesforce accepts could be rejected here. The locale-specific insert and upsert
wrappers share the engine path and are inferred, not separately captured.

Hash codes follow the captured shapes only. Queried records, other field types,
and other objects keep their earlier hash. `JSON.serialize` rejects a null map
key in the one-argument top-level form. Nested maps, `serializePretty`, and
`JSONGenerator` were not captured.

Translated queries cover French and `Account.Industry`. Child projections and
query-locator paging share that path with no locale row of their own. For an
invalid `TYPEOF` target, the error class matches and the message text does not.

The CPU figures are estimates. The synchronous message comes from one capture
per API version. The asynchronous exhaustion message and the cost of row-heavy
work are not calibrated.

Standard pricebook isolation covers the standard pricebook only. Other
pre-existing pricebooks, query handles, paging, and Visualforce and Lightning
hosts are not captured. A pre-existing `Account` under `SeeAllData=true` is not
modeled.

Flow formula bindings cover the captured String shapes. Relationship Id
targets of non-text types keep their earlier resolver. Action-output behavior
covers unassigned text collections; empty collections and other collection
types are not established.

Describe-map `clear()` through the field wrapper is rejected at compile time,
as captured, and has no runtime change. `FileEvent` handling is limited to the
captured scalar and null-callback forms. Metadata `QualifiedApiName` changes
apply to project-owned custom schema; whether they explain every missing
metadata row in larger projects was not verified.

The v0.3.2 disclosures remain unless changed above, including the 99 reference-only standard object names, the Flow
action and before-delete routes with Currency variables, and the
contract-resolution types, which were captured at API 62.0 and 67.0 only.
Committed platform-event delivery timing, deferred Flow execution, fuzzy and
cross-object duplicate matching, and transaction and callout boundaries beyond
the captured cases are not established. Hosted Experience Cloud, approval
routing, email and notification delivery, and PDF rendering fidelity remain
outside the local contract. DataWeave, ConnectApi, and Slack remain excluded
and unsupported. Execute Anonymous eligibility remains 65.0, 66.0, 67.0, and
68.0.

### Install and verify

Release archives remain supported on macOS and Linux for AMD64 and ARM64.
Follow [checksum and attestation verification](INSTALL.md#security-verification).
Upgrade with `glade update`, then run `glade version` and
`glade doctor --project .`. Check the cache guidance above before rerunning
project tests. Publication and artifact verification remain subject to the
[release gate](RELEASE_POLICY.md#release-gate).

<a name="v032"></a>

## v0.3.2 - 2026-10-30

v0.3.2 makes offline test runs use less CPU and memory. It also closes more
gaps against captured Salesforce results in Apex, Flow, SOQL, standard objects,
and project loading. API labels list the source versions checked against
captured results; where a label names two versions, no other was captured. The
supported windows and hosted boundaries remain in
[release policy](RELEASE_POLICY.md#salesforce-api-versions).

### Behavior to check when upgrading

- **Caches.** The semantic, platform, test-runtime, and debug-adapter caches
  carry new versions. The first command after upgrading rebuilds them and runs
  slower once. If an old compile error persists, run `glade test clear-cache`
  once.
- **Scratch-definition features (Apex API 62.0 and 67.0).** A scratch
  definition now decides whether `WebStore`, `Quote`, and `QuoteLineItem` exist.
  A plain Developer definition has none. `OrderManagement`, or `B2BCommerce`
  with `Communities` and `commerceSettings.commerceEnabled`, provides
  `WebStore`; `Quotes` provides `Quote` and `QuoteLineItem`. `B2BCommerce` with
  `Communities` alone provides none. A project with no scratch definition keeps
  all three.
- **Setup-stage record types (Apex API 62.0 and 67.0).** Record types under
  `unpackaged/pre` and `unpackaged/post` count as project evidence, with or
  without `cumulusci.yml`, and make `RecordTypeId` available on the standard
  object. Without a record type, `RecordTypeId` is still rejected.
- **Restricted picklists (Apex API 62.0 and 67.0).** Standard restricted
  picklist fields reject values outside their list on insert and update. A test
  that saved an undeclared value can now fail with the native error.
- **CPU time (Apex API 62.0 and 67.0).** `Limits.getCpuTime()` and the CPU limit
  use a deterministic estimate of Apex work, in milliseconds. A test that
  compared it with wall-clock time, or expected a given loop count to exhaust
  the limit, needs rechecking.
- **Text and order (Apex API 62.0 and 67.0).** `Database.update` failure text,
  `JSON.serialize` field order, and some compile diagnostics now use the
  captured forms. Tests that match them exactly may need new values.
- **Unknown namespaces (Apex API 62.0 and 67.0).** A static call through a
  namespace the project neither declares nor loads is a compile error. Units
  that depend on it are excluded and the other tests still run.
- **EmailMessage (Apex API 62.0 and 67.0).** At source API 67.0, inserting an
  `EmailMessage` with a non-null `ToIds` fails with
  `FIELD_INTEGRITY_EXCEPTION`; 62.0 through 66.0 accept it. At 62.0, a message
  with only `ToIds` no longer gets an extra automatic relation.

### Apex semantics and queries

- **Qualified types (Apex API 62.0 and 67.0).** Type positions such as fields,
  parameters, generics, and `new` stay deferred. A project class that shadows a
  platform name does not block `System.<platform type>.Nested`. A class literal
  with a missing suffix, such as `Known.Missing.class`, resolves to the nearest
  enclosing type.
- **Inner types (Apex API 62.0 and 67.0).** Inner classes, interfaces, and
  exceptions that share a platform type's name keep their own identity in
  parameters, Map keys, `catch` clauses, and receivers. Invalid uses are
  rejected with the captured diagnostics.
- **Exception constructors (Apex API 62.0 and 67.0).** A custom exception
  subclass compiles when its parent declares only parameterized constructors.
  An explicit `super(...)` call to a private `(String, Integer)` constructor is
  rejected; protected and public ones are accepted.
- **Schema aliases and JSON access (Apex API 62.0 and 67.0).**
  `DescribeFieldResult.class` equals `Schema.DescribeFieldResult.class`, and
  `Type.forName` with the short name skips same-named nested source classes,
  for the four captured aliases. `@JsonAccess` with `never` is enforced for
  callers in source namespaces and dependencies and for top-level calls on the
  class itself.
- **Trigger diagnostics (Apex API 62.0 and 67.0).** An invalid trigger
  reference keeps its source spelling. A class with omitted visibility reports
  the native message first. Trigger local types no longer leak into the caller.
- **Queries (Apex API 62.0 and 67.0).** An invalid `WHERE` clause on a `COUNT()`
  query reports its error before the scalar-count route rejects the call. An
  unquoted numeric literal compared with a String, picklist, textarea, or Id
  field is rejected, including in `IN` lists and SOSL. `getPopulatedFieldsAsMap()`
  keeps `SELECT` order, and an `AggregateResult` omits unselected `GROUP BY`
  fields. Using an undeclared custom field on a fully declared object is a
  compile error.
- **Record JSON (Apex API 62.0 and 67.0).** `JSON.serialize` on a queried
  record keeps `SELECT` order, omits untouched null fields, and places parents
  after scalar fields. Pretty output uses inline array delimiters. Queried
  currency and coordinate values keep their field scale. A typed round trip
  does not import a stored foreign key the payload omitted.
- **Lookup filters (Apex API 62.0 and 67.0).** A literal such as `A, B` matches
  any listed value, and `notEqual` matches none. Equality against a blank date
  is rejected. Record type labels that contain commas match.
- **Regular expressions (Apex API 62.0 and 67.0).** A premature regex timeout,
  or one from a search suspended in flight, is retried. `String.split` and
  `Pattern.split` across a process suspend and resume on Linux return their
  parts. This fixes the v0.3.1 known issue.

### Runtime, DML, and platform APIs

- **DML (Apex API 62.0 and 67.0).** An all-or-none `Database.update` whose first
  failing row has an Id reports `Update failed. First exception on row N with
  id ...`, as the `update` statement does; other overloads keep their text. An
  upsert that inserts a record with an unmatched Id enforces active duplicate
  rules. Division in custom validation rules follows the captured results.
- **Default permissions (Apex API 62.0-67.0).** When the running user lacks
  object-create access, `Security.stripInaccessible(CREATABLE)` removes a
  custom `Name` field. At API 67.0, `Database.countQuery` on an inaccessible
  custom object raises `System.SecurityException`.
- **ObjectPermissions and notifications (Apex API 62.0 and 67.0).** Inserting
  `ObjectPermissions` with an explicit null `ParentId` fails, and at API 62.0
  its describe field map hides `PermissionsViewAllFields`. Custom notification
  sends validate the type Id, title, target, and recipients with the captured
  messages. Hosted delivery is not provided.
- **Other platform fixes.** `PermissionSetLicenseAssign` is a setup object for
  mixed DML (Apex API 62.0 and 67.0). The REST `/limits` payload, including the
  Composite wrappers, no longer lists `apps`, `glade`, or
  `DailyBulkV2IngestJobs`. Parallel test methods that rebind the global
  describe no longer write shared keys, which removes a concurrent map race.

### Schema, metadata, and projects

- **Commerce types (Apex API 62.0 and 67.0).** `WebStore` has the
  `OptionsAutoFacetingEnabled` field, and a Boolean set to null on it reads
  `false`. `InventoryCartCalculator` declares `calculate`.
  `commercestorepricing.ContractResolutionRequest` and `ContractResolutionResponse`
  are rejected with "Type is not visible". `Case.SourceId` is available.
- **Standard constructors (Apex API 62.0 and 67.0).** `Contact`, `Lead`, and
  `PricebookEntry` constructors reject fields absent from the captured org.
  Configured fields and unqualified object names are still admitted.
- **Reference-only object names (Apex API 62.0 and 67.0).** 99 standard object
  names that fields reference but that have no describe, such as
  `ActivationTarget`, follow captured rows: source references are rejected and
  lookups return null. `FieldServiceMobileExtension` is accepted in named Apex
  bodies and rejected in anonymous source.
- **Custom Address fields (Apex API 62.0 and 67.0).** Custom compound Address
  fields expose their components, support component and compound `WHERE`
  filters and `DISTANCE`, and report the captured validation and describe
  results. A queried compound reads null until selected, and DML on that record
  keeps it. `Address` converts to `Location`.
- **Person Accounts (Apex API 62.0 and 67.0).** Profile record type mappings set
  the default for Person Account and Business Account inserts, and an explicit
  person record type is kept. An explicit null person `RecordTypeId` is rejected
  on insert and upsert statements. At API 67.0, a scalar user-mode upsert
  without an Id checks create access.
- **Visualforce dependency access (Visualforce API 62.0 and 67.0).** Access
  metadata may name pages and classes from loaded dependencies with the
  `ns__Name` spelling. The dotted `ns.Name` spelling is rejected.

### Flows

- **Entry logic (Apex API 62.0 and 67.0).** Start filter logic such as
  `1 OR (2 AND 3)` is evaluated, with `AND` binding tighter than `OR`. Function
  forms such as `NOT(1)` and malformed numbered logic warn, and function forms
  fall back to `AND`.
- **Null comparisons (Apex API 62.0 and 67.0).** Decisions that compare a Number
  or Currency variable with null follow the captured results on typed,
  subflow, before-save, after-save, and async routes. A null Number or Currency
  operand in `Add` or `Subtract` counts as zero, including loop-item fields.
- **Formulas (Apex API 62.0 and 67.0).** Constants are inlined, so
  `TODAY() + {!const}` evaluates. Custom Error text renders merge fields in the
  captured `en_US` forms. Decision formulas resolve
  `{!GetRecords.RecordType.DeveloperName}` and interview variables, and a bare
  name shared by an interview variable and a record field reads the variable.
  A decision that compares a field with `$Record__Prior` no longer matches
  every update. Update Records assigns `$Record.Relationship.Id`.
- **Apex action outputs (Apex API 62.0 and 67.0).** An automatic Apex action
  output assigns its first list element to a record field, and a DateTime
  assigned to a Date field keeps its GMT date. Empty, null, extra, and
  faulting results follow the captured cases. A Create flow batches its Apex
  action call; three records were captured.
- **User context (Apex API 62.0 and 67.0).** `$User.Id` and `$Profile.Name` follow
  `System.runAs` in Flow entry criteria, decision formulas, workflow criteria,
  validation rules, and assignment rules. A Standard User who created a Lead
  can read it after an assignment rule moves it to an empty queue.
- **Subflows and lookups (Apex API 62.0 and 67.0).** Subflows receive selected
  records, collections, and scalars from the parent. Text converts to Number
  and Picklist fields as captured. A record type Id of another object is
  rejected on insert and update.
- **Scheduled paths and time zones (Apex API 62.0 and 67.0).** Past-due paths
  run through the post-commit job; test contexts suppress deferred delivery.
  `Europe/Paris` is supported, with a daylight name mirrored from Berlin.

### Performance

Full project runs use less CPU and memory, and finish about 2.5 to 3 times
sooner on one quiet macOS arm64 host. The table compares v0.3.2 with v0.3.1 on
`glade test` over unchanged project inputs: three rounds of base, head, head,
base per project, medians. Normalized test outcomes were identical in every
trial (1,449 outcomes for the logging framework, 830 for the rollup library,
and 322 for the sample-code project), exit codes matched, and peak memory did
not rise in any trial.

| Open-source project | Instructions | User CPU | Peak memory |
| --- | ---: | ---: | ---: |
| Logging framework | 1,985B to 1,151B (-42.0%) | 275.0 s to 108.9 s (-60.4%) | 2,301 to 1,859 MiB (-19.2%) |
| Rollup library | 2,290B to 765B (-66.6%) | 205.4 s to 66.0 s (-67.9%) | 3,202 to 2,192 MiB (-31.5%) |
| Sample-code project | 654B to 336B (-48.6%) | 78.8 s to 26.2 s (-66.8%) | 2,151 to 2,046 MiB (-4.9%) |

Individual changes, measured with `glade test --no-cache`. Normalized outcomes
were identical in each comparison. Gains are not additive.

- **Shared schema and workers.** Test workers share the frozen schema, describe
  data, and prepared standard definitions, and idle workers join a running
  class. Against v0.3.1: the logging framework -24.5% instructions and -6.9% peak
  memory, the rollup library -56.6% and -33.1%, the sample-code project -1.2%
  and -23.7%.
- **Bulk DML and VM hot paths.** Bulk DML publishes records in batches, and
  enum, describe, and exception lookups skip repeated scans. Instructions:
  logging framework -7.6%, rollup library -6.6%, sample-code project -42.9%.
- **Describe sharing and ensures.** Field describes share their field maps:
  logging framework -8.3% instructions and -8.9% peak memory, rollup library
  -1.2%, sample-code project -1.3%. Ensures on prepared standard objects are
  no-ops that keep the shared schema: rollup library -16.0%, sample-code
  project -14.5%, logging framework +0.2%.
- **Frontend cache.** Warm `glade check` uses 57.0%, 63.7%, and 26.0% fewer
  instructions, and warm named test runs 32.4%, 30.9%, and 8.2% fewer, on
  the logging framework, rollup library, and sample-code project. Cold and
  first runs are within 1%.
- **Missing dependencies.** `test` and `check` on a project with an unloaded
  dependency skip unusable graph work: median instructions -30% and peak memory
  -1.2% to -6.2% on a synthetic project.

### Known issues and verification limits

The permissive custom-object CRUD/FLS defaults described under v0.3.0 remain.
Do not infer default-deny equivalence from local Standard User tests. The
default custom object and field permission model for project permission sets is
not part of this release.

Address custom compound fields whose components are not linked, with a shape
Glade infers from the project, read null. Linked components work.

Flow bare-token precedence between an interview variable and a same-named
record field is fixed for decision formulas only. Assignment, record-create,
and custom-error formulas, and variables without a default, are unchanged.

`Limits.getCpuTime()` is a deterministic work-based estimate in milliseconds,
not wall-clock time. Its exhaustion message differs from Salesforce's. A bare
anonymous `@future` call runs inline under the synchronous cap.

`LocaleSidKey` restricted-picklist enforcement is not included and stays
carried. Restricted-picklist configuration fields such as `Division` are not
enforced.

`commercestorepricing.ContractResolutionRequest` and `ContractResolutionResponse`
are rejected as "Type is not visible" at Apex API 62.0 and 67.0. Salesforce
documents the contract-resolution call from API 68; API 68 and later were not
captured here and keep the earlier acceptance.

The 99 reference-only standard object names follow captured rows at Apex API
62.0 and 67.0. Other surfaces are not captured: describe of
`FieldServiceMobileExtension`, trigger signatures, and mixed API versions.

Flow action routes and before-delete routes with Currency variables, and
before-delete flows that create records inside decisions, are local
boundaries. Duplicate-rule enforcement on upsert covers unmatched Id insertion
only. Package-qualified record type matching keeps its earlier matcher.

Committed platform-event delivery timing, deferred Flow execution, fuzzy and
cross-object duplicate matching, and transaction and callout boundaries beyond
the captured cases are not established. Hosted Experience Cloud, approval
routing, email and notification delivery, and PDF rendering fidelity remain
outside the local contract. DataWeave, ConnectApi, and Slack remain excluded
and unsupported. Nested names under a known platform root, such as
`System.Http.Unknown`, are still accepted at compile time. The v0.3.0
disclosures remain: the API 62.0 release-notes inventory gap and the anonymous
Flow fault `Error ID` difference. Execute Anonymous eligibility remains 65.0,
66.0, 67.0, and 68.0.

### Install and verify

Release archives remain supported on macOS and Linux for AMD64 and ARM64.
Follow [checksum and attestation verification](INSTALL.md#security-verification).
Upgrade with `glade update`, then run `glade version` and
`glade doctor --project .`. Check the cache guidance above before rerunning
project tests. Publication and artifact verification remain subject to the
[release gate](RELEASE_POLICY.md#release-gate).

<a name="v031"></a>

## v0.3.1 - 2026-10-26

v0.3.1 refines offline Apex, Flow, Visualforce, and LWC behavior against
captured Salesforce results. It adds change data capture delivery, assignment
and duplicate rule execution, Person Account field mirroring, and graceful
test stops. API labels identify the source
versions a change applies to. The supported windows and hosted boundaries remain
in [release policy](RELEASE_POLICY.md#salesforce-api-versions).

### Behavior to check when upgrading

- **Duplicate rules (Apex API 62.0-68.0).** The standard duplicate rules are
  active by default, as in a native scratch org. A project can deactivate a rule
  for an object by declaring that `DuplicateRule` with `isActive` set to
  `false`. Inserts and updates that matched no rule before can now fail with
  `DUPLICATES_DETECTED`.
- **Stopped test runs (all source API versions).** `glade test` JSON output
  reports the new status `stopped` when a run is stopped, and watch mode emits a
  `watch.stopped` event. A stopped run exits with a failing status and keeps the
  completed cases. Scripts that matched only the earlier status values must
  accept `stopped`.
- **Inner types (Apex API 62.0-68.0).** Inner-type names now resolve through
  their lexical owners. Code that depended on the earlier resolution of a name
  shared with a platform type should be rechecked.
- **Test cache.** If an old compile error persists after upgrading, run
  `glade test clear-cache` once.

### Apex semantics and queries

- **Inner types (Apex API 62.0-68.0).** An undotted name that resolves through
  lexical or inherited scope to a project inner class, enum, or interface binds
  to that inner type, including when it shares a name with a `System` or
  `Schema` type. Other classes keep the platform type. Inner-type method errors
  are reported before the enclosing type's own, and only genuinely missing
  inner-enum statics are rejected; `values()`, `valueOf()`, `name()`, and
  `ordinal()` keep working.
- **Enum methods (Apex API 62.0-68.0).** Methods called on type-qualified enum
  constants are validated, and `name()` and `ordinal()` stay visible when a
  project class shadows the platform enum's name.
- **Anonymous throw (Apex API 62.0-68.0).** Statements after a top-level
  `throw` in anonymous Apex remain accepted; nested direct throws keep the
  unreachable-code diagnostic.
- **Commerce cart types (Apex API 62.0-68.0).** `CartItem` and
  `CartDeliveryGroup` inherit `CommerceObject`, and `CartItemList` cannot be
  constructed directly.
- **Batchable and Queueable contracts (Apex API 62.0-68.0).** A class that
  extends a platform superclass is checked against the inherited abstract
  `Batchable` contract. The duplicate generic rule applies only to platform
  superclasses, not project `Batchable` hierarchies.
- **Id values (Apex API 62.0-68.0).** Ids keep their 15- or 18-character
  display form through async boundaries, typed returns, and Object equality;
  Id equality does not depend on that form.
- **Access levels (Apex API 62.0-68.0).** `AccessLevel` values keep their
  identity across clone and async boundaries, and source enums are
  distinguished from platform enums.
- **Blob and describe text (Apex API 62.0-68.0).** User classes that hold Blob
  fields retain ordinary fields, and namespaced describe and type text follow
  the native forms.
- **Regular expressions (Apex API 62.0-68.0).** `String.split` with a plain
  literal separator no longer depends on the regex engine's clock, preserves
  grapheme and numeric backreference handling, and keeps its error results.
- **Dependency artifacts (Apex API 62.0-68.0).** Loaded artifact types retain
  their declaring owner and inner-class identity.
- **Reachability (Apex API 62.0-68.0).** Anonymous Apex rejects statements
  after an unconditional throw and applies its own conditional reachability
  rules.
- **Inline queries (Apex API 62.0-68.0).** Leading comments do not hide inline
  queries, and query keywords used as typed local names remain declarations.
- **Schema tokens (Apex API 62.0-68.0).** Qualified schema field collections
  resolve through the semantic checker.
- **Increment expressions (Apex API 62.0-68.0).** Numeric increment expressions
  retain their operand types; invalid postfix assignment targets are rejected.
- **Query timestamps (Apex API 62.0-68.0).** Inline SOQL and SOSL preserve
  timestamp boundaries instead of treating their colons as bind markers.
- **SOQL binds (Apex API 62.0-68.0).** Bind expressions accept safe navigation.
- **SOQL formulas (Apex API 68.0).** `FORMULA('expression')` predicates execute
  in `WHERE`; source API 62.0-67.0 rejects this syntax.
- **Relationship projections (Apex API 62.0-68.0).** Parent and grandchild
  projection keys retain canonical field and relationship casing.
- **Partial standard parents (Apex API 62.0-68.0).** SOQL keeps the open-field
  fallback for standard parents extended by partial project metadata. This
  fallback does not relax SOSL field validation.
- **Query relationships (Apex API 62.0-68.0).** Relationship names in queries
  resolve to their schema targets, including `TYPEOF` custom objects, and
  invalid schema metadata is attributed to the code that depends on it.
  REST child relationships are ordered by lookup field.
- **Hierarchy settings (Apex API 62.0-68.0).** User-mode queries of hierarchy
  custom settings check setting access before row sharing, including the API
  67.0 source default. `ViewAllCustomSettings` grants are honored.
- **SOSL dates (Apex API 62.0-68.0).** Scalar filters evaluate numbered date
  ranges and retain null members in temporal filter lists. The range syntax
  does not extend to unrelated filter forms.
- **JSON cycles (Apex API 62.0-68.0).** Public serializers reject circular
  collection references with `JSONException`.
- **JSON ids (Apex API 62.0-68.0).** Blank-Id and custom-scope JSON changes are
  limited to the shapes covered by captured results.
- **Field metadata queries (Apex API 62.0-68.0).** `FieldDefinition` queries
  enforce the parent projection required to identify the owning entity.
- **Generic JSON records (Apex API 62.0-68.0).** Generic SObject decoding
  initializes the standard schema needed by local Execute Anonymous requests.
- **Record casts (Apex API 62.0-68.0).** Casting an SObject to a same-named
  project class raises `TypeException`.
- **Trigger clones (Apex API 62.0-68.0).** Collection deep clones of read-only
  trigger records are writable.
- **Collection identity (Apex API 62.0-68.0).** Record Map views retain their
  list type tokens, and String-keyed Map `putAll` validates incoming keys.
- **Set clones (Apex API 62.0-68.0).** Cloning a populated Set isolates its
  lookup cache from later changes to either Set.
- **Method access (Apex API 62.0-68.0).** Calls through declared field receivers
  enforce the declared receiver's access rules.
- **Exception types (Apex API 62.0-68.0).** System exception declarations,
  inheritance, catch matching, and read-only trigger faults retain their
  platform exception identities.

### Runtime, DML, and platform APIs

- **Queue job IDs (Apex API 62.0-68.0).** `System.enqueueJob` returns an
  18-character Id, including its options overload. Async transactions allocate
  job identities from shared org state.
- **Async callbacks (Apex API 62.0-68.0).** Inherited static methods do not
  satisfy async interface callbacks. A platform superclass can supply required
  `Batchable` callbacks.
- **Async depth limits (Apex API 62.0-68.0).** Stack-depth, future-from-future,
  and `executeBatch`-from-future guards follow the captured rules. A future
  submitted by a drained Queueable is accepted but not run, schedule nesting and
  first-level Queueable `stopTest` admission match native results, and uncapped
  Queueable children are rejected during the test drain. The local
  inherited-depth error applies to unstopped test contexts only.
- **Callouts after DML (Apex API 62.0-68.0).** Pending-work guards apply at HTTP
  and SOAP callouts, are cleared at the test boundary and after `stopTest`, and
  survive savepoint rollback and release. Enqueue and email callout guards are
  limited to the captured overloads.
- **Queue boundaries (Apex API 62.0-68.0).** `Test.stopTest()` rejects child
  enqueues without an admitted depth limit and reports inherited depth overflow
  with `AsyncException`. Explicit child depth limits and finalizer children
  retain their separate admission rules.
- **Unconfigured endpoints (Apex API 62.0-68.0).** An unmocked HTTP callout in
  an org with no remote site or endpoint configuration raises a catchable
  `System.CalloutException` with the native "Unauthorized endpoint" text.
  Local runs make no network call.
- **Test-only calls (Apex API 62.0-68.0).** `Test.startTest()` called outside test
  context raises `FinalException`.
- **Scheduled tests (Apex API 62.0-68.0).** `Test.stopTest()` does not execute
  inner-class Schedulables or wait for them to settle.
- **Aborted schedules (Apex API 62.0-68.0).** Aborting a scheduled job removes
  its unreferenced job detail without reusing replacement identities.
- **Mixed DML (Apex API 62.0-68.0).** Anonymous execution enforces the captured
  setup/non-setup transaction restrictions. Partial Database operations return
  row failures, and async transactions track their restrictions independently.
- **Test sharing (Apex API 62.0-68.0).** The actual test entry method determines
  the sharing context used for execution.
- **Permission errors (Apex API 62.0-68.0).** User-mode object-denial messages
  follow the captured query and Visualforce cases. Scoped query denial rules
  remain distinct from unscoped queries; permissive local defaults remain a
  known issue below.
- **Approvals (Apex API 62.0-68.0).** Submission returns missing-process and
  already-pending errors. Mixed request lists collect failures before atomic
  rollback; workitem errors and query visibility follow local approval state.
  Hosted approval routing remains outside local support.
- **Standard events (Apex API 62.0-68.0).** Publication and insert validation
  distinguish supported scalar and list cases. Unsupported standard-event
  operations keep explicit errors.
- **Task references (Apex API 62.0-68.0).** A missing `Task.WhatId` parent
  returns `INVALID_CROSS_REFERENCE_KEY`, and a wrong-type parent returns
  `FIELD_INTEGRITY_EXCEPTION`. A deleted parent still returns
  `ENTITY_IS_DELETED`.
- **Email activities (Apex API 62.0-68.0).** `saveAsActivity` persists a
  completed Email Task for Contact and Lead targets and validates `WhatId`
  against Task relationships first. A Lead `WhatId` is rejected per message with
  `INVALID_ID_FIELD`. `EmailMessage` accepts the insertion-only `ToIds` input
  on insert. Disabled logging and partial or all-or-none sends are unchanged.
- **Async Flow paths (Apex API 62.0-68.0).** Committed record-triggered Flow
  paths run in a fresh async transaction against the saved record and are
  cancelled on rollback. They do not appear as `AsyncApexJob` rows.
- **Test user calendar and clock (all source API versions).** The test user's
  calendar and clock can be configured; see the configuration reference.
- **Feature parameters (Apex API 62.0-68.0).** Declared feature parameters are
  loaded, and overrides in tests stay isolated from runtime clones.
- **Heap accounting (Apex API 62.0-68.0).** Heap roots count retained callers,
  user statics, and shared references once, and async callbacks exclude the
  submitting frame. The heap limit itself is unchanged.
- **API availability (Apex API 62.0-68.0).** Availability tables admit
  `Crypto.verifyHMac` and `AuthProviderTokenResponse.idToken` from API 62.0.
- **Reflection (Apex API 62.0-68.0).** Reflected `System.UserInfo` values can be
  constructed. `Limits` and `Finalizer` retain constructor errors, and calls
  through the `Finalizer` interface reject concrete-only methods.
- **Knowledge arguments (Apex API 62.0-68.0).** The local article archive call
  accepts article Id values and null archive dates within its supported
  signature; this does not provide hosted article publication.
- **Hosted API errors (Apex API 62.0-68.0).** Local analytics and notification
  boundaries return captured validation errors without providing hosted
  delivery or analytics services.

### Change data capture and platform events

- **Change events (Apex API 62.0-68.0).** Successful DML writes feed a
  rollback-aware change journal. Final record values are delivered to existing
  change-event subscribers as Automated Process, matching bodies are coalesced,
  and entities selected in a deployed `ChangeEvents` channel deliver without
  explicit test enablement. Unconfigured entities stay disabled. Changes made
  in test setup are replayed into each test method. Anonymous test-only calls
  throw a catchable `TypeException`.
- **Delete, merge, and upsert (Apex API 62.0-68.0).** Cascade deletes, merges
  (each merged duplicate reports a delete), and external-ID upserts deliver
  change events.
- **Event field shapes (Apex API 62.0-68.0).** Account change events use the
  captured field shapes.
- **Change events (Apex API 62.0-68.0).** Standard and custom change-event
  schemas expose the captured base fields and accept custom change-event
  triggers. Schema availability alone does not establish event delivery.
- **Event-triggered Flows (Apex API 62.0-68.0).** Platform-event Flows run
  Create, Delete, Loop, Decision, and Chatter elements with the subscriber's
  Automated Process user scoped to Apex triggers. Anonymous event Flows run
  after the transaction, not before delivery. This does not establish hosted
  delivery timing.

### Assignment and duplicate rules

- **Lead and Case assignment rules (Apex API 62.0-68.0).** Source and Metadata
  API assignment rule files are loaded and run after after-triggers and before
  workflow and Flow. Default and explicit selection, ordered criteria, formula
  and boolean filters, per-record options, and the owner-update trigger pass
  follow the captured results. Unknown rule Ids are ignored; conflicting
  headers raise the captured `UnexpectedException`.
- **Assignment and saves (Apex API 62.0-68.0).** Owner updates run in chunks of
  200 with the original result indices. Before and after `addError` rows return
  as `SaveResult` failures, and atomic callers roll back. Assigned owners are
  visible to record-create Flow formulas. `StandardController.save` ignores
  assignment options set with `setOptions`; later DML on the record applies them.
- **Duplicate rules (Apex API 62.0-68.0).** Inserts and updates evaluate active
  duplicate rules after custom validation. The first rule by sort order that
  finds a match decides: Block fails the row, Allow with Alert fails unless
  `DuplicateRuleHeader.allowSave` is set, and Allow with Report saves and
  records a `DuplicateRecordSet` on insert. Failures carry `DUPLICATES_DETECTED`
  and a `Database.DuplicateError`. Records saved by the same statement are not
  candidates. The default org seeds the standard duplicate and matching rules.
  Matching covers Exact items and the captured standard discriminators; fuzzy,
  cross-object, and Person Account matching are not enforced.
- **Duplicate queries (Apex API 62.0-68.0).** `Datacloud.FindDuplicates` and
  `FindDuplicatesByIds` return the active rules' results with match records and
  raise the native `HandledException` messages for null, empty, mixed-type, and
  oversized requests.
- **Duplicate metadata (Apex API 62.0-68.0).** Duplicate and matching rules
  retain runtime definitions, and references to undeclared matching rules do not
  produce loader warnings.

### Person Accounts

- **Contact mirrors (Apex API 62.0-68.0).** With `PersonAccounts` enabled,
  declared Contact custom fields are mirrored onto Account as `__pc` fields with
  isolated metadata and `__pr` lookups, and declared values stay synchronized.
  Absent `__pc` constructor fields on partial Account schemas are rejected.
- **Required fields (Apex API 62.0-68.0).** The Contact Required flag is kept
  on the mirrors and enforced for Person Account records only; Business Accounts
  are unaffected and no mirrored Contact defaults reach them.
- **Formulas (Apex API 62.0-68.0).** Mirrored formulas translate standard
  Contact references through the Person Account mapping, and calculated reads
  work in Flow. Placeholders inferred from source never become Person Account
  fields.
- **Retrieved projects (Apex API 62.0-68.0).** A project that holds the
  `PersonAccount` record types retrieved from an org is treated as having
  `PersonAccounts` enabled, without a scratch-definition feature. A project
  with no such evidence still rejects Person Account fields.

### Standard field policy

- **Constructor gates (Apex API 62.0-68.0).** Constructors enforce the captured
  field set on anonymous, named, test, and project routes. Missing
  double-underscore fields on standard objects are rejected, complete managed
  and external definitions no longer infer absent fields, and loaded Account
  metadata cannot bypass Person Account rejection.
- **Standard fields (Apex API 62.0-68.0).** A 17-field catalog supplement adds
  missing Account, Lead, Contact, and Order fields with their field attributes.
  Constructors, dynamic access, queries, DML, and describe share this metadata.
- **Platform child relationships (Apex API 62.0-68.0).** Custom objects expose
  additional platform child fields and relationships. Empty queried child
  accessors resolve correctly, and persisted local orgs receive field repairs.
- **Native metadata defaults (Apex API 62.0-68.0).** Fresh metadata defaults
  apply when metadata is stored, the null-versus-false checkbox access split is
  kept, and declared fields survive generated overlays.
- **Picklists and currency (Apex API 62.0-68.0).** Standard picklist defaults,
  `Group.Type` values, and captured currency describe attributes survive schema
  overlays.
- **Standard records (Apex API 62.0-68.0).** Dynamic field and relationship
  access on standard records validates against the standard catalog before
  schema installation. Each org seeds the `AllInternalUsers` Group; an empty
  org has at least one Group and the first user-created Group Id ends in `002`.
  Seeds stay isolated between orgs and survive local data reset.

### Schema, metadata, and projects

- **Email services (Apex API 62.0-68.0).** Project email-service metadata seeds
  local setup rows. Invalid definitions are skipped with file-specific warnings
  instead of aborting the project; handler edits invalidate those warnings.
  This does not receive external email.
- **Profiles (Apex API 62.0-68.0).** Local org creation seeds standard and
  community profile identities. Community profile availability remains bounded
  by the configured local feature shape.
- **Security setup (Apex API 62.0-68.0).** Project permission metadata supplies
  additional local grants and administrator setup rows.
- **Network metadata (Apex API 62.0-68.0).** With Communities enabled, configured
  Network files supply local Network records. Watch and Git-based test selection
  recognize these files and supplemental metadata roots. This does not create
  hosted sites, guest users, or a hosted request context.
- **Network feature settings (Apex API 62.0-68.0).** An explicit scratch setting
  of `communitiesSettings.enableNetworksEnabled: false` keeps Networks disabled
  even when the feature list contains `Communities`.
- **Site and Network tests (Apex API 62.0-68.0).** `Site.login` and
  `Network.forwardToAuthPage` return null in test context.
  `Network.createExternalUserAsync` returns null with Communities enabled and
  raises `NoAccessException` when disabled; these calls do not provision users.
- **Malformed tabs (Apex API 62.0-68.0).** Invalid unrelated custom-tab metadata
  does not prevent custom-tab access fields from loading.
- **Dependency roots (all source API versions).** Declared local packages
  resolve from configured dependency paths and retain their manifest package
  declarations. Metadata generation admits loaded sibling and dependency roots,
  including package directories outside the project root.
- **Dependency diagnostics (Apex API 62.0-68.0).** Unloaded dependencies receive
  specific diagnostics, including `Schema` aliases. Restoring a dependency also
  restores every reached trigger helper.
- **Package names (all source API versions).** Declared package names and
  aliases map to local source, with explicit mapping taking precedence. When two
  source files declare the same type, every route uses the native winner.

### Flows

- **Entry conditions (Apex API 62.0-68.0).** Before-save and after-save routes
  evaluate `IsChanged`; missing prior data alone does not turn an update into
  an insert. Record DML runs record after-save flows, not scheduled-flow bodies.
- **Record bindings (Apex API 62.0-68.0).** Subflows retain record inputs and
  outputs, including parent record variables and Get Records outputs used in
  lookup criteria. Invocable Apex actions can reach the same subflow path.
- **Scalar bindings (Apex API 62.0-68.0).** Null and scalar subflow inputs use
  the shared binding path, and formula outputs return to callers.
- **Text decisions and email (Apex API 62.0-68.0).** Triggered and interview
  paths retain scalar frames for text comparisons, negation, prefixes, and
  suffixes. Triggered email logging follows the captured action settings;
  invocable email boundaries retain their rejection results.
- **Record expressions (Apex API 62.0-68.0).** Flow formulas retain declared
  record resources. Parent updates resolve their targets through schema
  metadata; lookup null checks and scalar update sources retain their values.
- **Input types (Apex API 62.0-68.0).** Record-value and Apex-action input
  validation distinguish supported Boolean and Integer inputs. Integer failures
  use the caller's error envelope instead of a single shared error shape.
- **Event and scheduled interviews (Apex API 62.0-68.0).** Anonymous event
  delivery reaches local event flows. Delete and event flows retain supported
  record effects; scheduled-flow bodies can run through explicit interviews.
  This does not establish wall-clock scheduling or hosted delivery timing.
- **Parent audit values (Apex API 62.0-68.0).** A parent-record assignment from
  the system `LastModifiedDate` of the triggering record sees the system
  timestamp, as captured. Subflow inputs, lookup criteria and other readers keep
  returning null for that value.
- **Unsupported subflows (Apex API 62.0-68.0).** Before-save and platform-event
  flows reject unsupported Subflow elements during loading.
- **Deferred paths (Apex API 62.0-68.0).** Loading and cloning retain deferred
  Flow path graphs and scheduling metadata. This preserves metadata rather than
  claiming deferred execution.

### Visualforce and LWC

- **Local PDF output (Apex API 62.0-68.0; Visualforce API 59.0-68.0).**
  `Blob.toPdf` / `PageReference.getContentAsPDF` local stand-in returns a
  deterministic, valid minimal PDF; it is not Salesforce's renderer; rendering
  fidelity is not emulated. The text writer preserves option-label spacing.
  CSS, tables, images, and embedded fonts are not rendered. See
  [PDF configuration](CONFIG.md#pdf-rendering) for an external renderer.
- **Page content (Apex API 62.0-68.0; Visualforce API 59.0-68.0).**
  `PageReference.getContent` returns HTML for pages without `renderAs="pdf"`.
  `pdf.command` applies to Visualforce rendering; `Blob.toPdf` uses the local
  writer.
- **Page content in tests (Apex API 62.0-68.0).** `getContent` and
  `getContentAsPDF` raise `VisualforceException` in test context, including calls
  through helpers and triggers. Anonymous rendering remains available.
- **Output formatting (Visualforce API 59.0-68.0).** `apex:outputText` formats
  typed parameters and additional number and date patterns across rendering
  routes. English date-style expansion is limited to `en_US`.
- **Logger (LWC API 59.0-68.0).** The local host resolves `lightning/logger`; `log()` returns `undefined`
  without sending Event Monitoring data.
- **Barcode scanner (LWC API 59.0-68.0).** The desktop scanner API exposes its
  unavailable-device behavior in the local host; this does not provide camera
  scanning.

### CLI, doctor, and test daemon

- **Stopped runs (all source API versions).** Stopping `glade test`, a queued
  request, a daemon-backed run, or a watch loop returns the completed cases
  with the status `stopped`, the reason, and a failing exit code. Watch mode
  drains active runs for up to two seconds and emits a final `watch.stopped`
  event with the completed cases, summary, and exit code. Per-test timeouts stay
  separate from stopping the whole run, and a stop reports its status even if
  artifact creation fails. Graceful debug stops stay off the DAP output stream.
- **Setup advice (all source API versions).** `glade doctor` and failed-test
  hints explain the org setup and dependencies a project needs, only when the
  code or metadata shows platform evidence.
- **Daemon shutdown (all source API versions).** `glade test daemon stop`
  waits for active-request cleanup before reporting that the server stopped.
  Stop an old server with its original binary before upgrading.
- **Aggressive GC (all source API versions).** `glade test --gc-aggressive`
  uses `GOGC=off` with a finite soft memory limit. With an unlimited memory
  limit it falls back to `GOGC=50`, so automatic heap collection stays enabled.
- **Test cache identity (all source API versions).** Semantic caches include
  executable content in their identity. If an old compile error persists after
  upgrading, run `glade test clear-cache` once.
- **Project snapshots (all source API versions).** Daemon and one-shot runs
  retain the loaded project snapshot and its declared source roots when
  generating metadata.
- **First use (all source API versions).** Concurrent first-use requests, in
  one process or several, share one toolchain installation, including through
  configured home routes.
- **Impact reports (all source API versions).** `glade test --impact-json`
  writes optional per-test execution summaries. The input inventory remains
  incomplete, so these artifacts cannot authorize skipping tests. See
  [impact trace limits](LOCAL_TESTING.md#per-test-impact-traces).

### Performance

- **Startup and cloning (all source API versions).** Standard-object stubs
  load from an embedded pack. Runtime clones share frozen schema, describe
  data, class maps, and derived indexes while isolating mutable state.
- **Collection and schema work (all source API versions).** Primitive Sets,
  record alias lookups, map coercions, standard-event checks, and schema
  overlays avoid repeated work. List writes invalidate alias indexes so later
  reads see updated values. No new benchmark result is claimed here.
- **Alias updates (all source API versions).** Updating a record held in
  several static or scope lists uses an occurrence index instead of rescanning
  every list. In a synthetic loop of 4,000 records, retired instructions fell
  from about 39 billion to about 1.6 billion, with identical results.
- **Relationship targets (all source API versions).** Relationship targets and
  standard-definition catalog entries are prepared once and reused across
  clones, and qualified String and List member calls avoid a per-call
  allocation. No new benchmark result is claimed for these.
- **Runtime hot paths (all source API versions).** Statement trace payloads are
  built only when used, XML token positions are counted incrementally, and
  `mid`, `left`, and `right` reuse ASCII classification. No new benchmark result
  is claimed here.

### Known issues and verification limits

The permissive custom-object CRUD/FLS defaults described under v0.3.0 remain.
Do not infer default-deny equivalence from local Standard User tests. The
captured restricted-user `CREATABLE` stripping and API 67.0 plain `COUNT()`
denial differences remain relevant.

Committed platform-event delivery timing, deferred Flow execution, fuzzy and
cross-object duplicate matching, and transaction and callout boundaries beyond
the captured cases are not established by the changes above. Hosted Experience
Cloud, approval routing, email delivery, and PDF rendering fidelity remain
outside the local contract. DataWeave, ConnectApi, and Slack remain excluded and
unsupported.

Qualified platform type and receiver validation is unchanged from v0.3.0: a
dotted receiver or type path that names a known first segment followed by an
unknown tail is still accepted. A stricter rule was withdrawn from this release.

On Linux, a `String.split` or `Pattern.split` that is running when the host
process is suspended and resumed can return the unsplit input or an empty list
instead of the parts. The regex engine's coarse clock stays stale after the
resume and ends the search early. Fixed in v0.3.2.

The API 62.0 release-notes inventory gap and anonymous Flow fault `Error ID`
difference listed under v0.3.0 remain disclosed. Execute Anonymous eligibility
remains 65.0, 66.0, 67.0, and 68.0; loading older Apex does not extend support.

### Install and verify

Release archives remain supported on macOS and Linux for AMD64 and ARM64.
Follow [checksum and attestation verification](INSTALL.md#security-verification).
Upgrade with `glade update`, then run `glade version` and
`glade doctor --project .`. Check the cache and daemon guidance above before
rerunning project tests. Publication and artifact verification remain subject
to the [release gate](RELEASE_POLICY.md#release-gate).

<a name="v030"></a>

## v0.3.0 - 2026-10-22

v0.3.0 expands offline Salesforce development support: Apex 62.0-68.0, LWC and
Visualforce 59.0-68.0. Supported local behavior remains bounded by the
[compatibility policy](COMPATIBILITY.md) and the hosted-service limits below.

### What is new

- `glade playground --example refinement-service --once` now materializes a
  testable managed demo project without starting a server. It refuses to replace
  a non-empty managed workspace unless `--reset-on-start` is explicit.
- `glade doctor` now reports project and config failures with scoped recovery,
  the project Apex API default, LWC and local-data advisories, and the boundary
  that Salesforce was not contacted. Its JSON schema advances to `1.1` with
  explicit `readinessScope: "apex"` and `apexReady` fields.
- The five-minute Quickstart verifies a clean check and exactly one named test,
  and separates Apex source, LWC bundle, local HTTP route, and Salesforce
  validation contracts.
- **Apex semantics.** The supported source window is 62.0 through 68.0; LWC and
  Visualforce support spans 59.0 through 68.0. Runtime fixes improve method and
  interface dispatch, namespace-qualified and shadowed names, casts, collection
  behavior, null handling, and exception outcomes. Source, component, and HTTP
  endpoint versions remain independent.
- **SOQL.** Query fixes cover bind values, including DateTime literals,
  conditional predicates, relationship projections, aliases, and
  namespace-qualified fields.
- **DML and triggers.** Record validation, queried-child updates, partial-save
  results, trigger context and exception behavior, and rollback handling now
  cover more Salesforce cases.
- **Flows.** Local execution handles more entry and changed-to-meet conditions,
  delete criteria, action chains, record inputs and outputs, record routing,
  and subflow fault details.
- **Permissions and FLS.** Additional fixes cover profile and permission-set
  grants, object and field access checks, and security-mode query and DML
  behavior. See the default-access gap under Known issues.
- **Platform APIs and metadata.** The local standard-library surface and
  metadata behavior cover more cases, alongside local LWC services and
  Visualforce previews within their documented boundaries.
- **Experience Cloud and Network.** The local `Communities` feature supplies
  Site and Network schema for local development. Enable it with `org.features`
  or a supported scratch-definition setting; this does not provision a hosted
  Experience Cloud site.
- **Permission-set pre-assignment.** `test.permissionSets` and
  `test.permissionSetGroups` assign project permission metadata to the running
  test user before class initialization and `@TestSetup`. Custom permissions,
  CRUD, and FLS grants from those assignments are available to tests. See
  [test user permissions](CONFIG.md#test-user-permissions).
- **Performance.** Runtime and test startup work avoid repeated schema and index
  setup and reduce selected reflection and refresh costs.
- **CLI.** `glade test --json` identifies classes excluded by compile gates in
  `excludedClasses`. Flow and workflow warnings in test progress show their
  source file, diagnostic code, and detail.

### Behavior to check when upgrading

Consumers of `glade doctor --json` should recognize schema `1.1` before relying
on `status` or `exitCode`: those fields now describe Apex check/test readiness,
while LWC-toolchain and local-data health remain independently reported.

- Stop old test servers with the original binary before upgrading. If a daemon
  uses an incompatible protocol, `glade test daemon stop` reports an error and
  preserves its socket and PID file so it can still be stopped.
- Compile errors exclude the invalid class, dependent classes, and triggers
  referencing it. Unrelated tests still run; any exclusion exits `1`.
- The default local running user uses `America/Los_Angeles`. Set
  `TimeZoneSidKey` explicitly for inserted `System.runAs` users. Checked heap
  caps are 10,000,000 bytes for synchronous and Scheduled Apex, and 25,000,000
  for Queueable, future, and Batchable execution; local heap accounting
  remains approximate.
- Projects that use Person Account fields must declare the feature: set
  `org: features: [PersonAccounts]` in `glade.yml` (or enable it in a scratch
  definition Glade reads). Glade no longer infers `PersonAccounts` from field
  references in source, so undeclared use now fails instead of being enabled
  silently.
- State/country code fields such as `Order.ShippingStateCode` now require the
  `StateAndCountryPicklist` feature in the scratch definition, matching native
  Salesforce behavior.
- Cold standard objects now validate fields on dynamic access; unknown fields
  raise `SObjectException`.
- Custom metadata record identity preserves the owner namespace separately
  from the metadata type's namespace, including `NamespacePrefix` and
  `QualifiedApiName`. Owner-qualified lookup strings retain their separately
  checked `getInstance` rules.
- Assignment and explicit casts between unrelated concrete record-list types
  can raise `TypeException` even for empty lists. The checked method-return
  conversion can succeed and retains the runtime list type.
- Ordinary Apex exceptions from platform-event subscribers during
  `Test.stopTest()` do not fail the enclosing test; writes before the exception
  remain visible. Retry/checkpoint handling and internal VM errors are separate.
- Local org and platform-user identities are deterministic fixtures. The
  default Organization ID is `00D000000000mH2`; Automated Process has a separate
  user ID rather than the next sequential User ID. Avoid constructing expected
  platform identities with counters.
- Source API 43.0 and earlier has captured legacy null reads for omitted fields
  after assigning to a queried root record. API 44.0 and later retain the
  missing-field error. This does not extend the supported source window below
  62.0; see [language compatibility](APEX_LANGUAGE_COMPATIBILITY.md#legacy-queried-record-reads).
- The persistent test server now uses protocol 3. Stop the old server before
  upgrading and restart it with the new binary. Startup cache format 14 is
  rebuilt automatically when incompatible; see [cache and server upgrades](TEST_STARTUP_CACHE.md#upgrading-a-test-server).

### Install and verify

Install and verification steps are unchanged. Release archives remain available
for macOS and Linux on AMD64 and ARM64, with `SHA256SUMS.txt`, CycloneDX SBOMs,
and GitHub artifact attestations. Follow
[installation and security verification](INSTALL.md#security-verification).
Upgrade with `glade update`, then run `glade version` and
`glade doctor --project .`. Existing `glade.yml` files use the same format;
see [configuration](CONFIG.md) for the supported keys and timeout environment
variable.

### Known issues

- Apex source API below 62.0 is unsupported, including legacy 24.0, 29.0, 36.0,
  39.0, and 40.0 behavior. Loading older source does not establish support.
- With no profile metadata, local custom-object CRUD and FLS defaults are more
  permissive than Salesforce's default for a Standard User. Tests that depend on
  Salesforce's default-deny behavior need Salesforce verification.
- Tests that depend on hosted Experience Cloud `Network` records report
  unsupported behavior when the required hosted configuration is missing.
- DataWeave, ConnectApi, and Slack are excluded and unsupported.
- Execute Anonymous remains eligible only at source API 65.0, 66.0, 67.0, and
  68.0, independently of the wider Apex source support window.
- The checked Salesforce release contract covers source API 62.0 through 68.0.
  Its API 62.0 baseline release-notes inventory is one article short (1,471 of
  1,472): the source returned HTTP 200 with no versioned content, and the
  contract records the gap instead of an invented entry. Changes between API
  61.0 and 62.0 are therefore not established by the checked contract.
- Execute Anonymous output for a Flow fault omits the per-run `Error ID: n-n
  (...)` text that Salesforce prints; `@IsTest` output matches.
- Without project profile metadata, Glade keeps permissive custom-object
  CRUD/FLS for its local test user; Salesforce Standard Users may have no
  custom-object access. In captured restricted-user cases, Glade also retains
  `Name` during `CREATABLE` stripping and reports `QueryException` for an API 67
  plain `COUNT()` denial where Salesforce reports `System.SecurityException`.
  Native user-mode DML is denied, and plain DML is denied at API 67 without
  grants. See [test-user permissions](CONFIG.md#test-user-permissions).

The collection-iteration case that raises `System.FinalException` matches native
Salesforce behavior and is not a known issue.

These notes describe supported local behavior. They do not establish blanket
Salesforce parity or replace validation of hosted behavior.

## v0.2.15 - 2026-09-04

v0.2.15 hardens release provenance and the first-run path before wider public
adoption.

- First-run guidance initializes the bundled Playground sample before `doctor`.
  Runtime smoke initializes it before `check` and `test`, then requires a named,
  nonzero test result.
- Release and security documentation records the v0.2.14 product baseline, the
  v0.2.13 first-party plugins, platform-specific SBOM counts, and the install
  footprint.
- Release builds stage the shared payload outside the Git worktree and fail if
  the candidate is dirty, preserving the clean embedded revision required by
  the Salesforce correctness gate.
- `golang.org/x/text`, `nanoid`, and `postcss` receive targeted security updates.

Coverage includes the site release contract, release workflow and distribution
tests, runtime and distribution smoke tests, and the dependency checks in the
Security workflow.

Release archives remain supported on macOS and Linux for AMD64 and ARM64. Each
archive is published with `SHA256SUMS.txt`, CycloneDX SBOMs, and GitHub artifact
attestations. Follow the checksum and attestation steps in
[`INSTALL.md`](INSTALL.md#security-verification) before extracting an archive.

Upgrade with `glade update`, then run `glade version` and
`glade doctor --project .`. No migration is required for documented CLI flags,
persistent database schemas, or server API behavior. Known-gap diagnostics are
unchanged. Windows archives and historical-version parity remain unsupported;
the checked Apex source window remains 65.0, 66.0, and 67.0.

## v0.2.14 - 2026-09-04

v0.2.14 focuses on a reliable first local-Apex result, clearer product
boundaries, safer public feedback, and broader distribution dependency
inventory.

- The local Playground rejects source errors before cache reuse or execution.
  Invalid source cannot report Pass or change the local database. Warning-only
  diagnostics remain visible without becoming errors.
- The bundled `refinement-service` example avoids the reserved `number`
  identifier and includes `RefinementServiceTest.createsAndLabelsFileRow`.
  Shared runtime smoke now loads the example and requires a named, nonzero
  passing test. The published v0.2.13 sample does not include this fix.
- Onboarding distinguishes a real local sample from the website's illustrative
  replay. It explains PATH repair, source versus endpoint API versions, installed
  editor verification, advisory CI, and useful privacy-safe feedback.
- The support explorer includes every standard-library ledger row, with filter
  totals separate from curated autocomplete entries. Descriptions distinguish
  local behavior from hosted Salesforce services.
- Website light-theme terminal contrast, highlighting warnings, anonymous-Apex
  navigation, and legacy `/docs` redirects are corrected.
- Repository contribution and issue-report guidance now includes private-source
  precautions and direct private vulnerability reporting. Product source and
  distributions carry the canonical Apache License 2.0 and project notice.
- ZIP report export confines reads to the selected saved run, rejects linked
  entries, and publishes the archive without overwriting hard-linked source
  files. This change does not cover HTML export or every report reader.
- Local HTTP servers have a ten-second request-header timeout. VF/LWC previews
  require the existing explicit opt-in before binding beyond loopback.
- Bundled JavaScript dependencies receive targeted security updates. New
  archive inventory includes packaged LWC/Babel and VSIX dependencies; the
  extension includes bundled dependency notices. Published v0.2.13 inventory
  remains Go-only. Scanner triage is not a zero-findings security certification.
- Release archives include deterministic notice evidence for the Go distribution,
  linked Go modules, and the vendored parser, bound to the built binary hash.
  System/CGO notice sufficiency remains an owner/legal review boundary.

Upgrade with `glade update`, then run `glade version` and
`glade doctor --project .` inside your project. No Windows archive or
historical-version parity is introduced. Packaged targets remain macOS/Linux
AMD64 and ARM64; the checked source window remains 65.0, 66.0, and 67.0.

## v0.2.13 - 2026-09-03

- Updated site and release documentation consistency after the `v0.2.12` line:
  - Hardened immutable release publishing behavior and checks.
  - Synced the site release manifest and manual Pages build metadata.
  - Finalized release-readiness wording and consistency across docs/UI surfaces.

## v0.2.12 - 2026-09-02

Tagged v0.2.12 validation:

- The [tagged product validation](PRIVATE_CORPUS_ASSURANCE.md#tagged-v0212-product-validation)
  passed `private-corpus-001` check exit 0/0
  diagnostics and tests 12,315/12,315 with 0 failed/compile/runtime/unsupported;
  `private-corpus-002` check exit 0/0 diagnostics and tests 782/782 with the
  same zero failures.
- The public corpus covered 86 projects with 40 expected/40 observed
  diagnostics, zero missing/unexpected/unclassified, and an exact identity
  multiset match. Public diagnostics are the known baseline, not passes.
- The Salesforce tagged-release gate recorded 475/475 pass, zero
  fail/inconclusive, and cleanup PASS. This final tagged validation is separate
  from the published v0.2.11 surface snapshot and does not claim blanket
  Salesforce parity.

Salesforce release upgrades:

- Added moving-correctness support for source API 65.0, 66.0, and 67.0 while
  retaining endpoint API 60.0, 65.0, 66.0, and 67.0. The default remains 65.0;
  malformed or future Apex project versions and unsupported Execute Anonymous,
  LWC, or endpoint versions fail rather than silently falling back.
- Preserved valid historical Apex project versions through project loading,
  per-file analysis, `glade check`, `glade test`, and package artifacts without
  adding them to the checked 65.0-67.0 parity window. Historical versions
  receive no parity credit. Execute Anonymous and LWC bundle versions remain
  limited to the checked window.
- Made Apex semantic availability, LWC module availability, REST and Tooling
  routing, anonymous execution, DAP, playground caching, and org bindings keep
  their explicit source or endpoint API version.
- Added generated availability tables from the checked Salesforce release
  contract, including API-versioned Tooling discovery and explicit unsupported
  boundaries for `System.IntegrationTest` and `PlatformEventMigration`.
- Added release-bound behavior for API 66 complex LWC expressions, invocable
  parameter constructor visibility, and Automated Process `WITH USER_MODE`,
  plus API 67 `<details name>`, elastic async-limit keys, sharing defaults, and
  database user-mode defaults.
- Kept hosted-only Named Credentials identity-provider changes, Invocable Apex
  REST actions, and OpenAPI specification generation as tested, explicit
  non-parity instead of claiming local runtime support.
- Bound each release inventory to an exporter-generated source receipt that
  preserves the exact Atlas family hashes and the `latest` current-only LWC
  source/filter provenance.
- The Salesforce promotion gate now checks generated drift, installs the real
  LWC compiler, rejects binaries not built from the named clean commits,
  records candidate hashes and the complete Go test event log, and closes exact
  surface, behavior, source, endpoint, org-profile, release-note, and
  no-fallback denominators before promotion.
- Standard SObject instance-field assignments no longer produce a static-field
  diagnostic.
- Project-referenced numeric fields no longer depend on whether an integer or
  decimal literal was observed first.
- Custom platform-event `EventUuid` and `ReplayId` fields now resolve for Apex
  access and SOQL queries.

Local checks and releases:

- Local-test progress event rendering is serialized so concurrent workers
  cannot corrupt terminal or NDJSON output.

Distribution and upgrades:

- The release workflow publishes parser-capable macOS and Linux archives for
  AMD64 and ARM64, `SHA256SUMS.txt`, CycloneDX SBOMs, and provenance
  attestations. Verify the checksum and run `glade doctor` as described in the
  [distribution workflow](https://github.com/glade-sh/glade/blob/v0.2.12/docs/DISTRIBUTION_WORKFLOW.md).
- No migration is required for documented CLI flags, database schemas, or server
  API behavior. The default local API version remains `v65.0`.
- Known hosted gaps remain explicit in
  [KNOWN_GAPS.md](https://github.com/glade-sh/glade/blob/v0.2.12/docs/KNOWN_GAPS.md).
  Local deterministic mocks and explicit non-parity outcomes are not hosted
  Salesforce support.

## v0.2.11 - 2026-08-12

Glade v0.2.11 expands checked Salesforce compatibility, publishes exact-candidate
private-corpus assurance, and makes local correctness and release checks faster
without broadening the documented support boundary.

Salesforce compatibility and private-corpus assurance:

- Expanded API 67-backed compiler, semantic, schema, standard-library, and VM
  contracts used by the frozen two-repository private corpus. The product
  default local API version remains `v65.0`; API 67 is the comparison contract,
  not a silent default-version change.
- Replayed every required project check and real local test shard against the
  exact candidate. Both neutral repositories passed all eight authoritative
  replay records.
- Reconciled 321 observed usage keys with zero unknown usage. The sealed result
  contains 184 required surfaces: 178 compile-ready and test-ready,
  54 runtime-parity-ready from fresh Salesforce proof,
  107 explicit zero-credit non-parity outcomes, and six hosted-deferred surfaces.
- Added a self-contained [private-corpus assurance explorer](https://glade.sh/private-corpus-assurance.html)
  for filtering the sealed outcome by namespace, repository, disposition,
  evidence, exclusion, and text. These overlapping, surface-specific outcomes
  are not a claim of blanket Salesforce parity.

Performance and correctness:

- Added an exact, checksummed semantic result cache for `glade check` and the
  local test semantic gate. Reuse is tied to immutable project source,
  companion metadata, schema, dependency, analyzer, platform, and option
  identity. Mismatched or corrupt entries fail closed.
- Bounded semantic results retained in a warm process and collapsed duplicate
  analysis work. `--no-cache` bypasses both disk and memory semantic reuse when
  a cache-independent run is required.
- Reduced repeated source reads, temporary allocations, startup-cache
  validation work, payload copies, and cache write I/O. Generation checks
  prevent a changed source or metadata snapshot from being published or
  returned as current.
- Expanded opt-in performance telemetry for cache provenance, source reads,
  allocation and garbage-collection cost, execution policy, and slow tests.
  These optimizations preserve Salesforce correctness and do not broaden the
  documented compatibility surface.

Local checks and releases:

- Split the local Go release proof into fail-closed package lanes with validated
  machine-readable results. The default remains serial for predictable memory
  use; parallel overlap requires an explicit maintainer choice.
- Made the site release proof run verification, unit tests, and the production
  build exactly once while checking that its source inputs stay unchanged.
- Added a measurement wrapper that records release check time, memory, file I/O,
  toolchain, commit, and caller-declared cache state without changing the
  correctness gate or priming caches.

Distribution and upgrades:

- The release workflow publishes parser-capable macOS and Linux archives for
  AMD64 and ARM64, `SHA256SUMS.txt`, CycloneDX SBOMs, and provenance
  attestations. Verify the checksum and run `glade doctor` as described in the
  [distribution workflow](https://github.com/glade-sh/glade/blob/v0.2.11/docs/DISTRIBUTION_WORKFLOW.md).
- No migration is required for documented use. The default local API version
  remains `v65.0`, and semantic cache entries are disposable and fail closed
  when their source, schema, dependency, analyzer, platform, or option identity
  changes.
- Known hosted gaps remain explicit in
  [KNOWN_GAPS.md](https://github.com/glade-sh/glade/blob/v0.2.11/docs/KNOWN_GAPS.md)
  and in the assurance snapshot. Local deterministic mocks, zero-credit
  non-parity outcomes, and hosted-deferred surfaces are not hosted Salesforce
  support.

## v0.2.10 - 2026-07-27

Glade v0.2.10 aligns local Apex language checks with Salesforce compiler
behavior for reserved and malformed identifiers, expands the checked compiler
rule set, and makes the compatibility gate faster and fail-closed.

Apex language compatibility:

- Added case-insensitive rejection for all 121 Salesforce reserved words in
  non-method Apex source identifier contexts, including `currency`, while
  preserving Salesforce's contextual method-name exceptions.
- Added checked identifier shape and length rules. Project parser diagnostics
  flow through `parse`, `check`, `test`, and LSP; anonymous `exec` fails before
  execution with its anonymous-parse diagnostic; and Apex rename rejects an
  invalid target before creating edits.
- Expanded compiler checks for annotations, declarations, types, inheritance,
  statements, triggers, web exposure, SOQL/SOSL, and source API-version
  behavior.
- Added a 400-row Salesforce language-rule evidence catalog. Every supported
  row points to its Salesforce evidence, expected outcome, owning subsystem,
  product regression test, and exact Glade commit.

Glade Tools and CI:

- Kept the routine Glade Tools pull-request gate bounded to five minutes. It
  validates the exact Glade commit pin, catalog structure, product-test
  pointers, and repository tests without waiting for an authenticated scratch
  org comparison.
- Fixed Darwin process-group cleanup in the Glade Tools comparison harness so a
  transient permission result keeps polling until cleanup is confirmed or the
  existing deadline expires.

## v0.2.9 - 2026-07-25

Glade v0.2.9 prepares a faster large local Salesforce test path while
tightening security and release safety. The changes preserve documented CLI and
test behavior; Salesforce remains the validation gate for supported local work.

Performance and compatibility:

- A controlled comparison used identical normalized 4,565-test legs. Each leg
  reported 4,561 passes and the same four 60-second cap timeouts. The optimized
  path reported 11.45% lower duration, 11.35% lower wall time, 8.00% lower
  maximum RSS, and 9.00% lower peak footprint.
- The exhaustive optimized 11,526-test corpus reported zero failures,
  unsupported results, load errors, compile errors, and internal errors.
- Test selection and result parity were preserved. The daemon, startup-cache,
  semantic, and local execution improvements underlying this comparison were
  already merged.
- This release preserves compatibility: it changes no documented CLI flag,
  fixture format, persistent database schema, or supported Apex behavior.

Security and release trust:

- Added filesystem/root confinement for plugin archives, playground workspaces,
  and static-resource reads, plus safe JSON serialization for LWC diagnostic
  data.
- Tightened CI attribution so required checks identify the exact commit they
  validated.
- The release workflow creates an absent release once. Existing release metadata,
  title, and body are reused without editing; a new uniquely named asset may be
  added, while a duplicate asset name fails instead of replacing published bytes.

## v0.2.8 - 2026-07-04

Glade v0.2.8 ships the local terminal UI, richer debug-log tooling, local data
import and record-management workflows, the LWC Workbench Console, and release
trust hardening after v0.2.7.

Terminal UI and local data workflows:

- Added `glade tui`, `glade test --ui`, and `glade db --ui` as terminal-first
  boards for project, test, data, and plugin workflows.
- Added `glade db import sf` so small Salesforce CLI org slices can seed local
  SQLite data by object, field list, raw SOQL, or importable-object discovery.
- Added `glade db ui`, a browser record manager for local SQLite data, with
  object-aware field controls, lookup filters, create/edit/delete/undelete
  actions, and project-schema checks before a DB is reused.
- Refreshed VS Code commands so Glade Home can launch the project, tests, data,
  and plugin TUI views from the current workspace.

LWC Workbench Console:

- Made `glade dev lwc` open the Workbench Console at `/` and `/lwc`, with
  Component Lab as the first workspace, route discovery, persistent builder
  context, debug panes, and runtime event capture.
- Added local builder search endpoints backed by project schema and optional
  SQLite data, so record-page setup can find objects and records without a
  hosted org.
- Improved the console layout, mobile viewport mode, diagnostics, and local
  route memory while keeping hosted Lightning parity limits explicit.

Apex debug log replay and editor analysis:

- Added Apex log parsing improvements, `.apexlog` language support, and smart
  editor analysis for navigation, folding, symbols, hovers, diagnostics, and
  source links.
- Added `glade debug replay` for dry-run anonymous Apex replay from
  source-backed log frames and tightened replay for execute-anonymous text log
  exports.
- Added `glade debug editor` and VS Code Apex Log commands for source-backed
  log inspection without requiring hosted replay debugging.

Docs and site:

- Reorganized the public site into workflow, module, and reference entry
  points, with screenshot-backed help articles for first checks, test runs,
  debug logs, CI setup, local data, and Salesforce data import.
- Refreshed public example naming around `refinement-service`, `FileRow`, and
  `refinement-local`, and removed stale maintainer-tool pages from the public
  site.
- Updated CLI, editor, local testing, local data, security, and install docs to
  match the current command surface.

Runtime, semantic checks, and performance:

- Fixed static collection alias propagation in the Apex VM, preserving shared
  list, set, and map values through static paths.
- Reduced same-ref collection alias rescans in local test runs, fixing the
  large-package data-mapping timeout while preserving nested map/list alias
  behavior.
- Reduced no-setup local test suite cost by reusing journal-backed org state for
  single-method test classes instead of cloning the runtime org for every test.
- Reduced root-scope check and standard object loading cost with lazy standard
  object name loading and tighter project-root handling.
- Reduced `glade check` semantic-analysis allocations for platform static field
  lookups, method-body cast/`instanceof` checks, and project-referenced schema
  inference scans.
- Reused content-addressed test startup-cache payloads on identical rewrites, so
  metadata/header refreshes do not replace unchanged runtime payload files.
- Hardened daemon-backed affected-test runs so warm `--daemon --changed-since`
  selections run all selected affected classes without expanding back to the
  full suite.
- Reduced internal sema package test wall time by running independent
  analysis-focused tests in parallel while keeping cache and allocation guards
  sequential.
- Added test-runner and code-intelligence hardening for selected-test routing,
  startup cache behavior, affected-test analysis, watch classification, SOQL,
  DML, Visualforce, and local server request paths.

Security and release trust:

- Added public security and trust docs, a repository security policy, checked
  release workflow wording, SBOM generation, and best-effort archive
  attestation steps.
- Kept release hosting product-facing through `glade.sh` and
  `downloads.glade.sh`, with plugin distribution staying on `plugins.glade.sh`.
- Hardened the VS Code extension packaging dependency graph by pinning patched
  transitive `form-data` and `undici` versions used by `@vscode/vsce`.

Verification and performance:

- Added focused tests for Apex log parsing, debug editor contracts, debug replay,
  terminal UI models, Salesforce data import, DB manager behavior, LWC Workbench
  Console behavior, VM aliasing, extension commands, and docs/site information
  architecture.
- Added release-readiness coverage for the new security workflow, release
  archive checks, smoke coverage, repo guards, site tests, and extension
  packaging.

## v0.2.7 - 2026-06-24

Glade v0.2.7 ships the release-prep fixes after v0.2.6.

Project configuration and release prep:

- Fixed project dependency discovery so case-variant paths that resolve to the
  same physical SFDX project are not loaded as separate managed-package source
  dependencies. This removes false duplicate-symbol diagnostics on
  case-insensitive filesystems while preserving real duplicate class detection.
- Refreshed the release-facing docs and site copy for project configuration,
  including namespace remaps, source-backed managed package dependencies,
  captured package artifacts, and package shims.

## v0.2.6 - 2026-06-24

Glade v0.2.6 ships the public-corpus semantic-check closure and a targeted
local-test throughput cut after v0.2.5.

Semantic checks:

- Added checked public-corpus gates for relationship fields, schema inference,
  standard symbols, static access, test-helper annotations, and type
  compatibility.
- Broadened schema inference, platform signature lookup, field-token handling,
  constructor/method checking, namespace-aware SObject member access, and
  project-owned diagnostic filtering for large Salesforce source trees.
- Expanded standard symbol coverage for common platform namespace spellings and
  added focused tests so public-project semantic regressions stay fenced.

Runtime and performance:

- Narrowed bulk DML SObject alias indexing to the record refs being written,
  while preserving Salesforce-style alias merge behavior and fallback
  boundaries.
- Reduced wall time on profiled large-package test methods without changing
  Salesforce DML, trigger, or alias semantics.

## v0.2.5 - 2026-06-23

Glade v0.2.5 ships the configuration, package-contract, and Salesforce surface
coverage changes after v0.2.4.

Project configuration and packages:

- Added `project.namespaceRemaps` so source-backed package dependencies can keep
  production namespace tokens while running locally under a different dependency
  namespace.
- Added managed-package artifact dependencies and `packageShims` so a project
  can compile against captured package contracts while supplying local test or
  runtime bodies only where needed.
- Documented `glade package capture` as the product bridge to the
  `@glade/orgpackage` plugin, keeping live org capture in first-party tooling
  while base Glade owns artifact loading, validation, diffing, and runtime use.

Semantic checks and runtime coverage:

- Expanded schema inference for package-style workspaces, relationship fields,
  standard SObjects, change events, namespace-token fields, and external managed
  package shapes.
- Closed the checked Apex docs surface contracts by adding generated contract
  data and platform symbol coverage for documented `System` and `Schema` type
  spellings.
- Broadened platform signatures, inherited member lookup, nested type
  resolution, package access checks, and SObject field/member handling for large
  namespaced source trees.
- Added Approval process runtime coverage and refreshed generated editor
  support data for the expanded platform surface.

Release engineering:

- Added release index generation and hardened release workflow publishing for
  `index.json`, per-version manifests, checksums, and latest manifests.
- Moved release asset handoff through GitHub Release assets so artifact storage
  quota does not block tagged releases.
- Kept support-map and configuration site docs aligned with the current
  product/plugin boundary.
- Reduced redundant generated sema coverage test work so the full Go suite stays
  under the default package timeout on release hardware.

## v0.2.4 - 2026-06-21

Glade v0.2.4 ships the semantic-check and release-hardening fixes after
v0.2.3.

Semantic checks:

- Explicit `System.*` names now beat local shadows for generated platform
  types, including platform constructors and methods.
- Standard namespace aliases now come from the generated platform symbol set,
  so newly indexed `System` types do not need one-off sema entries.
- Dynamic `Database.query(...)` and `Database.queryWithBinds(...)` results can
  flow through list indexing and `List<Object>` assignment where Apex permits
  it.
- Namespaced SObject fields and duplicate schema-object metadata are merged
  before query checks, reducing false missing-field diagnostics in package-style
  workspaces.
- Source-backed managed-package member types keep their namespace when they
  cross into a consumer project.
- Same-namespace source dependencies resolve inheritance and override checks
  without collapsing into local short names.
- Common SObject relationship fields such as `CreatedBy` and `LastModifiedBy`
  resolve through standard user/profile/license chains.
- Custom metadata `Label`, `PermissionSet.Assignments`, Visualforce component
  assignability, SObject DML options, String locale overloads, nested enum
  paths, block-scoped returns, and cast-style returns have focused coverage.
- Nested classes inside `@IsTest` classes now inherit test visibility for
  `@TestVisible` access.

Release engineering:

- Hardened the release rails for both `glade` and first-party plugins.
- Added checks to keep private corpus package markers out of product code and
  tests.
- Kept product downloads on `downloads.glade.sh` and first-party plugin
  archives on `plugins.glade.sh`.

Verification:

- `scripts/release-check.sh` passed in `glade` and `glade-tools` before
  tagging.
- The release candidate passed checks on three large namespaced SFDX workspaces
  with one performance warning and no semantic errors.
- A source-backed dependency workspace now reports warning-only diagnostics
  where referenced fields are absent from the checked source metadata.

## v0.2.3 - 2026-06-21

Glade v0.2.3 ships the latest fixes after v0.2.2.

Issue closeout:

- Ships semantic-check fixes for large source-backed SFDX workspaces after
  `v0.2.2`.
- `glade check --project .` now exits 0 for a namespaced SFDX workspace with
  5,005 Apex types, 65 triggers, 174 objects, and one performance warning.
- `glade check --project .` now exits 0 for a source-backed dependency
  workspace with 3,696 Apex types, 79 triggers, 254 objects, and dependency
  diagnostics downgraded to warnings.
- A separate package workspace still reports three real duplicate top-level Apex
  classes inside its configured `sfdx-project.json` package root.

Semantic checks:

- Source-backed managed-package dependency source is indexed for consumer
  symbols without leaking dependency-source diagnostics into consumer project
  errors.
- Source-backed dependency uncertainty is reported as warnings so large
  source-backed workspaces can still finish a check when the diagnostics are not
  project-owned errors.
- SObject field-token property chains such as
  `Schema.SObjectType.Account.fields.Name.label` infer `String`.
- Inner classes can resolve outer static helper methods before falling back to
  inherited `Object` methods.
- Duplicate top-level class bodies keep their own members during body checks, so
  duplicate-symbol reporting does not cascade into false missing-method errors.
- SOQL aggregate foreach literals infer `AggregateResult` element types.

## v0.2.2 - 2026-06-21

Issue closeout:

- Fixes #1: `glade check --project .` no longer reports the false first-check
  diagnostics in `cesarParra/expression`; the release candidate reports
  `No diagnostics found`.
- Fixes #2: `glade test --project .` now runs the same project with 713
  selected tests, 713 passed, and 0 failed.

Support status:

- The published `glade` CLI is focused on local Apex parsing, checking,
  execution, testing, Visualforce page rendering, storage, server, editor,
  profile, and playground flows.
- Added `glade plugins` with executable plugin install, link, list, doctor,
  lock, restore, and command dispatch.
- Maintenance scanners, compatibility harnesses, generated support ledgers, and
  advisory performance scans now ship through first-party plugins. The first
  plugins are `compat` and `performance`.
- See the public support map and [`STDLIB_COVERAGE.md`](STDLIB_COVERAGE.md)
  for checked support status.

Release engineering:

- Fixed `lightning/uiRecordApi` local create/update/delete record helpers to use
  the same DML engine as local Apex, preserving ID sequences, required-field
  validation, audit fields, explicit nulls, and soft deletes.
- Fixed SOQL parsing for backslash-escaped string literals produced by
  `String.escapeSingleQuotes`.
- Hardened Visualforce page/component metadata indexing for quoted attributes
  that contain `>` and hardened Lightning Out discovery for nested
  `$Lightning.createComponent()` attribute objects.
- Added ConnectApi runtime support for ChatterFeeds (postFeedElement, postFeedElementBatch,
  updateComment, getComment), ChatterUsers (setPhoto, getReputation), CommerceCart
  (getCartSummary, addItemToCart, addItemsToCart, getCartItems, getProduct,
  getProductPrice/getProductPrices), Topics (getTopicSuggestions), and Wave
  (executeQuery), with compatibility fixtures for each surface.
- Added explicit-unsupported compatibility fixtures for Platform Events
  metadata/tooling surfaces, Integration GraphQL/PubSub/SalesforceConnect Amazon
  RDS APIs, External Marketing Cloud AMPscript/Handlebars engines, and AI
  Agentforce product surfaces, moving 62 rows from missing-shape to documented
  explicit-unsupported.
- Reclassified PlatformEvent Flow references and missing label sources as
  non-test-blocking, clearing the last test-blocking post-parity inventory
  findings.
- Fixed ConnectApi.UserProfiles.setPhoto overload dispatch and added
  Communities.getCommunity evidence coverage.
- Added `glade playground`, a local Apex playground web UI with workspace files,
  execute-anonymous runs, cached results, logs, variables, limits, trace output,
  diagnostics, org diffs, reset/seed controls, and a slick developer-focused
  browser shell.
- Added richer playground examples and `--project-ref name=path` so local SFDX
  folders can appear in the playground selector and load into scratch.
- Added tag-driven parser-capable release artifact builds for macOS and Linux
  host architectures, with Windows held until a CGO-capable Windows release
  runner is wired.
- Added support-map labels for server examples, Apex parity, legacy
  local tests, declarative automation, local Visualforce page rendering, and
  Aura/LWC runtime shims.
- Added a generated SObject stub field overlay for broad standard-object field
  coverage from public Apex stub shape data, plus runtime support for
  `Schema.SObjectField.label`, `UserInfo.getOrganizationName`,
  `Date.daysInMonth`, and the `America/Panama` timezone.
- Added CI release-hardening gates for the checked local-test corpus,
  post-parity inventory, UI controller discovery, and generated stdlib coverage
  drift.
- Expanded the checked local-test corpus to 13 projects with `metadata-deploy`
  and `named-credential-callouts` fixtures covering local `Metadata.CustomObject`
  and `Metadata.CustomField` deployment plus named-credential/remote-site
  callout matching.
- Added Flow routed-decision/default-branch execution, nested decision target
  traversal, variable-backed decision criteria, richer Flow assignment traces,
  and comparison criteria for local declarative automation.
- Added Visualforce `ApexPages.StandardController` action trace events for
  `save`, `quickSave`, `delete`, `view`, `edit`, `cancel`, and `reset`.
- Added local Apex Metadata API deployment of custom objects and custom fields,
  including schema mutation and deploy-result component success details.
- Added failed `Metadata.DeployResult` records for invalid supported metadata
  deployments without partial org schema mutation.
- Added a stable post-parity trace fixture for Flow, Visualforce controller, and
  Metadata deploy trace events.
- Added `SHA256SUMS.txt` checksum generation for release artifacts.
- Added manual, CI, and future Homebrew installation guidance.
- Added editor integration docs with VS Code tasks, debug launch examples, LSP
  wiring, watch mode, and report commands.
- Added a fail-fast support gate in the maintenance tools.
- Added compatibility fixture support and smoke coverage for expected
  unsupported-feature diagnostics.
- Added typed `UnsupportedFeature` VM errors for unimplemented stdlib/platform
  calls while preserving fixture-compatible message text.
- Moved standard-library coverage generation behind the first-party compat
  plugin, with generated `docs/STDLIB_COVERAGE.md` coverage for supported and
  partial standard-library/platform APIs.
- Tuned SQLite fixture persistence with transaction-scoped prepared inserts,
  storage pragmas, and large-fixture save/load coverage.
- Strengthened server transaction boundaries so mutating REST, fixture/reset,
  composite, and Tooling executeAnonymous requests commit cloned org state only
  after successful execution and persistence, with serialized request handling
  to avoid concurrent lost updates.
- Completed fixture alias resolution with object-qualified aliases,
  relationship target validation, and ambiguity checks for relationship-heavy
  seed data.
- Expanded deterministic platform seed data with Organization, UserRole,
  enriched User/PermissionSet metadata, and RecordType records from local object
  metadata.
- Added scoped Glade reset endpoints for deterministic data, user/platform,
  limits, and async reset requests while preserving full-reset compatibility.
- Documented persistent server database setup, fixture/reset lifecycle commands,
  and operational checks for saved mutations and rollback-on-failure behavior.
- Expanded DB lifecycle compatibility coverage to re-import exported fixtures and
  assert restored record, user, profile, and Account counts.
- Added `check` compatibility fixture execution, schema-aware check fixtures,
  and enterprise-style multi-class selector/service/domain fixtures covering
  parse/index/check behavior.
- Added server black-box compatibility fixtures for version/resource discovery,
  OAuth userinfo/id stubs, REST-shaped SObject CRUD/describe/recent/query/
  queryAll, Tooling `executeAnonymous` success/failure/rollback and unsupported
  Tooling object errors, Composite sObject reference IDs/partial success/
  all-or-none rollback, explicit unsupported Composite batch responses,
  Salesforce-shaped errors, Glade fixture seed/export/reset, and SQLite
  persistence.
- Added compat plugin replay support for deterministic directory replay bundles,
  ordered in-process compat steps, JSON/text gate reports, checked expected
  outputs, path-escape validation, and redacted artifact export.
- Added compat plugin project-scan reporting to classify local project
  blockers by parser, project, schema, sema, stdlib, SOQL, DML, trigger, limit,
  storage, server, and unknown categories without mutating source or database
  state.
- Added bounded replay smoke bundles for selector/service/domain and
  server-backed REST integration gates under `testdata/replay`.
- Uses a local tree-sitter Apex declaration parser module through
  `internal/apexast`.
- Added enterprise trigger-heavy, describe-heavy, namespace-heavy, and
  package-style compatibility fixtures, with SFDX namespace/package-directory
  support in schema-aware check fixtures.
- Added bounded stress tests for large type-index builds, SQLite fixture
  round-trips, bulk DML partial results, and describe-heavy VM execution.
- Added VM debug pause hooks and DAP breakpoint execution plumbing so DAP can
  stop live execution at stable statement source locations with stack and locals.
- Added live DAP session controls for continue, pause, disconnect, and
  stack-depth step-in/step-over/step-out behavior.
- Expanded DAP scopes and variable rendering with Locals, Statics, and Trigger
  scopes plus object, SObject, exception, and nested collection children.
- Added paused-context DAP watch expression evaluation for locals, object fields,
  static fields, Trigger values, list/set indexes, map keys, and nested paths.
- Added LSP `didOpen`/`didChange`/`didClose` document overlays with incremental
  text edits and publishDiagnostics updates for open-buffer parse diagnostics.
- Added LSP semantic tokens, definition, references, prepare-rename/rename
  workspace edits, and richer completion for Apex members, schema fields, and
  keywords.
- Aligned LSP diagnostics with the shared `glade check` diagnostic model,
  restored project diagnostics when edited buffers close, and added test-result
  diagnostics from failure stack frames.
- Added `glade test --watch --watch-backend auto|native|poll` with `fsnotify`
  native watching, polling fallback, backend reporting, and run IDs in watch
  JSON events.
- Added Apex-only incremental watch re-indexing and dependency-graph
  affected-test selection before falling back to all tests for broad changes.
- Added cancellable watch reruns by threading context cancellation through the
  Apex test runner and VM instruction loop, with stale run-result suppression.
- Stabilized watch newline-delimited JSON events with `schemaVersion: 1`,
  persistent run IDs, and stable `testClasses` array output for run-start events.
- Expanded native trace/profile events across describe, callout, email, async,
  trigger, and final limit-summary activity, with profile attribution for the
  added platform/resource counters.
- Expanded `glade profile analyze` native JSON, Markdown, and pprof-compatible
  reports with hot-event, category, runtime-section, and governor/resource
  summary views so local runtime analysis no longer depends on apexrr-style
  external reporting.
- Added parser diagnostic-count fixtures plus type-index and sema panic recovery
  diagnostics for malformed project inputs.
- Added method/constructor parameter type diagnostics and expanded VM exception
  fidelity for multi-catch, bare rethrow, catchable null dereference, and
  malformed IR guards.
- Completed the exception hierarchy baseline with ordered catch blocks,
  `System.*Exception` name normalization, original-stack rethrow preservation,
  and `getTypeName`, `getLineNumber`, and `getStackTraceString`.
- Added a conservative method-body sema baseline for local declaration types,
  constructor references, simple assignments, project method calls, and
  known-receiver overload arity/simple argument type matching.
- Extended method-body sema with duplicate-local diagnostics, unknown call
  argument variable diagnostics, inherited/interface/`super` method lookup, and
  private/protected method-call visibility diagnostics through inheritance
  chains with token-level ranges for body diagnostics, including `@TestVisible`
  method access from test classes.
- Extended sema visibility diagnostics to known user-object field reads, and
  resolved namespace-token schema aliases such as `pkg__Thing__c` for namespaced
  project metadata.
- Added namespace-token custom object and field alias resolution through VM
  SObject construction, direct field access, `get`/`put`, DML validation, and
  SOQL projection/where clauses.
- Added SObject field-shape helpers for `put` previous-value returns, `isSet`,
  `clear`, and `getPopulatedFieldsAsMap` with explicit-null fields.
- Added common SObject system fields after DML and SOQL projection, including
  created/modified timestamps, user IDs, owner ID, system modstamp, and delete
  state.
- Added Metadata API picklist value loading and baseline
  `Schema.SObjectField.getDescribe().getPicklistValues()` support.
- Added Metadata API record type loading and baseline
  `Schema.DescribeSObjectResult` record type describe maps/lists with common
  `Schema.RecordTypeInfo` methods and deterministic local `012` IDs.
- Added `SObjectType.getDescribe`, `DescribeSObjectResult.fields.getMap`, and
  child relationship describe basics for describe-heavy code paths.
- Fixed local `Messaging.sendEmail` result shaping so multi-message sends return
  one `SendEmailResult` per input message, with the Boolean overload covered by
  compatibility fixtures.
- Expanded data-fidelity coverage for SOQL complex predicates, numeric
  comparison semantics, `Database.Error` result shapes, and
  `Database.UpsertResult.isCreated()`.
- Added no-`GROUP BY` SOQL aggregate support for `COUNT(field)`,
  `COUNT_DISTINCT`, `SUM`, `MIN`, `MAX`, and `AVG` with `AggregateResult`
  `exprN` fields.
- Added SOQL `GROUP BY` with grouped field projection, aggregate `HAVING`, and
  ordering/limits over grouped aggregate rows.
- Added SOQL aggregate aliases on `AggregateResult` rows while preserving
  `exprN` compatibility.
- Added SOQL `GROUP BY ROLLUP`, `GROUP BY CUBE`, and `GROUPING(field)` subtotal
  metadata for aggregate result rows.
- Added common SOQL date literals, including day, month/year, and `*_N_DAYS:n`
  ranges, for Date and Datetime comparisons.
- Added SOQL semi-join and anti-join predicate support for single-field
  subqueries in `IN` and `NOT IN` filters.
- Added SOQL child relationship subquery projection with metadata-driven
  relationship names and VM `List<SObject>` row shapes.
- Made SOQL `LIKE` and `NOT LIKE` matching case-insensitive for ASCII letters.
- Added comma-separated SOQL `ORDER BY ASC` and `ORDER BY DESC` handling for
  regular, aggregate, and child relationship query rows.
- Added SOQL `ORDER BY NULLS FIRST` and `NULLS LAST` modifiers.
- Added SOQL `FIELDS(ALL)`, `FIELDS(STANDARD)`, and `FIELDS(CUSTOM)` projection
  expansion.
- Added SOQL `FOR UPDATE` parsing and execution as a local lock marker.
- Marked `FOR UPDATE` result records with an internal local lock marker.
- Added Salesforce-shaped `attributes.url` values when serializing queried
  SObjects with IDs.
- Added runtime index rebuilds from object definitions and SOQL candidate
  selection for single-field equality indexes.
- Added catchable SOQL `FOR UPDATE` lock-contention errors for rows already
  marked locked in local org state.
- Filtered DML after-trigger contexts to rows that succeeded during
  partial-success engine validation.
- Added simple Metadata API validation-rule loading and DML enforcement with
  structured validation errors.
- Corrected undelete trigger execution so supported after-undelete contexts run
  without invoking before-undelete triggers.
- Added common `addError(message, escapeHtml)` overload handling and field
  addError support for unset schema fields.
- Split Apex upsert trigger execution into supported insert and update trigger
  contexts and added fixture coverage for upsert/undelete trigger paths.
- Count projected child relationship rows in SOQL governor row counters.
- Count supported cascade-delete child records in DML governor row counters.
- Recompute deterministic live heap usage after VM statements so mutated
  collections update `Limits.getHeapSize()`.
- Add deterministic SOQL and DML row-work costs to CPU limit accounting.
- Added `Limits.getBatchJobs`, `getLimitBatchJobs`, `getScheduledJobs`, and
  `getLimitScheduledJobs`.
- Added strict/permissive limit-mode selection to `glade server` Tooling
  `executeAnonymous` and compatibility exec/test fixtures.
- Added common JSON overload support for `serialize` suppress-null behavior,
  `serializePretty`, and `deserializeStrict`.
- Added common `Test.isRunningTest()` and deterministic
  `Test.getStandardPricebookId()` platform API support.
- Added `Database.getQueryLocator(String)` for supported SOQL and batch start
  scopes.
- Added basic `Type.forName(...)` and `Type.newInstance()` factory support.
- Added `Database.setSavepoint()` and `Database.rollback(...)` for local
  org-state snapshots.
- Added `Schema.describeSObjects(...)` basics plus local SObject/field describe
  access booleans.
- Added common `String` helpers and `Pattern`/`Matcher` regex basics.
- Added common `Date`, `Datetime`, and `Time` factories, parsing, arithmetic,
  and component helpers.
- Added common `Math`, `Decimal`, `EncodingUtil.urlEncode/urlDecode`, and
  MD5/SHA1/SHA-256 `Crypto.generateDigest` behavior.
- Expanded `HttpRequest`/`HttpResponse` mock shapes with endpoint, method,
  headers, timeout, status, and body/blob accessors.
- Added `UserInfo`, `Messaging`, `ApexPages`, `URL`, and `PageReference`
  platform API basics.
- Added SOQL `ALL ROWS` support for querying soft-deleted records.
- Added SOQL `WITH SECURITY_ENFORCED`, `WITH USER_MODE`, and
  `WITH SYSTEM_MODE` parsing as local security-mode markers.
- Added local projection validation for SOQL security-mode queries so unknown
  selected fields raise catchable `QueryException`s.
- Added baseline SOQL `TYPEOF` relationship projection for parent lookup
  branches.
- Added multi-hop SOQL parent relationship projection and filtering with nested
  VM SObject row shape.
- Added multi-target relationship metadata loading and polymorphic SOQL parent
  projection/`TYPEOF` resolution from the referenced record type.
- Improved `Database.query` dynamic SOQL binds for operator-adjacent binds,
  dotted bind paths, collection binds, date-literal colons, and catchable
  `QueryException` parse errors.
- Added `Database.queryWithBinds` support for map-provided scalar and collection
  binds, including catchable missing-bind errors.
- Added DML fidelity for implicit external-ID upsert, unique-field checks,
  lookup reference validation, ID/object mismatch errors, soft delete visibility,
  and undelete restoration.
- Added explicit external-ID upsert support for `upsert rows Field__c` and
  `Database.upsert(rows, Field__c, allOrNone)` field tokens.
- Added baseline DML merge support for the `merge` statement and
  `Database.merge`, including duplicate soft-delete, child lookup reparenting,
  and `Database.MergeResult` accessors.
- Added supported merge trigger hooks for master before/after update and
  duplicate before/after delete trigger contexts.
- Added cascade soft-delete behavior from relationship metadata, including
  Metadata API `deleteConstraint` loading for local fixtures.
- Added object-level and field-level `SObject.addError`, `hasErrors`, and
  `getErrors` handling in before-trigger DML, including row-level `SaveResult`
  error shaping and `Database.Error.getFields()` attribution.
- Preserved multiple `addError` calls per row as multiple `Database.Error`
  entries on DML result objects.
- Split governor counters for future calls, queueable jobs, batch jobs,
  scheduled jobs, and email invocations while keeping the aggregate async job
  counter.
- Tightened trigger context shape with `Trigger.isExecuting`, operation flags,
  `Trigger.size`, nullable unavailable contexts, and `Trigger.newMap`/
  `Trigger.oldMap` coverage for update and delete triggers.
- Preserved DML result alignment for bulk partial-success trigger flows where
  before-trigger `addError` filters failed rows before after triggers run.
- Added deterministic trigger recursion guard rollback with catchable
  `DmlException`.
- Added SQLite schema migrations/versioning for persistent org databases and
  exposed the schema version in DB inspection summaries.
- Added a storage DB lifecycle compatibility fixture covering SQLite seed,
  inspect, export, and reset behavior.
- Preserved source ranges through parser syntax diagnostics, compiled project
  method/trigger bodies, VM statement traces, runtime/test failure stacks, DAP
  stack frames, and profile source ranges.
- Added sema checks for invalid `override` markers, abstract methods declared
  on concrete classes, and missing concrete interface/abstract implementations.
- Added method-body sema diagnostics for local initializer and simple assignment
  type mismatches.
- Added method-body sema diagnostics for simple return type mismatches.
- Added sema and VM guards for non-void methods that fall through without a
  return value.
- Added simple binary expression typing in sema for numeric arithmetic, string
  concatenation, comparisons, and boolean operators.
- Added a sema numeric widening baseline for method-call matching from
  `Integer` to `Long`, `Decimal`, and `Double`, plus decimal-literal argument
  typing.
- Added a sema and VM object assignability baseline for class inheritance and
  interfaces across locals, assignments, returns, params, fields, and overload
  matching.
- Added sema return-type inference for known receiver method calls and chained
  constructor call expressions.
- Added sema and VM overload specificity baselines for exact matches, narrowest
  numeric widening, and nearest class/interface ancestors ahead of `Object`.
- Completed the overload specificity baseline with pairwise candidate comparison,
  ambiguous overload diagnostics/errors, and `null` calls choosing a strictly
  narrower applicable overload.
- Added an IR-backed method-body sema pass that checks scoped local reads across
  declarations, assignments, conditions, returns, calls, loops, switch, and
  try/catch/finally bodies.
- Extended the IR-backed method-body sema pass with Boolean condition checks and
  scoped declaration, assignment, and return type checks.
- Extended the IR-backed method-body sema pass with known user-object field
  read/write validation, including inherited fields.
- Extended the IR-backed method-body sema pass with known receiver and
  same-class method-call validation for unknown methods and argument mismatches.
- Extended the IR-backed method-body sema pass with constructor-call validation
  for unknown types, non-instantiable types, and argument mismatches.
- Completed inherited/interface/virtual/super sema coverage for this/super field
  and method return inference, assignments, returns, interface receivers, and
  superclass-typed virtual calls.
- Added IR-backed non-void return path analysis for `if`, `switch`, and
  try/catch control flow.
- Added inherited instance fields to method-body sema scopes.
- Added constructor chaining validation in sema for `this(...)`/`super(...)`
  placement, arity, and non-instantiable interface/enum/abstract constructor
  calls.
- Added namespace-qualified type resolution in sema, a small visibility
  diagnostic baseline, namespace-qualified class-name parsing in the VM, and
  runtime namespace checks that require global class and member access across
  namespace boundaries.
- Added qualified nested type symbols and a nested class construction, method,
  and static member execution baseline.
- Completed the inner/nested type runtime baseline with owner-relative nested
  type resolution, nested constructors/fields/methods/static members, nested
  interfaces, nested enum values/methods, and nested user-object identity
  equality coverage.
- Added Apex static and instance initializer block execution for project classes,
  including static reset behavior that reapplies static initializer blocks.
- Added `this(...)` and `super(...)` constructor chaining for supported project
  classes, with runtime guards for interface/enum/abstract instantiation.
- Added a runtime guard that blocks abstract method invocation.
- Added VM property getter/setter body execution, source-ordered field
  initialization/reset metadata, runtime visibility and namespace access checks,
  protected visibility through inheritance chains, `@TestVisible` method access
  from test classes, and overload selection by argument types with numeric and
  class/interface specificity baselines.
- Completed class/instance runtime fidelity for field initializer expressions,
  initializer block ordering, static reset, runtime access modifiers, and
  namespace boundaries.
- Added runtime virtual dispatch coverage through superclass-typed and
  interface-typed references.
- Completed runtime dispatch for declaring-class `super` calls, inherited
  concrete methods ahead of interface fallback methods, and inherited static
  fields/methods through subclass names.
- Added interface fallback method lookup, enum `name`/`ordinal`/`values`, and
  interface-based exception catch matching in the VM.
- Added VM coverage for `finally` execution across return, return override, and
  uncaught throw unwinding.
- Completed the control-flow edge baseline for loop `break`/`continue`, switch
  local `break`, enhanced-for signals, and `finally` preservation/override of
  pending loop, return, and throw signals.
- Completed the coercion baseline for numeric widening, null/object/enum
  assignment, invalid String/Boolean and narrowing rejection, collection member
  generics, method params/returns, fields, and schema-backed DML storage.
- Added explicit object `toString()` dispatch, including user-defined overrides,
  a default object fallback, and debug/assert message display.
- Added runtime coverage for user object identity equality.
- Added a VM Decimal baseline with decimal literals, integer/decimal arithmetic,
  assignment checks, storage conversion, and JSON number conversion.
- Completed the supported test-fidelity baseline: `@TestSetup` now runs once per
  class into a setup data snapshot, each test method gets an isolated org/VM
  clone with static reset, `Test.startTest()`/`Test.stopTest()` restore governor
  windows, `System.runAs` scopes UserInfo user/profile identity,
  FeatureManagement permission checks, and the supported mixed-DML guard,
  Queueable drain starts with fresh async statics, and assertion/runtime stacks
  keep file/line frames.
- Completed the supported async test baseline with `@future` method draining,
  Batchable start/execute chunking/finish, Schedulable execution, Queueable
  chaining limits, local `AsyncApexJob`/`CronTrigger` records, and an async-heavy
  compatibility fixture.
- Added binary smoke coverage for parser, exec, test, db, server, LSP
  diagnostics, profile, and compatibility commands.

Upgrade notes:

- No migration is required for this unreleased preview state.
- Persistent database and fixture formats are still preview interfaces.
