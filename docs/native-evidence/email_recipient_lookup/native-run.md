# Email recipient lookup before a partial send

Captured 2026-11-30 at 14:55 UTC on a fresh Developer Edition scratch org.
The definition requested no optional features or settings overrides.
EmailAdministration metadata reported Enhanced Email and SPF compliance enabled,
with compliance BCC, international email addresses and sender ID compliance
disabled. The named tests used `@IsTest(SeeAllData=false)` as the scratch
administrator. Each test built its own request using the current user's email.
The probe records only presence, equality, counts and error details.

The same class was deployed at source and class API 62.0, 67.0 and 68.0. At
each version the following commands used the disposable scratch org as target.

```sh
sf project deploy start -d force-app --wait 10
sf apex run test --class-names EmailRecipientLookupTest --synchronous --json
```

All three methods executed at each version. The final assertion carries the
observations in the named test result. The `success` field within each
observation is the result of `Messaging.sendEmail(messages, false)`. The
Dev Hub confirmed scratch org deletion after capture.

## Pinned comparison

Built Glade from `e15f33b0d4587649bac58b319829bd2ef8fb708f` and ran
`glade test --project . --class EmailRecipientLookupTest --no-cache --no-serve --json`
on each version of the same project. All nine payloads matched the [native rows](../../../internal/apextest/testdata/conformance/email_recipient_lookup/org.tsv).

The computed key and literal key both selected the user's address. The
getter returned one matching address and the partial send returned one
successful result with zero errors. The missing-key control first diverged
from the valid cases at the map lookup. The getter retained one null element.
The partial send returned one failed result with `INVALID_EMAIL_ADDRESS`,
message `Email address is invalid: null` and fields `(toAddresses, null)`.

No stage differed between Salesforce and the pinned build. The successful
result for the computed key leaves the wrapper's zero-success condition false.
