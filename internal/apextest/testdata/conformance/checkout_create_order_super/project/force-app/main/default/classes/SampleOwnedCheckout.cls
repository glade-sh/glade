global class SampleOwnedCheckout extends CartExtension.CheckoutCreateOrder {
    global override CartExtension.CreateOrderResponse createOrder(CartExtension.CreateOrderRequest req) {
        return new CartExtension.CreateOrderResponse(new CartExtension.OrderGraph());
    }
}
