Synthetic UserRecordAccess and package-version capture, 2026-11-09, in a fresh 30-day Developer scratch org from a campaign Dev Hub. Source API 62.0 through 67.0 named tests use the adjacent sources; the scratch org was verified to use the linked namespace, without retaining the namespace value. The 62/67 anonymous source was rejected because RecordId was not selected and is retained as a rejection twin, not a successful direct query. Error text was scrubbed of identifiers and URLs. The org was deleted and its unique description matched exactly one Dev Hub ScratchOrgInfo record with Status Deleted and the expected namespace.

On 2026-12-07, a fresh Developer scratch org on a campaign Dev Hub rejected
the same execute-anonymous Apex at transport API 50.0. The native compiler
reported line 1, column 253 and `RecordId field must be selected`. The
API 50.0 anonymous probe ran in a scratch org without a namespace.

The same scratch org also ran the source API 50.0 package-version probe.
Tooling verified the saved class API as 50.0. The probe retained the anonymous
compile rejection and independently observed administrator Transfer access
without a user runAs, administrator All access with a user runAs, and reader
Edit access with a user runAs.
The Dev Hub confirmed deletion of the scratch org after the probes.
