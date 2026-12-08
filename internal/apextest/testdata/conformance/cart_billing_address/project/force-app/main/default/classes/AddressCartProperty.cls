@IsTest
private class AddressCartProperty {
    @IsTest static void observe() {
        CartExtension.Cart cart = BillingAddressData.cart(true);
        System.Address a = cart.getBillingAddress();
        System.assertNotEquals(null, a);
        System.assertEquals('12 Sample Lane', a.Street);
    }
}
