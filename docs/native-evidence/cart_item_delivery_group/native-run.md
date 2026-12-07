# Loaded cart item delivery groups

A fresh Enterprise scratch org enabled B2BCommerce, Communities, commerceEnabled and enableNetworksEnabled. Each method inserted its own store with cart calculation and split shipments enabled. Both product-backed items initially referenced the first of two delivery groups. Item and group selection used the inserted record IDs. A product ID supplied to the same builder matched neither item.

The class was deployed once per version with a numeric suffix. A Tooling API query verified the class versions. Each class ran with `sf apex run test --synchronous --class-names`. The three observation methods used assertion messages to return their rows. The retained method ran the chained getter assertion. The getter observations report the group ID as a synthetic label followed by its name. The database columns come from separate SOQL reads. The fixture issued no DML after the setter.

The named test runs finished on 2026-11-30 at 11:34:24 UTC (API 68.0), 11:34:34 UTC (67.0) and 11:34:48 UTC (62.0). The Dev Hub reported one active record for the scratch org before deletion and zero afterward.

At all three APIs, the pinned Glade build (`e15f33b0d4587649bac58b319829bd2ef8fb708f`) returned the item's own name on the initial group read. The direct setter and fresh lookup returned the destination group. The iterator failed to match the original ID, and the sibling's group read returned its item name. SOQL continued to return the initial group. See the [Salesforce rows](../../../internal/apextest/testdata/conformance/cart_item_delivery_group/org.tsv).
