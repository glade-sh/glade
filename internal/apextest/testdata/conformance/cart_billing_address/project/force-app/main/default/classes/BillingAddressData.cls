@IsTest
public class BillingAddressData {
    public static CartExtension.Cart cart(Boolean populated) {
        Account buyer = new Account(Name = 'Sample Buyer');
        insert buyer;
        WebStore store = new WebStore(Name = 'Sample Store', OptionsCartCalculateEnabled = true);
        insert store;
        WebCart web = new WebCart(Name = 'Sample Cart', AccountId = buyer.Id,
            WebStoreId = store.Id, Status = 'Checkout');
        if (populated) {
            web.BillingStreet = '12 Sample Lane';
            web.BillingCity = 'Sample City';
        }
        insert web;
        CartDeliveryGroup delivery = new CartDeliveryGroup(Name = 'Sample Group', CartId = web.Id);
        insert delivery;
        insert new CartItem(Name = 'Sample Item', CartId = web.Id, CartDeliveryGroupId = delivery.Id,
            Quantity = 1, SKU = 'sample', Type = 'Product');
        return CartExtension.CartTestUtil.getCart(web.Id);
    }
}
