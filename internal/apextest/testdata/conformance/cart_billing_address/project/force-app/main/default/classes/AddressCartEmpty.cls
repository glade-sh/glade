@IsTest
private class AddressCartEmpty {
    @IsTest static void observe() {
        CartExtension.Cart cart = BillingAddressData.cart(false);
        System.Address a = cart.getBillingAddress();
        System.assertEquals(null, a);
    }
}
