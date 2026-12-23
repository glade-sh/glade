String out = '';
for (String s : new List<String>{'ProcessException.AttachedToId', 'WorkPlan.ParentRecordId', 'OpportunityPartner.AccountToId'}) {
    List<String> p = s.split('\\.');
    Schema.SObjectType t = Schema.getGlobalDescribe().get(p[0]);
    if (t == null) { out += s + '=noobject;'; continue; }
    Schema.SObjectField f = t.getDescribe().fields.getMap().get(p[1]);
    if (f == null) { out += s + '=nofield;'; continue; }
    List<String> names = new List<String>();
    for (Schema.SObjectType r : f.getDescribe().getReferenceTo()) names.add(String.valueOf(r));
    out += s + '=' + String.join(names, ',') + ';';
}
for (String o : new List<String>{'OrderSummary','OrderItemSummary','OrderPaymentSummary','FulfillmentOrder','WebCart','WebStore','ChangeRequest','Incident','Problem'}) out += o + '=' + Schema.getGlobalDescribe().containsKey(o) + ';';
System.assert(false, out);
