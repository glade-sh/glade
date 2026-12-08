# Native run: namespaced custom field on a standard object, package installed

Question: Glade's SOQL engine treats any name shaped `ns__Field__c` as a known
field of a standard object (soql.go namespacedCustomFieldLikeSOQLName). Does
Salesforce accept such a name, and does the answer depend on the package?

Namespace prefixes are masked: the captured packages used the namespaces of the
development orgs, written here as `pkgone` (the installed package) and `pkgnine`
(a namespace that exists nowhere). Messages in org.tsv carry the masked names.

Orgs (fresh 30-day Developer-edition scratch orgs; no ids or usernames kept):
- `package-installed`: the beta version of a managed package (namespace
  pkgone) is installed. The package ships Contact.pkgone__ParentRouteValue__c
  and a custom object. The org also has the StateAndCountryPicklist feature.
- `plain-no-package`: same edition, default settings, no package.

Source API 62.0 and 67.0, anonymous route (Tooling executeAnonymous; a
statement that compiles ends in a thrown `ok`). Each case ran twice per API.
Cases are in cases.json: static, WHERE, ORDER BY, dynamic and parent-path
queries on Contact and Account, plus `describe`, `put` and `get` controls.

Result:
- Installed org: `pkgone__ParentRouteValue__c` is accepted in SELECT, WHERE
  and `Database.query`, and the describe map lists it.
- Installed org: `pkgone__NoSuchField__c` (the package's namespace, absent
  field), `pkgnine__ParentRouteValue__c` (other namespace), the bare
  `ParentRouteValue__c`, `Foo__Bar__c` and a parent path such as
  `Account.pkgone__NoSuchField__c` are all rejected: `No such column ...`
  at compile time for static queries, `System.QueryException` for dynamic ones.
  `put` of the absent name throws `SObjectException: Invalid field ...`.
- Plain org: every one of those names is rejected, including the package field.
- Standard and custom object targets behave alike (Contact and Account).

So the tolerance is correct only when the named package is installed and has the
field. Glade cannot tell: its runtime state lists no installed packages, and a
declared dependency without source gives only a namespace.

Parked: narrowing the tolerance needs the project's declared package
dependencies (the namespace binding work), so this change records the rows and
pins the shapes Glade already matches. The sema static check has a matching
tolerance (allowsIncompleteExternalManagedPackageField).

On 2026-11-25, fresh Developer scratch orgs without the package reproduced N03
at Apex APIs 50.0 through 68.0 in Tooling Execute Anonymous and in saved
`@IsTest` classes. The saved classes failed deployment with the same column
and missing-column message. The follow-up also captured the N10 runtime
exception at API 68.0 and the N05, N06, N07 and N15 anonymous compile failures
at APIs 50.0 and 68.0. N15 points at the start of the `Account` path and
names `Account` as the entity. The scratch orgs were deleted after capture.

The API 67.0 plain scratch org also captured the Account.Parent limit in
Execute Anonymous and saved `@IsTest` deployment. Five hops to the absent
namespaced field produced `No such column` (N17). Six hops produced
`cannot query foreign key relationships more than 5 levels away from the
root SObject` (N18). Both native diagnostics reported query column 12.
The scratch org was deleted after capture.
