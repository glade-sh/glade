# Cart orchestrator callback observations

On 2026-11-30 from 11:14 to 11:15 UTC, a fresh Developer scratch org ran
`OrchSliceTest` synchronously. The project and both Apex classes were deployed
at each source API, 62.0, 67.0 and 68.0. All 19 methods at each API returned
their observation through the final `OBSERVED` assertion. The five original
controls at 62.0 and 67.0 reproduced their checked-in rows. The scratch
org was deleted and the Dev Hub confirmed zero matching active scratch orgs.
[Native rows and project](../../../internal/apextest/testdata/conformance/cart_orchestrator_runtime)

The scratch definition under the cart_orchestrator_runtime fixture enables
MultiCurrency, OrderManagement, OrderSaveBehaviorBoth, B2BCommerce and
Communities. Orders, enhanced Commerce orders, order management, networks and
Commerce are enabled. Each new method loads a Checkout WebCart from a store
with cart calculation enabled, one delivery group and one Product cart item.

The vectors record delivery group changed, cart item changed, checkout started,
coupon changed, delivery method selected, evaluate shipping, evaluate taxes
and recalculation requested, in that order. `before` and `after` read the
request around the synchronous call. `savedAfter` reads the buyer actions
obtained before dispatch. `mockAfter` reads the original buyer-actions mock.
The executor appends each callback to a test-local list in invocation order.

| Request | Inherited CartCalculate with recording executor | Project override in OrchSlice |
| --- | --- | --- |
| Delivery group changed, one delivery-group detail | No callbacks | S, SP, PS |
| Delivery group changed, empty details | No callbacks | S, SP, PS |
| Fresh actions, empty details | No callbacks | No callbacks |
| Evaluate shipping and taxes, empty details | No callbacks | S, SP, PS, T |
| Recalculation requested, empty details | No callbacks | P, M, I |

P is prices, M promotions, I inventory, S shipping, SP shippingPromotions,
PS postShipping and T tax. The project override preserved every flag. Only
the recalculation control selected P, M and I among these five project cases.
The two delivery-only requests entered dispatch with only the delivery-group
flag set, for both forms of optional details.

The inherited calculate path cleared all flags. Direct calls to the default
executor calculate method on either a plain executor or its recording
subclass also cleared the original mock and both request views. An executor
that overrode calculate received that call once and preserved all eight flags.

## Pinned build comparison

Glade at `e15f33b0d4587649bac58b319829bd2ef8fb708f` rejected the
executor's calculate override with GLADESEMA016. A separate replay at
source API 68.0 isolated the other 18 methods from that declaration. All
five project dispatch cases and all five original controls matched Salesforce.
The six inherited dispatch cases threw System.UnsupportedOperationException.
The direct subclass executor retained the flags, and a direct call on the
plain executor threw System.UnsupportedOperationException.

Neither Salesforce nor the pinned project override selected prices, promotions
or inventory on either delivery-only request. The synthetic reproduces a
default-executor discrepancy and does not reproduce extra project callbacks.
