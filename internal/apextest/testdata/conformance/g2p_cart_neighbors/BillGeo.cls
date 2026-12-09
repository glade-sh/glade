@IsTest private class BillGeo {
 @IsTest static void fields() {
    WebCart w = BasketRecords.make('Checkout',true,true);
    w.BillingState='California'; w.BillingCountry='United States'; w.BillingPostalCode='94301';
    w.BillingLatitude=37.125; w.BillingLongitude=-122.25; w.BillingGeocodeAccuracy='Address'; update w;
    System.Address a=CartExtension.CartTestUtil.getCart(w.Id).getBillingAddress();
    String state=a.getState(), country=a.getCountry(), stateCode=a.getStateCode(), countryCode=a.getCountryCode(), postal=a.getPostalCode();
    Double latitude=a.getLatitude(), longitude=a.getLongitude();
    String accuracy=a.getGeocodeAccuracy();
    System.assert(false,'OBS|'+state+'|'+country+'|'+stateCode+'|'+countryCode+'|'+postal+'|'+latitude+'|'+longitude+'|'+accuracy+'|string='+(accuracy!=null));
 }
}
