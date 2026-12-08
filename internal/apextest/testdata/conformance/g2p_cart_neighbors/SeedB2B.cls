@IsTest private class SeedB2B {
 @IsTest static void seededItem() {
    CartExtension.Cart c=CartExtension.CartTestUtil.createCart(CartExtension.WebStoreTypeEnum.B2B);
    CartExtension.CartItem i=c.getCartItems().get(0);
    CartExtension.CartDeliveryGroup g=i.getCartDeliveryGroup();
    Id expected=c.getCartDeliveryGroups().get(0).getId();
    Id hit=new CartExtension.ItemArrange.Builder().withCartItemId(i.getId()).build().getCartItemId();
    Id miss=new CartExtension.ItemArrange.Builder().withCartItemId(expected).build().getCartItemId();
    System.assert(false,'OBS|group='+(g!=null && g.getId()==expected)+'|match='+(i.getId()==hit)+'|miss='+(i.getId()==miss));
 }
}
