String out = '';
for (String o : new List<String>{'CreditMemo','FulfillmentOrder','Invoice','Order','OrderItem','OrderItemSummary','OrderPaymentSummary','OrderSummary','Payment','PaymentAuthorization','PaymentGateway','Refund','ReturnOrder','WebCart','WebStore'}) {
    Schema.SObjectType t = Schema.getGlobalDescribe().get(o);
    if (t == null) { out += o + '=noobject;'; continue; }
    String found = 'none';
    for (Schema.ChildRelationship r : t.getDescribe().getChildRelationships())
        if (String.valueOf(r.getChildSObject()) == 'ProcessException') found = r.getField() + ',' + r.getRelationshipName() + ',' + r.isCascadeDelete();
    out += o + '=' + found + ';';
}
System.assert(false, out);
