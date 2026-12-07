# Static getter assignments across component versions

The synthetic cases were captured on 2026-11-24 with Salesforce CLI 2.159.7
on a fresh 30-day Developer scratch org. The capture harness was invoked
through a wrapper requesting 30 days; the create response confirmed the
duration. The org was deleted and verified gone. Identifiers are omitted.

The callers refer to separately generated helper copies whose suffix names the
helper's API. `helper-versions.tsv` records the org-reported versions of the
five helper copies used by the cases. Caller versions are in `org.tsv`; the
successful callers' versions were queried in the org, while rejected caller
versions are the submitted metadata. All three `Full` cases compile, perform
the assignment and value assertion, then deliberately fail with `MIXED_RAN`.
All five `Simple` cases fail deployment with the visibility diagnostic.
Control classes compile and reach their marker at each caller API. The native
rows support the compile outcomes in the associated case table; they do not
assert identity behavior beyond that table's local runtime fixture.
