# Custom object tabs in the Apex test catalog

On 2026-11-30 between 14:24 and 14:27 UTC, Salesforce returned one additional
row for a user assigned the visible tab permission. Its Name was
`SamplePanel__c` and its Label was `Sample Panels`. The corresponding user
without the grant saw the same ordered pairs as both omitted-tab controls.
The same difference appeared at Apex APIs 62.0, 67.0 and 68.0.

## Project and route

The probe used a fresh, unnamespaced Developer Edition scratch org with
Lightning Experience enabled, no extra features, and US English users. The
deployed object's singular label was `Sample Panel` and its plural label was
`Sample Panels`. Each isolated test method created a Minimum Access - Salesforce
user, inserted the permission set assignments, and entered `System.runAs`.
Both methods ran the same inline query.

```text
List<TabDefinition> rows = [SELECT Name,Label FROM TabDefinition WITH SYSTEM_MODE ORDER BY Label];
```

- **Omitted.** The object, Lightning application and two permission sets were
  deployed first. Both users had object read and application visibility. The
  app contained Home. The second permission set was empty.
- **Present.** The deployment added the object tab to the application. The
  profile hid the tab. The second permission set granted Visible for the tab.
- **Standalone.** The application again contained only Home. Both users received
  a new empty control permission set in place of the common application and
  object access grant. Only the granted user received the tab permission set.

The project API was 68.0. Three copies of the saved probe differed only in
their class names and class API versions. For each deployment, the command
`sf apex run test --class-names SamplePanelInventory62 SamplePanelInventory67 SamplePanelInventory68 --wait 8`
ran six methods. All passed. A trace flag captured the count and every ordered
Name/Label pair in each method's debug log. Each count matched the number of
pairs. Removing the single added pair reproduced the entire ordered control
catalog at that API. The totals and exact synthetic rows appear in the [native observations](../../../internal/apextest/testdata/conformance/custom_object_tab_inventory/org.tsv).
The scratch org was deleted and its active scratch record count fell from one
to zero.

The local test reuses the same class body at each captured API. It compares
the custom tab inventory. The pinned build at
`e15f33b0d4587649bac58b319829bd2ef8fb708f` returned zero matching rows in
all 18 cases, including the six granted cases where Salesforce returned one.

## Sharing count and field projections

Captured on 2026-11-30 in a Developer scratch org with the owned object,
application, tab and permission sets. The saved Apex test classes were
compiled at APIs 62.0, 67.0 and 68.0 and run with `sf apex run test`.
The invocations used a capture assertion to return the same query results
recorded by the fixture's debug output.

All 18 original catalog sizes and custom Name/Label results were reproduced.
The additional `sharingDetails` column records the matching list size,
the scalar `COUNT()`, the projected `[IsCustom, SobjectName]` pairs,
and the list size with an `IsCustom = true` filter. Those queries ran
in a `with sharing` class under `System.runAs` in the same test.
