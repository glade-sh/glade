global class SampleCheckout extends CartExtension.CheckoutCreateOrder {
    global override CartExtension.CreateOrderResponse createOrder(CartExtension.CreateOrderRequest req) {
        return super.createOrder(req);
    }
}
