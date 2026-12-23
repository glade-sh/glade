# Static query of an ungranted custom field (API 66 and 67)

Capture paths are relative to `internal/apextest/testdata/conformance/`.

## Rule

A SOQL query fails with

    System.QueryException: No such column '<Field>' on entity '<Object>'. If you are attempting to use a custom field, be sure to append the '__c' after the custom field name. Please reference your WSDL or the describe call for the appropriate names.

when all of these hold:

1. The running class is saved at API 67.0 or 68.0.
2. The route is an `@IsTest` method run by the default System Administrator,
   outside `System.runAs`.
3. The object is an ordinary custom object and the field is an existing,
   optional custom field (`__c` suffix present).
4. The administrator holds no profile grant and no assigned permission set
   grant for the field. A deployed but unassigned permission set is not a
   grant.

Through API 66.0 the same query returns the rows. The field name is spelled
correctly in every row, so the message does not mean the name lacks `__c`.
It is the API 67 secure-default field grant (`admin_field_grant_sources`).

- NATIVE query-ungranted-custom-field event_created_by_ungranted/org.tsv:2 istest 50.0
- NATIVE query-ungranted-custom-field event_created_by_ungranted/org.tsv:16 istest 64.0
- NATIVE query-ungranted-custom-field event_created_by_ungranted/org.tsv:17 istest 65.0
- NATIVE query-ungranted-custom-field event_created_by_ungranted/org.tsv:18 istest 66.0
- NATIVE query-ungranted-custom-field event_created_by_ungranted/org.tsv:19 istest 67.0
- NATIVE query-ungranted-custom-field event_created_by_ungranted/org.tsv:20 istest 68.0
- NATIVE granted-control event_created_by/api67/org.tsv:2 istest 67.0 (QAll assigned: pass)

## Status

`internal/vm/anonymous_field_policy.go` (`adminFieldNeedsExplicitGrant`,
`policyHiddenField`) already implemented this rule when the branch started.
The grid flagged the key at 50.0 through 66.0 only because the record id and
the CreatedDate debug text differ per run. Its 67.0 and 68.0 difference came
from a grid commit older than the grant rule. A replay at HEAD of all 19 APIs
matches native on outcome, exception type and full message. This branch adds
the rows and `TestEventCreatedByUngrantedQueryNative`. It changes no product
code.

## Not modeled here

- Debug text of a DateTime field inside `String.valueOf(List<SObject>)`.
  Native prints `CD__c=YYYY-MM-DD hh:mm:ss`. The grid's Glade build printed
  `CD__c=Datetime:{value=...}`. That is a separate behavior, not checked
  against HEAD here.
- Dynamic `Database.query`, `WITH USER_MODE`, `System.runAs`, anonymous Apex
  and trigger-origin queries of this project: no rows here. They keep
  merge-base behavior. `admin_field_grant_sources` covers the anonymous and
  dynamic routes.
