# Native Case user-mode transfer and sharing

The Developer scratch org had both internal and external Case sharing set
to Private. The saved `@IsTest` route used `System.runAs`, and Execute
Anonymous authenticated as a Standard User. Both routes were captured at
APIs 62.0 through 68.0.

An administrator seeded three Cases. One was unshared, one granted the actor
a Manual Edit share, and one was owned by the actor. The administrator
verified that denied transfers preserved the Case owner and the actor's
Manual Edit share.

The saved test requested transfer to a second Standard User. Execute
Anonymous requested transfer to the actor and targeted a public group for
manual shares. The replay setup supplies the record IDs for the Apex
operations.
[Captured outcomes](../../../internal/vm/testdata/conformance/private_case_user_mode_authority/org.tsv)
