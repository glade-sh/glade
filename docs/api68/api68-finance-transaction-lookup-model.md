# FinanceTransaction lookup probe model

The lookup probes for FinanceTransaction.AccountId and LegalEntityId build
each record with `newSObject(null, true)` and insert it. Three facts decide
what they observe. Every observation comes from a Developer scratch org with
the PublicSectorAccess and RecordTypes features. In each capture, all classes
and the trigger ran at the same source API.

N means `internal/apextest/testdata/conformance`. Line numbers count the
header.

## Loaded read-only default on insert

`newSObject(null, true)` loads FinanceTransaction.CreationMode = `External`
and Order.TotalAmount. Neither field is createable. A default-mode insert
fails with `CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY` naming that field, at
index 0, when all of these hold:

1. the record carries the loaded value and the code did not set the field;
2. the insert runs in a saved class or trigger, not top-level anonymous
   Apex;
3. the executing source API is 67.0 or 68.0.

Otherwise required-field validation runs first and reports
`REQUIRED_FIELD_MISSING`.

The captures show the rule in a test method, a helper of any sharing mode,
System.runAs, a Queueable, an after-insert trigger, a typed cast, one to
three records, both objects, and Database.insert with one record (all or
none throws; partial returns the failed row). Anonymous Apex that calls a
saved helper follows the helper's API.

    NATIVE loaded-insert N/finance_transaction_loaded_insert/org.tsv:2-4 istest 66,67,68
    NATIVE loaded-boundary N/finance_transaction_loaded_insert/org.tsv:5 istest 68
    NATIVE anonymous-helper N/finance_transaction_loaded_insert/org.tsv:6 anonymous 68
    NATIVE loaded-edge N/finance_transaction_loaded_matrix/org.tsv:2-4 istest 66,67,68
    NATIVE anonymous-insert N/finance_transaction_loaded_matrix/org.tsv:5-7 anonymous 66,67,68

Not captured; these keep the earlier behavior:

- a call chain whose frames have different source APIs, where only a saved
  class at 67.0 outside triggers and runAs applies the rule;
- Database.insert with more than one record;
- explicit `AccessLevel` or `DMLOptions` arguments.

## Describe flags

FinanceTransaction describe reports `isDeletable() = false` at every
captured API. This affects describe only; delete DML does not change.
LegalEntityId reports `isNamePointing() = false` at 50.0 to 52.0 and `true`
from 53.0. AccountId is never name pointing. Typed tokens, the global
describe map and `Schema.describeSObjects` agree. The anonymous and saved
routes agree, with or without a same-user runAs.

    NATIVE describe N/finance_transaction_loaded_matrix/org.tsv:8-13 anonymous 50,52,53,62,67,68
    NATIVE describe N/finance_transaction_loaded_matrix/org.tsv:14-17 istest 50,52,53,68

APIs below 50.0 keep the catalog values.
