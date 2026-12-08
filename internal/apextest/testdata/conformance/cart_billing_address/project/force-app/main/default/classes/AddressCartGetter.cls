@IsTest
private class AddressCartGetter {
    @IsTest static void observe() {
        CartExtension.Cart cart = BillingAddressData.cart(true);
        System.Address a = cart.getBillingAddress();
        System.assertNotEquals(null, a);
        System.assertEquals('12 Sample Lane', a.getStreet());
        System.assertEquals('Sample City', a.getCity());
    }
}
