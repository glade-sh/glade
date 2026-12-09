@IsTest private class OptionalDetails {
    private static void observeBuyerActionDetails(Boolean present, Boolean check) {
        CartExtension.Cart cart = CartExtension.CartTestUtil.getCart(BasketRecords.make('Checkout', true, true).Id);
        CartExtension.OptionalBuyerActionDetails optional = present
            ? CartExtension.OptionalBuyerActionDetails.of(new CartExtension.BuyerActionDetails.Builder().build())
            : CartExtension.OptionalBuyerActionDetails.empty();
        String observation = 'unchecked';
        if (check) observation = 'present=' + optional.isPresent();
        try {
            observation += '|firstNull=' + (optional.get() == null);
            observation += '|secondNull=' + (optional.get() == null);
        } catch (Exception e) {
            observation += '|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'OBS|' + observation);
    }
    @IsTest static void directBuyerActionDetails() { observeBuyerActionDetails(true, false); }
    @IsTest static void checkedBuyerActionDetails() { observeBuyerActionDetails(true, true); }
    @IsTest static void emptyDirectBuyerActionDetails() { observeBuyerActionDetails(false, false); }
    @IsTest static void emptyCheckedBuyerActionDetails() { observeBuyerActionDetails(false, true); }
    private static void observeCartItem(Boolean present, Boolean check) {
        CartExtension.Cart cart = CartExtension.CartTestUtil.getCart(BasketRecords.make('Checkout', true, true).Id);
        CartExtension.OptionalCartItem optional = present
            ? CartExtension.OptionalCartItem.of(cart.getCartItems().get(0))
            : CartExtension.OptionalCartItem.empty();
        String observation = 'unchecked';
        if (check) observation = 'present=' + optional.isPresent();
        try {
            observation += '|firstNull=' + (optional.get() == null);
            observation += '|secondNull=' + (optional.get() == null);
        } catch (Exception e) {
            observation += '|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'OBS|' + observation);
    }
    @IsTest static void directCartItem() { observeCartItem(true, false); }
    @IsTest static void checkedCartItem() { observeCartItem(true, true); }
    @IsTest static void emptyDirectCartItem() { observeCartItem(false, false); }
    @IsTest static void emptyCheckedCartItem() { observeCartItem(false, true); }
    private static void observeCartDeliveryGroup(Boolean present, Boolean check) {
        CartExtension.Cart cart = CartExtension.CartTestUtil.getCart(BasketRecords.make('Checkout', true, true).Id);
        CartExtension.OptionalCartDeliveryGroup optional = present
            ? CartExtension.OptionalCartDeliveryGroup.of(cart.getCartDeliveryGroups().get(0))
            : CartExtension.OptionalCartDeliveryGroup.empty();
        String observation = 'unchecked';
        if (check) observation = 'present=' + optional.isPresent();
        try {
            observation += '|firstNull=' + (optional.get() == null);
            observation += '|secondNull=' + (optional.get() == null);
        } catch (Exception e) {
            observation += '|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'OBS|' + observation);
    }
    @IsTest static void directCartDeliveryGroup() { observeCartDeliveryGroup(true, false); }
    @IsTest static void checkedCartDeliveryGroup() { observeCartDeliveryGroup(true, true); }
    @IsTest static void emptyDirectCartDeliveryGroup() { observeCartDeliveryGroup(false, false); }
    @IsTest static void emptyCheckedCartDeliveryGroup() { observeCartDeliveryGroup(false, true); }
}
