# Component tab equality in describeTabs

Chunk 03 holds the saved `Case159TabEquality` probe, run as an `@IsTest`
method, at API 50.0 through 68.0. Exact replay compared 19 keys, fixed zero,
and left 19 open. No code changed.

The grid org's `Schema.describeTabs()` listed none of the five custom
component tabs: `{"distinctAura":false,"distinctLwc":false,"sameTarget":true,"count":0}`
at every API. Glade lists all five tabs from the deployed `RoadClassic` app
and reports `count` 5 with distinct component identities.

The checked-in capture `apextest/testdata/conformance/case159_component_tab_identity`
deployed the same app, tabs, Aura and LWC sources byte for byte. It ran the
same method as an `@IsTest` method at 62.0, 67.0 and 68.0 and recorded
`count` 5 with `distinctAura` and `distinctLwc` true. Glade matches that
capture. The two native runs conflict at 62.0, 67.0 and 68.0, and no captured
fact (source, route, API or scratch definition) separates them. Changing
Glade toward the grid row would break the dedicated capture's replay. These
keys stay open until a recapture explains the grid org's empty tab list.

The `&#124;` entity in the native debug line is the debug-log pipe
transport. The comparator decodes it on a later campaign commit.
