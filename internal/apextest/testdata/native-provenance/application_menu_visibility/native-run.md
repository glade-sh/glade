# Application menu visibility

Two fresh Developer scratch orgs used Lightning Experience, an empty namespace,
and no optional features. The first deployments completed on 2026-11-30 at
07:52 UTC. Named Apex tests ran synchronously at class APIs 62.0, 67.0 and
68.0, with default test data isolation. Each test inserted a user and called
System.runAs. The source in MenuInventoryProbe.cls was deployed with a class
name suffix for the API. The administrator variant substituted the profile
name and class name. The visibleApp method assigns the permission set.
The hiddenApp method leaves it unassigned.

The installed org received the SampleDesk Lightning app with the single
standard Account tab. Its Standard User profile explicitly hid the app.
The permission set granted the app and tab. A separate Tooling API query
for CustomApplication with DeveloperName equal to SampleDesk returned one
record here and zero in the second org. Both orgs ran the named tests. The
second initially contained only the test classes, then received the tab-only
permission set for the assigned negative control.

All three lists used WITH SYSTEM_MODE. The middle list removed Id and
ApplicationId without adding a predicate. The final list added only the
ConnectedApplication exclusion. The capture exception carried the synthetic
matches from each list in order. Each match contains Name, Label and Type.
An absent observation means no match by synthetic label or name.

Subsequent deployments isolated profile and permission-set grants. The first
org enabled app visibility on the profile. The second then received the app
without a profile grant, followed by a hidden administrator profile setting
and an app permission grant. Each configuration was probed before the next
deployment. The administrator could see the app even with the explicit hidden
setting.

On the pinned build the assigned and unprovisioned controls matched all three
lists at all three APIs. The unassigned Standard User with the hidden profile
saw the deployed app in all three lists.
