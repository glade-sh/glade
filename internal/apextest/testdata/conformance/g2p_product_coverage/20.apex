Savepoint baseline = Database.setSavepoint();
WorkOrder first = new WorkOrder(Subject='Larch First');
WorkOrder second = new WorkOrder(Subject='Larch Second');
insert new List<WorkOrder>{first,second};
WorkOrderLineItem item = new WorkOrderLineItem(WorkOrderId=first.Id);
insert item;
WarrantyTerm warranty = new WarrantyTerm(WarrantyTermName='Larch Warranty', WarrantyDuration=1);
for (Schema.SObjectField field : new List<Schema.SObjectField>{
    WarrantyTerm.WarrantyType, WarrantyTerm.WarrantyUnitOfTime, WarrantyTerm.EffectiveStartDate
}) {
    for (Schema.PicklistEntry choice : field.getDescribe().getPicklistValues()) {
        if (choice.isActive()) {
            warranty.put(field.getDescribe().getName(), choice.getValue());
            break;
        }
    }
}
Database.SaveResult warrantySetup = Database.insert(warranty, false);
List<Database.SaveResult> results = new List<Database.SaveResult>{
    Database.insert(new ProductConsumed(WorkOrderId=second.Id, WorkOrderLineItemId=item.Id, QuantityConsumed=1), false)
};
List<String> labels = new List<String>{'source-omitted-and-wrong-work-order'};
if (warrantySetup.isSuccess()) {
    results.add(Database.insert(new ProductWarrantyTerm(WarrantyTermId=warranty.Id,
        CoveredProductId=null, CoveredProductFamily=null), false));
    labels.add('coverage-explicit-nulls');
} else {
    for (Database.Error failure : warrantySetup.getErrors()) {
        System.debug('R5G2|20|setup-warranty|' + failure.getStatusCode() + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
    }
}
for (Integer i=0; i<results.size(); i++) {
    if (results[i].isSuccess()) System.debug('R5G2|20|' + labels[i] + '|success');
    for (Database.Error failure : results[i].getErrors()) {
        System.debug('R5G2|20|' + labels[i] + '|' + failure.getStatusCode() + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
    }
}
Database.rollback(baseline);
