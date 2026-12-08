global virtual class SampleHelperCheckout extends CartExtension.CheckoutCreateOrder {
    global override CartExtension.CreateOrderResponse createOrder(CartExtension.CreateOrderRequest req) {
        return forward(req);
    }
    @TestVisible private virtual CartExtension.CreateOrderResponse forward(CartExtension.CreateOrderRequest req) {
        return super.createOrder(req);
    }
}
