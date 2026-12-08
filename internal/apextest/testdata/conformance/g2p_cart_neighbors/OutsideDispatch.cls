@IsTest private class OutsideDispatch {
 @IsTest static void outsideClass(){
    CartExtension.Cart c=CartExtension.CartTestUtil.getCart(BasketRecords.make('Checkout',true,true).Id);
    CartExtension.BuyerActionsMock m=new CartExtension.BuyerActionsMock(c);m.setCouponChanged(true);
    CartExtension.CartCalculateExecutorMock e=new PlainOverride();
    e.calculate(new CartExtension.CartCalculateOrchestratorRequest(c,m,CartExtension.OptionalBuyerActionDetails.empty()));
    System.assert(false,'OBS|called='+PlainOverride.count+'|flag='+m.isCouponChanged());
 }
}
