@IsTest
private class FieldServiceReturnOrderProbe {

    @IsTest static void quantityMustBePositive() {
        Account customer = new Account(Name='Customer');
        insert customer;
        ReturnOrder orderRecord = new ReturnOrder(AccountId=customer.Id);
        insert orderRecord;
        Product2 product = new Product2(Name='Returned product');
        insert product;
        observe(Database.insert(new ReturnOrderLineItem(ReturnOrderId=orderRecord.Id,
            Product2Id=product.Id, QuantityReturned=0), false));
    }

    private static void observe(Database.SaveResult result) {
        if (result.isSuccess()) return;
        System.assertEquals(1, result.getErrors().size());
        Database.Error error = result.getErrors()[0];
        System.assert(false, 'DML|' + JSON.serialize(new List<String>{
            String.valueOf(error.getStatusCode()), error.getMessage(), String.join(error.getFields(), ',')
        }));
    }
}
