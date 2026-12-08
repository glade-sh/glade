# Omitted override visibility across the API window

The top-level public virtual base and omitted-access override in `source/`
match the window-sweep compile fixture. A fresh Developer scratch org was
created for 30 days, then deleted and verified gone. The capture ran on
2026-11-24 with Salesforce CLI 2.159.7. The standard capture harness was
invoked through a wrapper that requests 30 days; the create response confirmed
that duration. The org, hub and user identifiers are omitted.

`org.tsv` rows `visibility` at APIs 50.0 through 68.0 record the original
classes' failed deployments, each with the same visibility-reduction error.
The submitted class metadata used the listed API; the failed class could not
be queried after deployment. The per-version control classes compiled and ran;
their assertion failures intentionally mark execution. There is no observed
API 65 boundary for this shape within the swept window.

The separate protected-base `apex_access_modifier_boundary/org.tsv` rows at
64.0 and 65.0 also reject, but represent a different source shape.

A follow-up capture used a fresh scratch org, then deleted it. At API 49.0, deployment of the base, subclass and @IsTest probe rejected the subclass with the same visibility error. The anonymous source `visibility_local.apex` also rejected with a visibility error at API 49.0.
