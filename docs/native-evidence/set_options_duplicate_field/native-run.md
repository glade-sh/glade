Native provenance for
`internal/apextest/testdata/conformance/set_options_duplicate_field`.

REVIEW-HANDOFF follow-up 9 (round 7): the documented duplicate-field-name
error for a default-mode (package-precedence) query that selects BOTH the
unqualified and the namespace-qualified name of the same packaged field —
the collision case the Apex Developer Guide's "Prevent Field Name
Collisions in Managed SOQL Queries" describes alongside the
`Database.QueryOptions.explicitNamespace` resolution that the
`managed_set_options` fixture covers.

Capture date 2026-11-23 UTC, sf @salesforce/cli/2.158.7 (darwin-arm64),
on a persistent namespaced campaign dev org (owner-approved; the org is
never deleted by the driver — the object, field, probe classes and the
DupSelAccess permission set the run deploys are deleted and verified gone
after it). The captured org used the campaign packaging namespace; the
committed rows replay under the fixture's own namespace (gladens004),
templated like the `managed_set_options` rows (no behavior depends on
the token value).

Probe shape: one `@IsTest` class per API version (DupSel62/67/68, saved
62.0/67.0/68.0, `ApexClass.ApiVersion` verified through Tooling), each
method seeding its own row inside the test and recording a deliberate
`System.assert(false, 'DUP_OBS|...')` marker:

- `dupDefault` — dynamic `Database.query('SELECT Pick__c,
  <ns>__Pick__c FROM DupSel__c')`, no options (the default
  package-precedence mode);
- `dupExplicitFalse` (the 68.0 probe only) — the same two-name query
  bound with `Database.QueryOptions.explicitNamespace=false` through
  `SET OPTIONS :opts`, which the Apex Developer Guide documents as
  matching the unset default;
- `controlUnqualified` / `controlQualified` — the one-name controls,
  `SELECT Pick__c` and `SELECT <ns>__Pick__c`.

Native rows (identical at all three probe APIs — the duplicate follows
the resolution, not the caller's version):

- dupDefault and dupExplicitFalse:
  `System.QueryException: duplicate field selected: <ns>__Pick__c` —
  the error names the field's CANONICAL API name (the qualified
  spelling), not the first spelling as written. The error fired
  identically in every round-7 run, including the runs whose seed DML
  failed (see the repair trail).
- controlUnqualified / controlQualified: ROWS=1 (the seeded row
  counts; the single-name queries succeed).

Repair trail (honest record, receipts under the handoff cache
`wave-3/round7-packets/set-options-duplicate-field/out`):

- the object meta needed `<deploymentStatus>Deployed</deploymentStatus>`
  for the source deploy (the first deploy attempt failed on it);
- the first two observation runs recorded clean 62.0 rows but the
  67.0/68.0 seeds answered `System.DmlException: Operation failed due
  to fields being inaccessible on Sobject <ns>__DupSel__c` and the
  one-name controls answered the standard missing-column
  QueryException. The duplicate-field error itself was identical at
  every API in every run. The controls' failure is the API 67.0
  user-mode default (the same G-66-67 user-mode family the campaign's
  execution-policy tests cover): classes saved at 67.0 and 68.0 run
  their DML and queries in user mode by default, and a fresh field in
  this packaging org carries no profile FLS, so user-mode DML rejects
  with fields-inaccessible and user-mode queries hide the field behind
  the missing-column diagnostic. Per-class deploy cycles (every class
  first after its own deploy) did not change it, ruling out deploy
  timing. The final run therefore grants the running user explicit FLS
  through the deployed DupSelAccess permission set (the capture
  tooling's assign-permsets precedent): with the grant, the 67.0/68.0
  seeds and controls match the 62.0 rows, and the duplicate-field
  error is unchanged — proving the FLS grant only repaired the
  controls, never the duplicate observation;
- every run deleted and verified gone the object, field, probe
  classes and permission set it deployed (the org itself is never
  deleted).

The SET OPTIONS grammar and the `Database.QueryOptions` builder
surface stay covered by the `api68_native/queryoptions` rows; the
namespaced resolution rows stay in `managed_set_options`. This fixture
adds the collision rows.
