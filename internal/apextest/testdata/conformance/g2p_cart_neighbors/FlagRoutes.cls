@IsTest public class FlagRoutes {
 private class Inherit extends CartExtension.CartCalculate {
    Inherit(CartExtension.CartCalculateExecutorMock e){super(e);}
 }
 private class SuperOrch extends CartExtension.CartCalculate {
    SuperOrch(CartExtension.CartCalculateExecutorMock e){super(e);}
    public override void calculate(CartExtension.CartCalculateOrchestratorRequest r){calls+='O';super.calculate(r);}
 }
 private class OverrideExec extends CartExtension.CartCalculateExecutorMock {
    public override void calculate(CartExtension.CartCalculateOrchestratorRequest r){calls+='X';}
 }
 private class SuperExec extends CartExtension.CartCalculateExecutorMock {
    public override void calculate(CartExtension.CartCalculateOrchestratorRequest r){calls+='E';super.calculate(r);}
 }
 private class InheritExec extends CartExtension.CartCalculateExecutorMock {}
 private static String calls='';
 private static String flags(CartExtension.BuyerActions a) {
    return String.join(new List<String>{String.valueOf(a.isCartItemChanged()),String.valueOf(a.isDeliveryGroupChanged()),
        String.valueOf(a.isCouponChanged()),String.valueOf(a.isCheckoutStarted()),String.valueOf(a.isDeliveryMethodSelected()),
        String.valueOf(a.isRecalculationRequested()),String.valueOf(a.isEvaluateShippingRequested()),String.valueOf(a.isEvaluateTaxesRequested())},',');
 }
 public static String observe(String route,Boolean window) {
    String stage='load';
    try {
        CartExtension.Cart c;
        if(route!='nullCart') c=CartExtension.CartTestUtil.getCart(BasketRecords.make(route=='active'?'Active':'Checkout',true,route!='emptyCart').Id);
        stage='mock';
        CartExtension.BuyerActionsMock m=new CartExtension.BuyerActionsMock(c);
        m.setCartItemChanged(true); m.setCouponChanged(true);
        if(route!='mixed'){
            m.setCheckoutStarted(true); m.setRecalculationRequested(true); m.setDeliveryGroupChanged(true);
            m.setDeliveryMethodSelected(true);m.setEvaluateShippingRequested(true);m.setEvaluateTaxesRequested(true);
        }
        stage='details';
        CartExtension.OptionalBuyerActionDetails o=CartExtension.OptionalBuyerActionDetails.empty();
        if(route=='mixed'){
            CartExtension.CartDeliveryGroupChange d=new CartExtension.CartDeliveryGroupChange.Builder().withChangedDeliveryGroup(CartExtension.OptionalCartDeliveryGroup.of(c.getCartDeliveryGroups().get(0))).build();
            CartExtension.CartItemChange i=new CartExtension.CartItemChange.Builder().withChangedItem(CartExtension.OptionalCartItem.of(c.getCartItems().get(0))).withAdded(true).build();
            CartExtension.CouponChange coupon=new CartExtension.CouponChange.Builder().withAdded(true).build();
            o=CartExtension.OptionalBuyerActionDetails.of(new CartExtension.BuyerActionDetails.Builder().withDeliveryGroupChanges(new List<CartExtension.CartDeliveryGroupChange>{d,d}).withCartItemChanges(new List<CartExtension.CartItemChange>{i}).withCouponChanges(new List<CartExtension.CouponChange>{coupon}).build());
        }
        stage='request';
        CartExtension.CartCalculateOrchestratorRequest r=new CartExtension.CartCalculateOrchestratorRequest(c,m,o);
        CartExtension.BuyerActions saved=r.getBuyerActions();
        String before=flags(saved);
        CartExtension.CartCalculateExecutorMock e=new CartExtension.CartCalculateExecutorMock();
        if(route=='baseOverride') e=new OverrideExec();
        if(route=='baseInherited') e=new InheritExec();
        if(route=='superExec') e=new SuperExec();
        stage='calculate';
        if(window) Test.startTest();
        if(route=='superOrch') new SuperOrch(e).calculate(r);
        else if(route=='plainInherited')new Inherit(e).calculate(r);
        else e.calculate(r);
        if(window) Test.stopTest();
        String detail='empty';
        if(r.getOptionalBuyerActionDetails().isPresent()){
            CartExtension.BuyerActionDetails v=r.getOptionalBuyerActionDetails().get();
            detail=String.valueOf(v.getCartItemChanges().size())+'/'+String.valueOf(v.getCouponChanges().size())+'/'+String.valueOf(v.getDeliveryGroupChanges().size());
        }
        return before+'|'+flags(r.getBuyerActions())+'|'+flags(saved)+'|'+flags(m)+'|calls='+calls+'|details='+detail;
    } catch(Exception ex){return stage+'|'+ex.getTypeName()+'|'+ex.getMessage();}
 }
 @IsTest static void plainInherited(){System.assert(false,'OBS|'+observe('plainInherited',true));}
 @IsTest static void baseOverride(){System.assert(false,'OBS|'+observe('baseOverride',true));}
 @IsTest static void baseInherited(){System.assert(false,'OBS|'+observe('baseInherited',true));}
 @IsTest static void superExec(){System.assert(false,'OBS|'+observe('superExec',true));}
 @IsTest static void superOrch(){System.assert(false,'OBS|'+observe('superOrch',true));}
 @IsTest static void active(){System.assert(false,'OBS|'+observe('active',true));}
 @IsTest static void emptyCart(){System.assert(false,'OBS|'+observe('emptyCart',true));}
 @IsTest static void nullCart(){System.assert(false,'OBS|'+observe('nullCart',true));}
 @IsTest static void mixed(){System.assert(false,'OBS|'+observe('mixed',true));}
 @IsTest static void beforeStart(){System.assert(false,'OBS|'+observe('beforeStart',false));}
 @IsTest static void afterStop(){Test.startTest();Test.stopTest();System.assert(false,'OBS|'+observe('afterStop',false));}
}
