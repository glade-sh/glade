# Authenticated Contact reads after an AccountShare commits

In a fresh Developer scratch org, an administrator called the saved
`CommittedContactSeed` class from Execute Anonymous. The class inserted two
Accounts, their Contacts, and a manual Read share on one Account for a
Standard User. A matching Contact existed under each Account. The
shared Account also had a Contact with a different last name.

After that request committed, the administrator and then the authenticated
recipient ran the same anonymous SOQL against those specific Account IDs.
Both readers projected only Contact.Id and filtered on AccountId and LastName.
The identity observation compares UserInfo.getUserId() with the actual share
recipient. Only booleans and row counts were exported.

At each integer API from 50.0 through 68.0, the saved class metadata, deployment
and Execute Anonymous requests used that version. Each version used fresh
records. The owner found the matching Contact under both Accounts. The
recipient found it only under the shared Account. Both readers found zero
rows for the absent surname. A second API 68.0 run reproduced all eight
observations. [Native rows](../../../internal/vm/testdata/conformance/committed_account_share/org.tsv)

## Reproduction

Create a 30-day Developer scratch org. Use `sf org create user` to
authenticate a second user in the same org with profile `Standard User` and
last name `CommittedShareReader`. Set `SF_CAPTURE_RECIPIENT` to its local
target. Use the administrator as the harness target.

Deploy the fixture's object metadata at API 68.0. Confirm in Organization
that DefaultAccountAccess, DefaultCaseAccess and DefaultOpportunityAccess
are None and DefaultContactAccess is ControlledByParent before starting the
matrix. Each version then deploys the fixture project and grants the recipient
the permission set required for Execute Anonymous. Run the step table with
`capture-run.sh PRIVATE_DIR --steps TABLE OWNER {50..68}.0` under Bash.
The completed run's Dev Hub active scratch-org record count went from one
before deletion to zero after deletion. [Step table](../../../internal/vm/testdata/conformance/committed_account_share/steps.tsv)
