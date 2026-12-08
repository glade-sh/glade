# Duplicate rules, Case assignment and pending callouts

On 2026-12-02, a fresh Developer Edition Salesforce scratch org ran the named
test methods from the dml_policies and callout_uncommitted_work fixture
projects. The test classes, helpers and triggers were redeployed at each saved
API from 50.0 through 68.0. The test-class API was checked with a Tooling
query before invoking runTestsSynchronous at that version. Each reported
failure carried the method's deliberate OBSERVED assertion. The observation
column retains its complete value after the case key.

In the default capture, the fixture queue, triggers, platform events and Apex
classes were present. A query showed zero active Case assignment rules.
Standard_Contact_Duplicate_Rule was active and the cross-object Contact rule
was inactive. To replay this shape in Glade, omit the custom assignment,
matching and duplicate rule metadata and enable standard duplicate rules.
With that setting off, the four keyword insert cases, nested trigger insert
and keyword upsert admitted the duplicate. Enabling it reproduced the
Salesforce rejection and record counts. The Database options cases exercise
the allowSave control.

The fixture capture added the owned Contact matching rule, both duplicate
rules and the Case and Lead assignment rules. The trigger then recorded the
owner transfer. In the default capture the same Case update recorded one
before/after update without an owner transfer. The Glade base produced two
before/after cycles in that configuration.

In the default capture, clean and active-savepoint-only HTTP calls distinguish
a successful mock response from the active-savepoint error. After an insert
and rollback, the old helper APIs instead reported pending work. Starting
at 60.0, releasing the savepoint allowed the callout and keeping it active
produced the active-savepoint error. The separate helper_versions capture
replays both earlier synthetic assertions at matched and mixed source APIs.

The base replay at `481bd978734143cf23a5b74ae4d25d65e2d151eb` reproduced
all 163 reported differences when run without the custom rules and with
standard duplicate rules off. The same base with standard rules enabled
matched the 114 duplicate pairs. It differed on 19 assignment pairs and 30
callout pairs. With the code changes, the named-test replay matched all 304
default-shape and 171 full-fixture observations, including controls. The six
duplicate probes also matched on the unmodified base with the full fixture.

The scratch org was deleted after capture. A Dev Hub query confirmed the
owned scratch org was absent from ActiveScratchOrg.

## Replay on the release-gate base

On `52f94eacf4a1f11157ae78ca13367deae4ae75e3`, the named methods matched
all 133 DML pairs with the captured rule configuration. Turning off the
standard Contact rule reproduced all 114 duplicate discrepancies. With no
active Case assignment rule, the base already ran one before/after update
cycle at every API. The full-fixture run matched all 171 observations.

The three rollback methods differed at every API from 50.0 through 59.0
on that base and matched from 60.0 through 68.0. The 30 differences were
the only mismatches among the 304 default-configuration observations.

[Versioned native observations](../../../internal/apextest/testdata/conformance/dml_policies/rule_contexts/org.tsv)
