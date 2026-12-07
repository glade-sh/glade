Native provenance for
`internal/apextest/testdata/conformance/managed_set_options`.

One managed Beta package version (SET01-api68-beta-20261123T020830Z,
1.0 build 8, namespace retained on the provider org per the round-3
approval) carries QueryProbe67 (saved 67.0, plain queries) and QueryProbe68
(saved 68.0, options queries) plus the Collision__c / Solo__c objects with
their Collide__c / Only__c fields. Capture date 2026-11-23 UTC,
sf @salesforce/cli/2.159.7; the subscriber scratch org was created from
the campaign Dev Hub pool, deleted and verified gone after the run
(RUN-FACTS.txt in the fixture).

Route: subscriber @IsTest classes saved at 67.0 and 68.0, each test method
seeding one row (the packaged field only) inside the test, then calling the
package probe methods; the observation rides the deliberate
System.assert(false, 'SET_OBS|...') failure message. The committed rows
are the clean-matrix run out/subscriber-clean (started 2026-11-23T03:53:30Z):
identical answers at both caller APIs.

Native rows (both 67.0 and 68.0 callers):

- collisionUnset (no SET OPTIONS) and collisionExplicitFalse: the packaged
  class's unqualified `Collide__c` resolves the packaged field — the
  seeded row ('pkg') counts: ROWS=1. This is the documented package
  namespace precedence (Apex Developer Guide 68.0, "Prevent Field Name
  Collisions in Managed SOQL Queries").
- collisionExplicitTrue and soloExplicitTrue: with
  `Database.QueryOptions.explicitNamespace=true` there is no fallback to
  the packaged field, so an unqualified custom name with no
  subscriber-local field raises
  `System.QueryException: No such column 'Collide__c' on entity
  'examplens__Collision__c'. If you are attempting to use a custom
  field, be sure to append the '__c' after the custom field name. Please
  reference your WSDL or the describe call for the appropriate names.`
  (same text with Only__c / examplens__Solo__c) — the standard
  missing-column diagnostic, raised from the SET OPTIONS query.
- soloUnset: ROWS=1 (package precedence, package-only object).

The committed rows replay under the fixture's own namespace
(gladens004); the captured org used the campaign packaging namespace,
templated out of the row text like the fixture sources (no behavior
depends on the token value).

Honest repair trail (raw receipts under the handoff cache
wave-3/round3-packets/set01-managed-queryoptions/out, all orgs deleted
and verified gone):

- the wave-1.1 packet's planned subscriber twin field on the installed
  custom object never materialized: two mdapi deploys and two Tooling
  CustomField creates recorded accepted requests with real 00N ids while
  the org describe kept listing only the packaged field, and a runtime
  sObject.put + insert rejected with System.DmlException "Operation
  failed due to fields being inaccessible on Sobject
  examplens__Collision__c". The documented true-resolution case (a real
  subscriber-local twin resolving under explicitNamespace=true) is
  therefore not observable in this package's shape and stays doc-backed
  (Apex Developer Guide 68.0: an unqualified custom name resolves to the
  subscriber's local field; a namespace-qualified name resolves to the
  packaged field).
- the first observation run seeded through the REST record API outside
  the tests; every count row was 0 because @IsTest methods with
  SeeAllData=false cannot see rows seeded outside the test. The committed
  rows come from in-method seeding.
- the packet's qualified probe (countCollisionQualified) shipped the
  literal 'ns__Collide__c' (its namespace placeholder was never
  templated), so its rows — a QueryException for the nonexistent
  'ns__Collide__c' column — are a packet artifact, not a platform row,
  and are not replayed. The dep fixture keeps the class byte-identical
  to the shipped Beta for provenance.

The SET OPTIONS grammar and the Database.QueryOptions builder surface
itself (null options, null dataspace, null explicitNamespace, the typed
bind compile check) is covered by the earlier api68_native/queryoptions
rows at 62.0/67.0/68.0; this fixture adds the managed-resolution rows.
