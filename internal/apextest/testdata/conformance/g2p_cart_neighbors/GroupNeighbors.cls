@IsTest private class GroupNeighbors {
 private static void exercise(String mode) {
    WebCart w=BasketRecords.make('Active', mode!='disabled', false);
    CartDeliveryGroup a=new CartDeliveryGroup(CartId=w.Id,Name='One'), b=new CartDeliveryGroup(CartId=w.Id,Name='Two'); insert new List<CartDeliveryGroup>{a,b};
    Product2 product=new Product2(Name='Sample',IsActive=true); insert product;
    CartItem first=new CartItem(CartId=w.Id,Name='First',CartDeliveryGroupId=a.Id,Quantity=1,Type=mode=='charge'?'Charge':'Product',SalesPrice=5);
    if (mode=='sku') first.SKU='sku'; else if(mode!='charge') first.Product2Id=product.Id;
    CartItem second=new CartItem(CartId=w.Id,Name='Second',CartDeliveryGroupId=mode=='shared'?a.Id:b.Id,Type='Product',Quantity=1,Product2Id=product.Id,SalesPrice=4);
    insert new List<CartItem>{first,second};
    CartExtension.Cart c=CartExtension.CartTestUtil.getCart(w.Id);
    CartExtension.CartItem x=c.getCartItems().get(0), y=c.getCartItems().get(1);
    if(x.getId()!=first.Id){ CartExtension.CartItem tmp=x; x=y; y=tmp; }
    System.assertEquals(first.Id,x.getId()); System.assertEquals(second.Id,y.getId());
    CartExtension.CartDeliveryGroup source=c.getCartDeliveryGroups().get(0), target=c.getCartDeliveryGroups().get(1);
    if(source.getId()!=a.Id){CartExtension.CartDeliveryGroup tmp=source;source=target;target=tmp;}
    String row='initial='+x.getCartDeliveryGroup().getName()+'/'+y.getCartDeliveryGroup().getName();
    if(mode=='shared') source.setName('Renamed');
    else x.setCartDeliveryGroup(target);
    row+='|after='+x.getCartDeliveryGroup().getName()+'/'+y.getCartDeliveryGroup().getName();
    CartExtension.Cart fresh=CartExtension.CartTestUtil.getCart(w.Id);
    CartExtension.CartItem loaded=fresh.getCartItems().get(0); if(loaded.getId()!=first.Id)loaded=fresh.getCartItems().get(1);
    String full=String.valueOf(first.Id);
    row+='|reload='+loaded.getCartDeliveryGroup().getName()+'|15='+(new CartExtension.ItemArrange.Builder().withCartItemId(full.substring(0,15)).build().getCartItemId()==x.getId())
        +'|18='+(new CartExtension.ItemArrange.Builder().withCartItemId(full).build().getCartItemId()==x.getId())+'|size='+full.length();
    System.assert(false,'OBS|'+row);
 }
 @IsTest static void splitGroup(){exercise('split');}
 @IsTest static void disabledGroup(){exercise('disabled');}
 @IsTest static void chargeGroup(){exercise('charge');}
 @IsTest static void skuGroup(){exercise('sku');}
 @IsTest static void sharedGroup(){exercise('shared');}
}
