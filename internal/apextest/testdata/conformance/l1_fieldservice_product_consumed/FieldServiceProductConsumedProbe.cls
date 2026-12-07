@IsTest
private class FieldServiceProductConsumedProbe {
    @IsTest static void needsProductItemOrPricebookEntry() {
        WorkOrder orderRecord = new WorkOrder(Subject='Work order');
        insert orderRecord;
        Database.SaveResult result = Database.insert(
            new ProductConsumed(WorkOrderId=orderRecord.Id, QuantityConsumed=1), false);
        if (result.isSuccess()) return;
        System.assertEquals(1, result.getErrors().size());
        Database.Error error = result.getErrors()[0];
        System.assert(false, 'DML|' + JSON.serialize(new List<String>{
            String.valueOf(error.getStatusCode()), error.getMessage(), String.join(error.getFields(), ',')
        }));
    }
}
