G1 object write eligibility

org.tsv preserves the ChatterExtension and EmailServicesFunction native rows.
Salesforce captured these isTest rows on November 24–25, 2026 UTC at APIs
50.0, 58.0, 62.0, and 68.0.

The other files use existing captures under internal/apextest/testdata/conformance.
insert-org.tsv projects the insert refusal from nulls_order_required_lookup
and nulls_order_callcenter_lookup for each object and API.
describe-org.tsv projects object CRUD flags from standard_describe_profiles P0,
default route, APIs 62.0 and 67.0.
privacy-org.tsv and prompt-org.tsv preserve the full observations from
nulls_order_privacy_parent_boundary and nulls_order_prompt_site_boundary.

The mixed partial-insert rows in org.tsv were captured on November 25, 2026
in a Developer scratch org and the org was deleted afterward. API 67.0
Execute Anonymous and G1MixedInsertProbe.capture (@IsTest) called
Database.insert(records, false) with a Campaign and one denied SObject in
both orders. The capture records ordered SaveResults, the Campaign count,
and the DML statement and row deltas.
