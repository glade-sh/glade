# Conditional sObject record PATCH

Captured on 2026-12-04 in a Salesforce Developer Edition scratch org.
Each API version from 50.0 through 68.0 received PATCH requests at
`/services/data/v{version}/sobjects/Account/{id}` against a synthetic Account.
Each request supplied a distinct `Name`. Before and after the PATCH, the REST
record endpoint returned `Name` and `LastModifiedDate`. The `changed` column
records whether the new name persisted. Failed writes also preserved the
timestamp.

The `before` date was one hour before the current `LastModifiedDate`. The
`after` date was one second after `LastModifiedDate`, sent once that second
had passed. The `future` date was one hour after `LastModifiedDate` on a
freshly created or updated record. Dates used the HTTP date format in GMT.
The invalid value was `not-a-date`. The missing-header control sent neither
conditional header.

At API 67.0, a follow-up capture confirmed the error messages
`entity failed If-Unmodified-Since test on update` and
`[If-Unmodified-Since]` for the 412 and 400 responses, respectively.
