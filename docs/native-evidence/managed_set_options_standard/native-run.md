Native provenance for
`internal/apextest/testdata/conformance/managed_set_options_standard`.

Second SET-01 managed package versions, approved by Matt on 2026-11-23:
the campaign packaging org's package got Beta 1.0 (Beta 9, build 9) for
the SOQL probes and then Beta 1.0 (Beta 10, build 10) adding the dotted
and describe probes (both never promoted to released; the committed rows
come from build 10, whose 26 SOQL cases equal build 9's). It adds `Account.Collide__c` (a packaged
custom Text field on a STANDARD object, the Apex Developer Guide's
example shape, "Prevent Field Name Collisions in Managed SOQL Queries")
plus two global probe classes, `AcctProbe67` (saved 67.0) and
`AcctProbe68` (saved 68.0). Each carries the same methods: a dynamic
unqualified count, a static SOQL count, a namespace-qualified count, and
unqualified and qualified counts with
`Database.QueryOptions.builder().withExplicitNamespace(<bool>)`.

A fresh 1-day scratch org on a campaign Dev Hub installed the Beta, then
received a subscriber-local `Account.Collide__c` twin (the first SET-01
version could not create a twin on an installed custom object; a twin on
a standard object materializes normally and describe lists both fields)
and a permission set granting both fields. Subscriber @IsTest classes
saved at 62.0, 66.0, 67.0 and 68.0 seed one Account per test method
(local twin 'sub', packaged field 'pkg') and record the count or the
exception in the deliberate assertion message. Capture 2026-11-23 UTC,
sf @salesforce/cli/2.159.7. The org was deleted and verified gone.

Native rows (244: 61 cases at each of four caller APIs):

- Unset, static SOQL and explicitNamespace=false inside the package
  resolve the PACKAGE field: 'pkg' counts 1, 'sub' counts 0
  (package namespace precedence), at every caller API and from both
  probe classes (the false key itself is gated, see the version rule below).
- explicitNamespace=true in a class saved 68.0 resolves the
  unqualified name to the subscriber-local twin: 'sub' counts 1,
  'pkg' counts 0. This is the documented true-resolution behavior,
  now observed with a real twin. The namespace-qualified name still
  resolves the packaged field (counts 'pkg'), and the qualified plain
  query behaves the same.
- Subscriber-own queries: unqualified Collide__c is the local twin,
  the qualified name is the packaged field, and explicitNamespace=true
  from a subscriber class saved 68.0 changes neither (count 1 each).
- The SET OPTIONS key is an API 68.0 gate keyed on the EXECUTING class.
  A class saved before 68.0 raises
  `System.QueryException: SET OPTIONS key EXPLICITNAMESPACE requires
  version [intV=264.0,extV=68.0,Winter '27]` for ANY non-null
  explicitNamespace, true or false. This holds for the 67.0 package
  probe called from every subscriber API (including a 68.0 caller) and
  for subscriber classes saved 62.0, 66.0 and 67.0 running their own
  options queries. The class compiles in every case; the gate is a
  runtime error. A 68.0 caller of the 68.0 probe is fine; the caller
  version does not matter.

Dotted access and the field map (Beta 10, `AcctDot67`/`AcctDot68` for the
package leg; identical at every caller API and at both package versions):

- Subscriber dotted reads and writes: `a.Collide__c` is the local twin and
  `a.<ns>__Collide__c` is the packaged field, on a constructed record and
  on a queried one. A write to one leaves the other untouched.
- Package-class dotted reads and writes: the unqualified `a.Collide__c`
  inside the package is the PACKAGED field ('pkg' read; a write changes the
  packaged value and leaves the local twin), and the qualified form is the
  same field. A static token `Account.Collide__c` in the package resolves
  the packaged field too (`<ns>__Collide__c|Collide`); in the subscriber it
  is the local twin (`Collide__c|Collide Local`) and the qualified token is
  the packaged field.
- `Schema.SObjectType.Account.fields.getMap()` holds BOTH keys,
  `collide__c` and `<ns>__collide__c`, from the subscriber and from the
  package class, each with its own token: `collide__c` describes the local
  field (`getName()` Collide__c, label "Collide Local") even from a
  package class, `<ns>__collide__c` the packaged one (label "Collide").
  `getLocalName()` of the packaged field is `<ns>__Collide__c` in the
  subscriber and `Collide__c` inside the package; both keys answer
  `containsKey` true.

No cross-version differences were observed apart from that gate, so the
census gate G-67-68-07 has its boundary B=68.0 (B-1=67.0 raises, B
resolves), confirmed at the gate's two boundary versions and at 62.0 and
66.0.

Repair trail (build 9 run, then build 10): the first capture attempt installed nothing (the new Beta
was not visible to subscriber orgs for about 25 minutes, "version number
does not exist"); that org was deleted and a second org captured after
propagation (the committed matrix). A third org repeated the matrix with
identical outcomes and also exercised the uninstall: the permission set
assignment was removed, the subscriber classes, twin field and permission
set were deleted, and the package then uninstalled (installed packages: 0).
The second org's own uninstall attempt had been refused by Salesforce while
those components still referenced the package. Every scratch org was
deleted and verified gone. The provider's Account field and the three
probe classes were removed from the packaging org afterwards; the Beta
version itself cannot be deleted and was never promoted to released.
