@IsTest private class CheckedDetails {
    private static String snapshot(CartExtension.BuyerActionDetails details) {
        List<String> values = new List<String>();
        for (CartExtension.CartItemChange change : details.getCartItemChanges()) {
            CartExtension.OptionalCartItem item = change.getChangedItem();
            System.assert(item.isPresent());
            values.add('item=' + item.get().getName() + '/' + change.isAdded());
        }
        for (CartExtension.CouponChange change : details.getCouponChanges()) {
            values.add('coupon=' + change.isRemoved());
        }
        for (CartExtension.CartDeliveryGroupChange change : details.getDeliveryGroupChanges()) {
            CartExtension.OptionalCartDeliveryGroup groupValue = change.getChangedDeliveryGroup();
            System.assert(groupValue.isPresent());
            values.add('group=' + groupValue.get().getName());
        }
        return String.join(values, ',');
    }

    private static void observe(String kind) {
        WebCart stored = BasketRecords.make('Checkout', true, true);
        insert new CartDeliveryGroup(Name='Two', CartId=stored.Id);
        CartExtension.Cart cart = CartExtension.CartTestUtil.getCart(stored.Id);
        CartExtension.BuyerActionDetails.Builder builder = new CartExtension.BuyerActionDetails.Builder();
        CartExtension.BuyerActionsMock flags = new CartExtension.BuyerActionsMock(cart);
        if (kind == 'item') {
            CartExtension.CartItemChange item = new CartExtension.CartItemChange.Builder()
                .withChangedItem(CartExtension.OptionalCartItem.of(cart.getCartItems().get(0))).withAdded(true).build();
            builder.withCartItemChanges(new List<CartExtension.CartItemChange>{item});
            flags.setCartItemChanged(true);
        } else if (kind == 'coupon') {
            CartExtension.CouponChange coupon = new CartExtension.CouponChange.Builder().withRemoved(true).build();
            builder.withCouponChanges(new List<CartExtension.CouponChange>{coupon});
            flags.setCouponChanged(true);
        } else {
            List<CartExtension.CartDeliveryGroupChange> changes = new List<CartExtension.CartDeliveryGroupChange>();
            for (String name : new List<String>{'One','Two'}) {
                for (Integer i = 0; i < cart.getCartDeliveryGroups().size(); i++) {
                    CartExtension.CartDeliveryGroup groupValue = cart.getCartDeliveryGroups().get(i);
                    if (name == groupValue.getName()) {
                        changes.add(new CartExtension.CartDeliveryGroupChange.Builder()
                            .withChangedDeliveryGroup(CartExtension.OptionalCartDeliveryGroup.of(groupValue)).build());
                    }
                }
            }
            builder.withDeliveryGroupChanges(changes);
            flags.setDeliveryGroupChanged(true);
        }
        CartExtension.CartCalculateOrchestratorRequest request = new CartExtension.CartCalculateOrchestratorRequest(
            cart, flags, CartExtension.OptionalBuyerActionDetails.of(builder.build()));
        CartExtension.OptionalBuyerActionDetails details = request.getOptionalBuyerActionDetails();
        System.assert(details.isPresent());
        String before = snapshot(details.get());
        new CartExtension.CartCalculateExecutorMock().calculate(request);
        details = request.getOptionalBuyerActionDetails();
        System.assert(details.isPresent());
        String after = snapshot(details.get());
        System.assert(false, 'OBS|' + before + '|' + after + '|item=' + flags.isCartItemChanged()
            + '|group=' + flags.isDeliveryGroupChanged() + '|coupon=' + flags.isCouponChanged());
    }

    @IsTest static void item() { observe('item'); }
    @IsTest static void coupon() { observe('coupon'); }
    @IsTest static void groups() { observe('groups'); }
}
