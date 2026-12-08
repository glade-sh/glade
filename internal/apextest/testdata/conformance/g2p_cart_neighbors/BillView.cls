@IsTest private class BillView {
 private static void check(Boolean populated, Boolean custom) {
    WebCart w=BasketRecords.make('Checkout',true,true);
    if(populated){w.BillingCity='Sample City';update w;}
    CartExtension.Cart c=CartExtension.CartTestUtil.getCart(w.Id);
    String obs;
    try {
        if(custom) {
            Object val=c.getCustomField('BillingAddress');
            obs=val==null?'null':JSON.serialize(val);
        } else {
            Map<String,Object> obj=(Map<String,Object>)JSON.deserializeUntyped(JSON.serialize(c));
            obs='missing';
            for(String k:obj.keySet()) if(k.equalsIgnoreCase('BillingAddress')) obs=k+'='+JSON.serialize(obj.get(k));
        }
    } catch(Exception e){obs=e.getTypeName()+'|'+e.getMessage();}
    System.assert(false,'OBS|'+obs);
 }
 @IsTest static void customFull(){check(true,true);}
 @IsTest static void customEmpty(){check(false,true);}
 @IsTest static void jsonFull(){check(true,false);}
 @IsTest static void jsonEmpty(){check(false,false);}
}
