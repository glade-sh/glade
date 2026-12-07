# AuthProvider saved-class field diagnostics

The first deployment was attempted at 2026-12-01T21:05:57+00:00 in a fresh Developer edition
scratch org. The request targeted the Metadata SOAP API at
`/services/Soap/m/62.0` with a single-package ZIP, rollback on error, and
`NoTestRun`. The package and ApexClass metadata both specified API 62.0.
The request used `Content-Type: text/xml; charset=UTF-8` and `SOAPAction: ""`.

The HTTP client raised `HTTPError` during initial submission. The runner
discarded the numeric status, response headers, and error body during exception
handling. It received no deployment ID or component result. The cause of the
HTTP error is unknown. A separate Dev Hub query for the scratch org created
for this capture confirmed its status was `Deleted`.

## Cases and repetitions

Each planned deployment uses one class. Substitute its name for `CLASS_NAME`
in `Probe.cls.in` and the exact statement from `cases.tsv` for `STATEMENT`.
On line 3 the write receiver starts at column 9 and the field at column 18.
In the read control the receiver starts at column 20 and the field at column 29.
The FriendlyName write is the known-good deployment control.

The plan called for two independent submissions of each case at API 62.0
and 67.0, plus 63.0 to check the version used by
`TestSavedFieldDeploymentLocations`. Only the first API 62.0 account-field
write reached submission. Cleanup ran before any retry, control, or later API
submission. No compile message, line, or column was observed at any version.
The HTTP failure is the sole observation in `org.tsv`.

Deployment IDs, session credentials, instance hosts, and scratch identities
are omitted. Earlier named-route observations in
`internal/apextest/testdata/conformance/auth_flow_default_direct_writes/org.tsv`
record compilation outcomes and messages. They do not report the source column.
