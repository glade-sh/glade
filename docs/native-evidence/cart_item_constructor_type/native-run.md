# Constructed cart item type

On 2026-11-30 UTC, a fresh one-day Enterprise scratch org used the B2BCommerce
and Communities features with commerceSettings.commerceEnabled and
communitiesSettings.enableNetworksEnabled enabled. Each test created its own
account, active product, calculation-enabled WebStore, checkout cart, delivery
group and ordinary product line. It loaded the cart with CartTestUtil.getCart,
added the Ground method to the group and selected it.

Each deployment set the class, project and CLI API versions to the version
under test. `sf apex run test --class-names CartItemTypeProbe --synchronous`
ran all four named test methods. The runs finished at 11:31:25, 11:31:33, 11:31:40 UTC
for APIs 62.0, 67.0 and 68.0 respectively. The scratch org was deleted and
the Dev Hub returned zero active scratch records for it.

The three observation methods deliberately returned their JSON through an
assertion. Their payloads are in `org.tsv`. The fourth method,
`chargeAssertions`, passed all three assertions at every API.

Both constructed item types were readable before adding the item. The retained
and fresh list sizes grew from one to two. Index one and the fresh iterator
both returned the added item with its constructor type and total price 4.25.
The independently retrieved selected method was Ground with fee 4.25.

At the pinned Glade revision `e15f33b0d4587649bac58b319829bd2ef8fb708f`,
both constructor type reads were null, as were the indexed and iterated types.
The size, membership, price, seeded PRODUCT type and selected method matched.
