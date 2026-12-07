# Component tab identities in describeTabs

Chunk 11 holds the saved `Case159TabProbe` probe, run as an `@IsTest`
method, at API 50.0 through 68.0. Exact replay compared 19 keys, fixed zero,
and left 19 open. No code changed.

The grid org's `Schema.describeTabs()` listed none of the four custom
component tabs, so every native row records `{}`. Glade lists `RoadAura`,
`RoadAuraTwo`, `RoadLwc` and `RoadLwcTwo` from the deployed `RoadClassic`
app, with 15-character `0Ab` and `0Rb` identities.

The checked-in capture `apextest/testdata/conformance/case159_component_tabs`
deployed the same sources byte for byte. It ran the same method as an
`@IsTest` method at 62.0, 67.0 and 68.0 and recorded exactly the four entries
Glade returns. The same conflict affects the tab equality probe in chunk 03
(see describe-tabs-runtime.md). No captured fact separates the grid org from
the dedicated capture, so the tab listing is unchanged. These keys stay open
until a recapture explains the empty native listing.

The `&#124;` entity in the native debug line is the debug-log pipe
transport. The comparator decodes it on a later campaign commit.
