@IsTest private class BillReload {
 @IsTest static void reloadSeeded() {
    CartExtension.Cart cart=CartExtension.CartTestUtil.createCart();
    Id cartId=cart.getId(); WebCart w=[SELECT Id,BillingStreet,BillingCity FROM WebCart WHERE Id=:cartId];
    System.Address initial=CartExtension.CartTestUtil.getCart(w.Id).getBillingAddress();
    w.BillingStreet='Sample Street'; w.BillingCity='Sample City'; update w;
    System.Address loaded=CartExtension.CartTestUtil.getCart(w.Id).getBillingAddress();
    System.assert(false,'OBS|initialNull='+(initial==null)+'|'+loaded.getStreet()+'|'+loaded.City);
 }
}
