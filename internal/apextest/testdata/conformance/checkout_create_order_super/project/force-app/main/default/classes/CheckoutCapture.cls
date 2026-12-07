@IsTest
private class CheckoutCapture {
    private static Id groupId;
    private static CartExtension.CreateOrderRequest request() {
        Account buyer = new Account(Name = 'Sample buyer');
        insert buyer;
        WebStore store = new WebStore(Name = 'Sample store');
        insert store;
        WebCart cartRow = new WebCart(Name = 'Sample cart', WebStoreId = store.Id, AccountId = buyer.Id);
        insert cartRow;
        CartDeliveryGroup delivery = new CartDeliveryGroup(Name = 'Sample group', CartId = cartRow.Id);
        insert delivery;
        groupId = delivery.Id;
        Product2 product = new Product2(Name = 'Sample product', IsActive = true);
        insert product;
        insert new CartItem(Name = 'Sample line', SalesPrice = 10, Quantity = 1, CartId = cartRow.Id,
                            CartDeliveryGroupId = delivery.Id, Product2Id = product.Id, Type = 'Product');
        CartExtension.Cart cart = CartExtension.CartTestUtil.getCart(cartRow.Id);
        System.assertEquals(1, cart.getCartItems().size());
        System.assertEquals(product.Id, cart.getCartItems().get(0).getProduct2Id());
        CartExtension.CreateOrderRequest req = new CartExtension.CreateOrderRequest(cart, 'synthetic-request');
        System.assertNotEquals(null, req);
        return req;
    }
    private static String observe(CartExtension.CheckoutCreateOrder checkout, CartExtension.CreateOrderRequest req) {
        CartExtension.CreateOrderResponse response;
        try {
            response = checkout.createOrder(req);
        } catch (Exception e) {
            String message = e.getMessage();
            if (groupId != null) message = message.replace(String.valueOf(groupId), '{groupId}');
            return 'call|' + e.getTypeName() + '|' + message;
        }
        if (response == null) return 'response=null';
        try {
            CartExtension.OrderGraph graph = response.getOrderGraph();
            if (graph == null) return 'response=present|graph=null';
            return 'response=present|graph=present';
        } catch (Exception e) {
            return 'response=present|inspect|' + e.getTypeName() + '|' + e.getMessage();
        }
    }
    @IsTest static void baseCart() {
        CartExtension.CreateOrderRequest req = request();
        System.assert(false, 'OBS|' + observe(new CartExtension.CheckoutCreateOrder(), req));
    }
    @IsTest static void baseNull() {
        CartExtension.CreateOrderRequest req = null;
        System.assert(false, 'OBS|' + observe(new CartExtension.CheckoutCreateOrder(), req));
    }
    @IsTest static void directCart() {
        CartExtension.CreateOrderRequest req = request();
        System.assert(false, 'OBS|' + observe(new SampleCheckout(), req));
    }
    @IsTest static void directNull() {
        CartExtension.CreateOrderRequest req = null;
        System.assert(false, 'OBS|' + observe(new SampleCheckout(), req));
    }
    @IsTest static void helperCart() {
        CartExtension.CreateOrderRequest req = request();
        System.assert(false, 'OBS|' + observe(new SampleHelperCheckout(), req));
    }
    @IsTest static void helperNull() {
        CartExtension.CreateOrderRequest req = null;
        System.assert(false, 'OBS|' + observe(new SampleHelperCheckout(), req));
    }
    @IsTest static void ownedCart() {
        CartExtension.CreateOrderRequest req = request();
        System.assert(false, 'OBS|' + observe(new SampleOwnedCheckout(), req));
    }
    @IsTest static void ownedNull() {
        CartExtension.CreateOrderRequest req = null;
        System.assert(false, 'OBS|' + observe(new SampleOwnedCheckout(), req));
    }

    private static String withMethod(Boolean selected, String referenceNumber) {
        CartExtension.CreateOrderRequest req = request();
        CartExtension.CartDeliveryGroup groupRow = req.getCart().getCartDeliveryGroups().get(0);
        CartExtension.CartDeliveryGroupMethod method = new CartExtension.CartDeliveryGroupMethod(
            'Ground', 5, req.getCart().getCartItems().get(0).getProduct2Id());
        if (referenceNumber != null) method.setReferenceNumber(referenceNumber);
        groupRow.getCartDeliveryGroupMethods().add(method);
        if (selected) groupRow.setSelectedCartDeliveryGroupMethod(method);
        return observe(new SampleCheckout(), req);
    }
    @IsTest static void unselectedMethod() {
        System.assert(false, 'OBS|' + withMethod(false, null));
    }
    @IsTest static void selectedMethod() {
        System.assert(false, 'OBS|' + withMethod(true, null));
    }
    @IsTest static void selectedReference() {
        System.assert(false, 'OBS|' + withMethod(true, 'Sample ref'));
    }
    @IsTest static void methodAvailability() {
        System.assert(false, 'OBS|describe=' + Schema.getGlobalDescribe().containsKey('OrderDeliveryMethod'));
    }
    @IsTest static void methodLookup() {
        String queryResult;
        try {
            queryResult = 'rows=' + Database.query('SELECT Id FROM OrderDeliveryMethod LIMIT 1').size();
        } catch (Exception e) {
            queryResult = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'OBS|type=' + (Type.forName('Schema.OrderDeliveryMethod') != null) + '|query=' + queryResult);
    }
    @IsTest static void emptyCart() {
        CartExtension.CreateOrderRequest req = request();
        req.getCart().getCartItems().clear();
        System.assertEquals(0, req.getCart().getCartItems().size());
        System.assert(false, 'OBS|' + observe(new SampleCheckout(), req));
    }
}
