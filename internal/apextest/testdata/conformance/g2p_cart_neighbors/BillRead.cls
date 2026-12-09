@IsTest private class BillRead {
 private static void check(String mode) {
    WebCart w = BasketRecords.make('Checkout',true,true);
    if (mode != 'empty') {
        w.BillingStreet = mode == 'blank' ? ' ' : 'Sample Street';
        if (mode == 'full') w.BillingCity = 'Sample City';
        update w;
        if (mode == 'cleared') { w.BillingStreet=null; update w; }
    }
    System.Address a=CartExtension.CartTestUtil.getCart(w.Id).getBillingAddress();
    String obs = a == null ? 'null' : 'street='+a.getStreet()+'|'+a.Street+'|city='+a.getCity()+'|'+a.City;
    System.assert(false, 'OBS|'+obs);
 }
 @IsTest static void emptyAddress() { check('empty'); }
 @IsTest static void blankAddress() { check('blank'); }
 @IsTest static void clearedAddress() { check('cleared'); }
 @IsTest static void oneAddress() { check('one'); }
 @IsTest static void fullAddress() { check('full'); }
}
