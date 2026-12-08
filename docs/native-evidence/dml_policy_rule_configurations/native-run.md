# Contact duplicate rules and Case assignment rules

On 2026-12-02, each of the 23 methods in `org.tsv` ran at every Apex API from 50.0 through 68.0 in two configurations of a Developer scratch org. The columns contain the original observation payload, including the saved row count or owner comparisons and the complete ordered trigger transcript. [Captured rows](../../../internal/apextest/testdata/conformance/dml_policies/rule_configurations/org.tsv)

| Column | Deployed configuration |
| --- | --- |
| `standard` | Fixture classes, Case and Lead triggers, queue, and remote site. The org had zero active Case assignment rules. Its only active Contact duplicate rule was `Standard_Contact_Duplicate_Rule`. |
| `configured` | Same org with the fixture's matching rule, both duplicate rules, and assignment rules deployed. The org had one active Case assignment rule and three active Contact duplicate rules, including `Synthetic_Alert` and `Synthetic_Block`. |

## Capture

The inputs came from `internal/apextest/testdata/conformance/dml_policies/project`. Each deployment set the project source API and the Apex class and trigger metadata to the indicated version. The capture selected the original methods from `DmlPolicyObservationTest` and `DmlPolicyRouteObservationTest`, retaining their helpers, mocks and assertions. After a successful deployment, each class ran separately with `sf apex run test --synchronous` at the same API. Each row came from that method's intentional `System.AssertException`. Both configurations produced 437 observations.

A preliminary standard-rule capture completed at 50.0. Source tracking interrupted the next deployment. The repeat used `--ignore-conflicts` on the owned project, completed both sweeps, and supplied the table. The Dev Hub confirmed deletion of both scratch orgs.

## Replay

The complete fixture at `481bd97873` matched all 437 configured observations. To reproduce the reported gate differences, retain the queue and triggers and omit the `matchingRules`, `duplicateRules` and `assignmentRules` directories from a temporary copy. With that revision's default Glade configuration, this reproduces all 342 reported differences. The additional update-via-record control also reproduces the extra Case update at every API.

Enabling Glade's standard duplicate rules in the temporary project reconciles the 285 reported Contact probe/version pairs. The two `options_true` Block controls distinguish the standard Contact alert from the fixture's custom block. The Case insert and update transcripts distinguish a missing default assignment rule from the active rule that transfers ownership to the queue. `TestDMLPolicyProjectRuleConfigurations` compares the named Apex test results with both columns for every version.
