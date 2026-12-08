@IsTest
private class AddressDeliveryGetter {
    @IsTest static void observe() {
        CartExtension.Cart cart = BillingAddressData.cart(true);
        CartExtension.CartDeliveryGroup delivery = cart.getCartDeliveryGroups().get(0);
        delivery.setDeliverToStreet('12 Sample Lane');
        delivery.setDeliverToCity('Sample City');
        System.Address a = delivery.getDeliverToAddress();
        System.assertNotEquals(null, a);
        System.assertEquals('12 Sample Lane', a.getStreet());
        System.assertEquals('Sample City', a.getCity());
    }
}
