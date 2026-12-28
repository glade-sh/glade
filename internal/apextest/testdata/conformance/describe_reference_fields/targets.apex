Map<String,Schema.SObjectType> g = Schema.getGlobalDescribe();
List<String> rows = new List<String>();
for (String path : new List<String>{'AppMenuItem.ApplicationId','LightningUriEvent.PreviousPageEntityId','LightningUriEvent.RecordId','LoginAsEvent.LoginHistoryId','LoginEvent.AuthServiceId','LoginEvent.LoginGeoId','LoginEvent.LoginHistoryId','PlatformAction.GroupId','UriEvent.RecordId','UserAppMenuItem.ApplicationId','Payment.PaymentMethodId','PaymentAuthorization.PaymentMethodId','Refund.PaymentMethodId','CardPaymentMethod.Id','ApptBundleAggrPolicy.AggregationOrder','ApptBundleAggrPolicy.DateValue','Contact.AccountId','Contact.LastName','Task.WhoId'}) {
    Schema.SObjectType obj = g.get(path.substringBefore('.').toLowerCase());
    if (obj == null) { rows.add(path + ' absent'); continue; }
    Schema.SObjectField fld = obj.getDescribe().fields.getMap().get(path.substringAfter('.'));
    if (fld == null) { rows.add(path + ' nofield'); continue; }
    Schema.DescribeFieldResult d = fld.getDescribe();
    List<String> names = new List<String>();
    for (Schema.SObjectType t : d.getReferenceTo()) { names.add(String.valueOf(t)); }
    rows.add(path + ' ' + d.getType() + ' [' + String.join(names, ',') + ']');
}
System.assert(false, 'TARGETS|' + String.join(rows, '|'));
