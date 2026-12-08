# Filtered Contact visibility under runAs

Captured on 2026-11-30 between 16:18:01 and 16:20:20 UTC in a fresh Developer
scratch org. Deployed the retained selector and test class together at each
source API (62.0, 67.0, 68.0). Ran
`sf apex run test --class-names FilteredContactTest --synchronous` once
per version. The Read rows also matched an earlier single-method capture. Each intentional assertion transported one complete observation
in the test result. [Captured rows](../../../internal/apextest/testdata/conformance/filtered_contact_visibility/org.tsv)

Account, Case and Opportunity internal and external sharing were Private.
Contact internal and external sharing were Controlled by Parent. Before capture,
Organization reported None for Account, Case and Opportunity default access
and ControlledByParent for Contact. The seeded user had the Minimum Access -
Salesforce profile, no role and the ProbeContactRead permission set. It grants
Account and Contact Read and Contact.AccountId field read. The selector checks
object access and read access to Contact.Id, AccountId and LastName on every call.

The owner inserted a matching Contact and a sibling with a different last name,
plus a matching Contact under a second Account. The test called the same selector
as owner, then under runAs before, during and after a manual AccountShare granting
the reader Read (compareRows) or Edit (compareEditRows) on the selected Account. The query projected only Id. Separate
queries checked the parent and child by Id, the stored parent and exact surname,
the sibling count, an absent surname and the other parent. No data identifiers
are present in the rows.
