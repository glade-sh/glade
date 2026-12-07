# Checkout order creation in an Apex test

Captured on 2026-11-30 between 13:13 and 13:25 UTC with Salesforce CLI 2.159.7.
The Commerce scratch org used Enterprise edition, B2BCommerce and Communities,
with commerceEnabled and enableNetworksEnabled set to true. Each deployment
set the project and all four Apex classes to the API in the row, then ran
`sf apex run test --class-names CheckoutCapture`. Each method ran in its own
test transaction. No checkout flow, HTTP mock or external order service was invoked by the fixture.

The fixture inserts a product, verifies the cart line refers to it and asserts
that the request was constructed. The observation catches exceptions only
around createOrder and labels any error inspecting the response separately.
The intentional final assertion carries the observation into the native test result.
The cart's own inserted delivery group ID is replaced with `{groupId}` inside
Apex. All other exception text is compared literally.

At all three APIs a base call, direct super call, and private virtual helper
reach the same missing-delivery-method error on the loaded cart. A null
request throws on dereference. The project override returns a response with
a graph for both inputs. An unselected candidate method leaves the missing
selection error intact. With a selection, OrderDeliveryMethod is absent from
global describe. The lookup throws an uncatchable UnexpectedException using
the explicit reference number, or the method name when no reference was set.

A second scratch org used Developer edition with no features or settings.
The same three checkout subclasses deployed. A null-only version of
CheckoutCapture containing observe and the four null test methods ran at
each API. Deploying the populated fixture failed on the Commerce sObject
types listed in plain-org.tsv, before createOrder could execute.
The separate CheckoutPlaceOrder.validate observations remain in
`internal/apextest/testdata/conformance/commerce_place_order_super_validate/org.tsv`.

On the pinned Glade build, the API 67.0 base, direct and helper calls all
raised System.NullPointerException with
`CartExtension.CheckoutCreateOrder.createOrder requires non-null arguments`
for populated and null requests. The two project-owned response controls matched.

Additional controls ran at all three APIs between 13:19 and 13:25 UTC. Clearing the
loaded cart's item list before forwarding produced an uncatchable empty-cart
exception. Database.query and Type.forName confirmed that OrderDeliveryMethod
was unavailable. The two additional test observations are in org-controls.tsv.
Running availability.apex with `sf apex run --api-version` at each API
produced the independent anonymous observations in availability.tsv.

Both scratch orgs were deleted after capture. The Dev Hub returned one
active scratch record for each before deletion and zero afterward.

[Probe source, scratch definition, and captured rows](../../../internal/apextest/testdata/conformance/checkout_create_order_super/)
