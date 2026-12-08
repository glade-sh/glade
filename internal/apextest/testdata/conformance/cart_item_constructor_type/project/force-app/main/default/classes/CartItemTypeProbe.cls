@IsTest
private class CartItemTypeProbe {
    private static CartExtension.Cart selectedCart() {
        Account buyer = new Account(Name = 'Buyer');
        insert buyer;
        Product2 product = new Product2(Name = 'Parcel', IsActive = true);
        insert product;
        WebStore store = new WebStore(Name = 'Store', OptionsCartCalculateEnabled = true);
        insert store;
        WebCart record = new WebCart(Name = 'Cart', WebStoreId = store.Id, AccountId = buyer.Id, Status = 'Checkout');
        insert record;
        CartDeliveryGroup groupRecord = new CartDeliveryGroup(Name = 'Shipment', CartId = record.Id);
        insert groupRecord;
        insert new CartItem(Name = 'Ordinary item', CartId = record.Id, CartDeliveryGroupId = groupRecord.Id,
            Product2Id = product.Id, Quantity = 1, SKU = 'PARCEL', Type = 'Product');

        CartExtension.Cart cart = CartExtension.CartTestUtil.getCart(record.Id);
        CartExtension.CartDeliveryGroup g = cart.getCartDeliveryGroups().get(0);
        CartExtension.CartDeliveryGroupMethod method = new CartExtension.CartDeliveryGroupMethod('Ground', 4.25, product.Id);
        g.getCartDeliveryGroupMethods().add(method);
        g.setSelectedCartDeliveryGroupMethod(method);
        return cart;
    }

    private static void observeItem(String testName, CartExtension.SalesItemTypeEnum kind) {
        CartExtension.Cart cart = selectedCart();
        CartExtension.CartDeliveryGroup g = cart.getCartDeliveryGroups().get(0);
        CartExtension.CartItem item = new CartExtension.CartItem(kind, g, 'Postage');
        Map<String, Object> row = new Map<String, Object>();
        row.put('constructedType', item.getType());
        item.setTotalPrice(4.25);

        CartExtension.CartItemList items = cart.getCartItems();
        Integer beforeSize = items.size();
        row.put('beforeSize', beforeSize);
        row.put('seedType', items.get(0).getType());
        items.add(item);
        row.put('retainedSize', items.size());
        row.put('freshSize', cart.getCartItems().size());
        if (cart.getCartItems().size() > beforeSize) {
            CartExtension.CartItem added = cart.getCartItems().get(beforeSize);
            row.put('indexedName', added.getName());
            row.put('indexedType', added.getType());
            row.put('indexedPrice', added.getTotalPrice());
        }
        Integer matches = 0;
        Iterator<CartExtension.CartItem> it = cart.getCartItems().iterator();
        while (it.hasNext()) {
            CartExtension.CartItem seen = it.next();
            if (seen.getName() == 'Postage') {
                matches++;
                row.put('iteratedType', seen.getType());
                row.put('iteratedPrice', seen.getTotalPrice());
            }
        }
        row.put('iteratorMatches', matches);
        System.assert(false, 'OBSERVED|' + testName + '|' + JSON.serialize(row));
    }

    @IsTest static void charge() {
        observeItem('charge', CartExtension.SalesItemTypeEnum.CHARGE);
    }

    @IsTest static void productControl() {
        observeItem('productControl', CartExtension.SalesItemTypeEnum.PRODUCT);
    }

    @IsTest static void selectedMethod() {
        CartExtension.Cart cart = selectedCart();
        CartExtension.CartDeliveryGroupMethod selected = cart.getCartDeliveryGroups().get(0).getSelectedCartDeliveryGroupMethod();
        Map<String, Object> row = new Map<String, Object>{
            'selectedName' => selected.getName(), 'selectedFee' => selected.getShippingFee(),
            'initialSize' => cart.getCartItems().size()
        };
        System.assert(false, 'OBSERVED|selectedMethod|' + JSON.serialize(row));
    }

    @IsTest static void chargeAssertions() {
        CartExtension.Cart cart = selectedCart();
        CartExtension.CartDeliveryGroup g = cart.getCartDeliveryGroups().get(0);
        CartExtension.CartItem charge = new CartExtension.CartItem(CartExtension.SalesItemTypeEnum.CHARGE, g, 'Postage');
        charge.setTotalPrice(4.25);
        CartExtension.CartItemList items = cart.getCartItems();
        Integer beforeSize = items.size();
        items.add(charge);
        System.assertEquals(beforeSize + 1, cart.getCartItems().size());
        CartExtension.CartItem added = cart.getCartItems().get(beforeSize);
        System.assertEquals(CartExtension.SalesItemTypeEnum.CHARGE, added.getType());
        System.assertEquals(4.25, added.getTotalPrice());
    }
}
