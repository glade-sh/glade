# Contact reads through manual Account sharing

Two Developer scratch orgs ran the same saved Apex test. Each used internal Standard User fixtures in two declared roles. VisSenior owns the records and VisJunior, its immediate subordinate, observes them. Neither fixture user received extra permission sets. Account, Case and Opportunity sharing was Private. Contact sharing was Private in one org and ControlledByParent in the other. Internal and external sharing models were deployed together. Organization.DefaultAccountAccess and DefaultContactAccess were read back before each test.

Three private Accounts grant the observer manual Read access. A1 holds the target and its sibling. A2 holds the control Contact. With private Contacts the Account shares grant no child access and a separate manual ContactShare grants Read on the control. With parent-controlled Contacts the Account shares omit ContactAccessLevel and the fixture creates no ContactShare.

Each run selected ProbeVisibilityTest.observe synchronously with sf apex run test. Inside System.runAs(observer), the with-sharing service queried the three Accounts, the Contacts by AccountId and UserRecordAccess for the same six fixture IDs. The test administrator changed only the target Contact owner between snapshots. The query results use fixture labels so each row can be compared across both states without publishing record IDs.

The deliberate final Apex assertion transports both observations. In org.tsv an empty contacts cell is a returned empty list. Each access entry contains the record label, HasReadAccess, HasEditAccess, HasDeleteAccess, HasTransferAccess, HasAllAccess and MaxAccessLevel in that order.

| Contact model | Apex and request API | Native test start (CLI) |
| --- | --- | --- |
| Private | 62.0 | 2026-11-30T14:22:33.960Z |
| Private | 67.0 | 2026-11-30T14:22:44.234Z |
| Private | 68.0 | 2026-11-30T14:22:54.194Z |
| ControlledByParent | 62.0 | 2026-11-30T14:22:27.551Z |
| ControlledByParent | 67.0 | 2026-11-30T14:22:38.942Z |
| ControlledByParent | 68.0 | 2026-11-30T14:22:48.794Z |

### Pinned build comparison

At `e15f33b0d4587649bac58b319829bd2ef8fb708f`, the named test on Glade matched both private Contact snapshots at all three APIs. With Contacts controlled by parent, Glade returned all three Accounts but zero Contacts on A1 before the transfer. Afterward it returned only the target. Salesforce returned the sibling and the target in both states. The direct UserRecordAccess rows also differed for the non-owned Contacts. The separate Contact on A2 exhibited the same parent-controlled read discrepancy.
