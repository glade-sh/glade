@IsTest
private class CartGroupProbe {
    private static CartExtension.CartItem itemById(CartExtension.Cart cart, Id wanted) {
        CartExtension.CartItemList items = cart.getCartItems();
        for (Integer i = 0; i < items.size(); i++) {
            if (items.get(i).getId() == wanted) return items.get(i);
        }
        return null;
    }

    private static CartExtension.CartDeliveryGroup groupById(CartExtension.Cart cart, Id wanted) {
        CartExtension.CartDeliveryGroupList groups = cart.getCartDeliveryGroups();
        for (Integer i = 0; i < groups.size(); i++) {
            if (groups.get(i).getId() == wanted) return groups.get(i);
        }
        return null;
    }

    private static String label(Id value, Id first, Id second) {
        if (value == null) return 'null';
        if (value == first) return 'First';
        if (value == second) return 'Second';
        return 'other';
    }

    private static String linked(CartExtension.CartItem item, Id first, Id second) {
        try {
            CartExtension.CartDeliveryGroup g = item.getCartDeliveryGroup();
            if (g == null) return 'null';
            return label(g.getId(), first, second) + '/' + g.getName();
        } catch (Exception e) {
            return e.getTypeName();
        }
    }

    private static String stored(Id itemId, Id first, Id second) {
        CartItem record = [SELECT CartDeliveryGroupId FROM CartItem WHERE Id = :itemId];
        return label(record.CartDeliveryGroupId, first, second);
    }

    private static void exercise(Boolean matchIterator, Boolean contract, Boolean sameGroup) {
        Account buyer = new Account(Name = 'Buyer'); insert buyer;
        WebStore store = new WebStore(Name = 'Store', OptionsCartCalculateEnabled = true, OptionsSplitShipmentEnabled = true); insert store;
        WebCart basket = new WebCart(Name = 'Basket', WebStoreId = store.Id, AccountId = buyer.Id, Status = 'Active'); insert basket;
        CartDeliveryGroup first = new CartDeliveryGroup(Name = 'First', CartId = basket.Id);
        CartDeliveryGroup second = new CartDeliveryGroup(Name = 'Second', CartId = basket.Id);
        insert new List<CartDeliveryGroup>{first, second};
        Product2 one = new Product2(Name = 'Product A', ProductCode = 'A', IsActive = true);
        Product2 two = new Product2(Name = 'Product B', ProductCode = 'B', IsActive = true);
        insert new List<Product2>{one, two};
        CartItem chosen = new CartItem(Name = 'Parcel', Type = 'Product', CartId = basket.Id,
            CartDeliveryGroupId = first.Id, Product2Id = one.Id, Quantity = 1, SalesPrice = 10);
        CartItem other = new CartItem(Name = 'Sibling', Type = 'Product', CartId = basket.Id,
            CartDeliveryGroupId = first.Id, Product2Id = two.Id, Quantity = 1, SalesPrice = 20);
        insert new List<CartItem>{chosen, other};
        Id originalId = chosen.Id;
        CartExtension.Cart cart = CartExtension.CartTestUtil.getCart(basket.Id);
        System.assertEquals(2, cart.getCartItems().size());
        System.assertEquals(2, cart.getCartDeliveryGroups().size());
        CartExtension.CartDeliveryGroup target = groupById(cart, second.Id);
        CartExtension.CartDeliveryGroup initialGroup = groupById(cart, first.Id);
        System.assertEquals('First', initialGroup.getName());
        System.assertEquals('Second', target.getName());
        if (sameGroup) target = initialGroup;
        CartExtension.ItemArrange missing = new CartExtension.ItemArrange.Builder().withCartItemId(one.Id).build();
        System.assertEquals(one.Id, missing.getCartItemId());
        System.assertEquals(null, itemById(cart, missing.getCartItemId()));
        CartExtension.ItemArrange line = new CartExtension.ItemArrange.Builder().withCartItemId(originalId).build();
        System.assertEquals(originalId, line.getCartItemId());
        CartExtension.CartItem item = itemById(cart, originalId);
        if (matchIterator) {
            item = null;
            Iterator<CartExtension.CartItem> items = cart.getCartItems().iterator();
            while (items.hasNext()) {
                CartExtension.CartItem candidate = items.next();
                if (candidate.getId() == line.getCartItemId()) item = candidate;
            }
        }
        System.assertEquals(originalId, item.getId());
        CartExtension.CartItem sibling = itemById(cart, other.Id);
        System.assertEquals(other.Id, sibling.getId());
        String row = 'loaded=' + linked(item, first.Id, second.Id)
            + '|siblingBefore=' + linked(sibling, first.Id, second.Id)
            + '|dbBefore=' + stored(originalId, first.Id, second.Id);
        item.setCartDeliveryGroup(target);
        if (contract) {
            System.assertEquals(target.getName(), item.getCartDeliveryGroup().getName());
            return;
        }
        row += '|after=' + linked(item, first.Id, second.Id)
            + '|fresh=' + linked(itemById(cart, originalId), first.Id, second.Id)
            + '|sibling=' + linked(itemById(cart, other.Id), first.Id, second.Id)
            + '|dbAfter=' + stored(originalId, first.Id, second.Id)
            + '|dbSibling=' + stored(other.Id, first.Id, second.Id);
        System.assert(false, 'OBS|' + row);
    }
    @IsTest static void sameGroup() { exercise(false, false, true); }
    @IsTest static void direct() { exercise(false, false, false); }
    @IsTest static void matched() { exercise(true, false, false); }
    @IsTest static void retained() { exercise(false, true, false); }
}
