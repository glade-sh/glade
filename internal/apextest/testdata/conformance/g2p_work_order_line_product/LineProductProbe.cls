public class LineProductProbe {
    private static String errors(Database.SaveResult result) {
        if (result.isSuccess()) return 'SUCCESS';
        List<String> values = new List<String>();
        for (Database.Error err : result.getErrors()) {
            values.add(String.valueOf(err.getStatusCode()) + '|' + err.getMessage() + '|' + String.join(err.getFields(), ','));
        }
        return String.join(values, '\n');
    }

    private static void atomicOutcome(List<String> values, DmlException err) {
        for (Integer i = 0; i < err.getNumDml(); i++) {
            values.add(err.getDmlIndex(i) + '|' + err.getDmlStatusCode(i) + '|' + err.getDmlMessage(i) + '|' + String.join(err.getDmlFieldNames(i), ','));
        }
    }

    public static Map<String,List<String>> run(Id book) {
        Map<String,List<String>> rows = new Map<String,List<String>>();
        WorkOrder bare = new WorkOrder(Subject='Bare');
        insert bare;
        rows.put('productDirect', new List<String>{errors(Database.insert(new WorkOrderLineItem(WorkOrderId=bare.Id, Product2Id=null), false))});
        WorkOrderLineItem empty = new WorkOrderLineItem(WorkOrderId=bare.Id);
        insert empty;
        rows.put('updateNullOnEmpty', new List<String>{errors(Database.update(new WorkOrderLineItem(Id=empty.Id, Product2Id=null, Subject='Empty edit'), false))});
        WorkOrderLineItem saved = [SELECT Product2Id, Subject FROM WorkOrderLineItem WHERE Id=:empty.Id];
        rows.get('updateNullOnEmpty').add(String.valueOf(saved.Product2Id == null));
        rows.get('updateNullOnEmpty').add(String.valueOf(saved.Subject == 'Empty edit'));

        Product2 product = new Product2(Name='Probe product', IsActive=true);
        insert product;
        PricebookEntry entry = new PricebookEntry(Pricebook2Id=book, Product2Id=product.Id, UnitPrice=1, IsActive=true);
        insert entry;
        WorkOrder priced = new WorkOrder(Subject='Priced', Pricebook2Id=book);
        insert priced;
        WorkOrderLineItem line = new WorkOrderLineItem(WorkOrderId=priced.Id, PricebookEntryId=entry.Id, Quantity=1, UnitPrice=1);
        insert line;
        rows.put('updateNullOnDerived', new List<String>{errors(Database.update(new WorkOrderLineItem(Id=line.Id, Product2Id=null, Subject='Derived edit'), false))});
        saved = [SELECT Product2Id, Subject, PricebookEntryId FROM WorkOrderLineItem WHERE Id=:line.Id];
        rows.get('updateNullOnDerived').add(String.valueOf(saved.Product2Id == product.Id));
        rows.get('updateNullOnDerived').add(String.valueOf(saved.PricebookEntryId == entry.Id));
        rows.get('updateNullOnDerived').add(String.valueOf(saved.Subject == 'Derived edit'));

        WorkOrder batch = new WorkOrder(Subject='Batch');
        insert batch;
        List<WorkOrderLineItem> lines = new List<WorkOrderLineItem>{
            new WorkOrderLineItem(WorkOrderId=batch.Id, Subject='First'),
            new WorkOrderLineItem(WorkOrderId=batch.Id, Subject='Null', Product2Id=null),
            new WorkOrderLineItem(WorkOrderId=batch.Id, Subject='Real', Product2Id=product.Id),
            new WorkOrderLineItem(WorkOrderId=batch.Id, Subject='Last')
        };
        List<String> values = new List<String>();
        try { insert lines; values.add('SUCCESS'); } catch (DmlException err) { atomicOutcome(values, err); }
        values.add('saved=' + [SELECT COUNT() FROM WorkOrderLineItem WHERE WorkOrderId=:batch.Id]);
        rows.put('insertMixedAtomic', values);
        values = new List<String>();
        for (Database.SaveResult result : Database.insert(lines, false)) values.add(errors(result));
        values.add('saved=' + [SELECT COUNT() FROM WorkOrderLineItem WHERE WorkOrderId=:batch.Id]);
        rows.put('insertMixedPartial', values);

        List<WorkOrderLineItem> seeds = new List<WorkOrderLineItem>();
        for (Integer i=0; i<4; i++) seeds.add(new WorkOrderLineItem(WorkOrderId=bare.Id));
        insert seeds;
        lines = new List<WorkOrderLineItem>{
            new WorkOrderLineItem(Id=seeds[0].Id, Subject='Batch edit'),
            new WorkOrderLineItem(Id=seeds[1].Id, Subject='Batch edit', Product2Id=null),
            new WorkOrderLineItem(Id=seeds[2].Id, Subject='Batch edit', Product2Id=product.Id),
            new WorkOrderLineItem(Id=seeds[3].Id, Subject='Batch edit')
        };
        values = new List<String>();
        try { update lines; values.add('SUCCESS'); } catch (DmlException err) { atomicOutcome(values, err); }
        values.add('saved=' + [SELECT COUNT() FROM WorkOrderLineItem WHERE WorkOrderId=:bare.Id AND Subject='Batch edit']);
        rows.put('updateMixedAtomic', values);
        values = new List<String>();
        for (Database.SaveResult result : Database.update(lines, false)) values.add(errors(result));
        values.add('saved=' + [SELECT COUNT() FROM WorkOrderLineItem WHERE WorkOrderId=:bare.Id AND Subject='Batch edit']);
        rows.put('updateMixedPartial', values);
lines = new List<WorkOrderLineItem>{
            new WorkOrderLineItem(Id=empty.Id, Subject='Control edit', Product2Id=null),
            new WorkOrderLineItem(Id=line.Id, Subject='Control edit', Product2Id=product.Id),
            new WorkOrderLineItem(Id=seeds[0].Id, Subject='Control edit')
        };
        values = new List<String>();
        for (Database.SaveResult result : Database.update(lines, false)) values.add(errors(result));
        values.add('saved=' + [SELECT COUNT() FROM WorkOrderLineItem WHERE Subject='Control edit']);
        rows.put('updateUnchangedBatch', values);

        lines = new List<WorkOrderLineItem>{
            new WorkOrderLineItem(Id=empty.Id, Subject='Clear edit'),
            new WorkOrderLineItem(Id=line.Id, Subject='Clear edit', Product2Id=null),
            new WorkOrderLineItem(Id=seeds[0].Id, Subject='Clear edit')
        };
        values = new List<String>();
        for (Database.SaveResult result : Database.update(lines, false)) values.add(errors(result));
        values.add('saved=' + [SELECT COUNT() FROM WorkOrderLineItem WHERE Subject='Clear edit']);
        rows.put('updateClearDerivedBatch', values);
        return rows;
    }
}
