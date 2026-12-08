# SOSL Contact parent selection

Two saved tests execute `FIND 'Synthetic' IN ALL FIELDS RETURNING Contact(Id, Account.Name)`. One inserts an Account and Contact and supplies the Contact through `Test.setFixedSearchResults`; native returns one group containing one record. The other has no fixed-result setup; native returns one empty group. These outcomes are unchanged at APIs 50, 58, 62 and 68.

At 50 and 58, Glade rejects `Account` as an unknown Contact column before returning a group. At 62 and 68, it matches each native outcome. The rows include four differences and four matching controls. Native scratch deletion was verified and Glade used the bound Tier 1 binary. The fixed-result row and the unseeded row are distinct routes through test search behavior; neither proves indexing readiness or result ordering.

No native boundary B is established: native is unchanged at the four samples, while intermediate versions and anonymous execution have not been measured. Inspect `internal/vm/sosl_contracts.go` `validateSOSLSelections`, including its version-dependent metadata selection and `soql.ValidateReferences`; the specific underlying predicate needs a focused product test.
