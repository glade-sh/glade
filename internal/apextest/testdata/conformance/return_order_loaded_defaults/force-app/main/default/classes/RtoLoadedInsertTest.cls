@IsTest
private class RtoLoadedInsertTest {
    static String fieldsOf(SObject row) {
        if (row == null) return 'absent';
        Map<String, Object> populated = row.getPopulatedFieldsAsMap();
        List<String> names = new List<String>(populated.keySet());
        names.sort();
        List<String> parts = new List<String>();
        for (String name : names) {
            Object value = populated.get(name);
            parts.add(name + '=' + (value instanceof Id ? 'ID' : String.valueOf(value)));
        }
        return String.join(parts, ',');
    }
    static String failure(Exception error) {
        if (error instanceof DmlException) {
            DmlException dml = (DmlException) error;
            return dml.getDmlType(0) + '|' + dml.getDmlMessage(0) + '|' + String.join(dml.getDmlFieldNames(0), ',');
        }
        return error.getTypeName() + '|' + error.getMessage();
    }
    static String saveAll(List<SObject> rows) {
        if (rows[0] == null) return 'absent';
        try { insert rows; return 'OK ' + rows.size(); } catch (Exception error) { return failure(error); }
    }
    static String savePartial(SObject row) {
        Database.SaveResult result = Database.insert(row, false);
        if (result.isSuccess()) return 'OK';
        Database.Error error = result.getErrors()[0];
        return error.getStatusCode() + '|' + error.getMessage() + '|' + String.join(error.getFields(), ',');
    }
    static Id account() { Account a = new Account(Name = 'Rto'); insert a; return a.Id; }
    static SObject loaded(String objectName) {
        Schema.SObjectType token = Schema.getGlobalDescribe().get(objectName);
        return token == null ? null : token.newSObject(null, true);
    }
    static SObject plain(String objectName) {
        Schema.SObjectType token = Schema.getGlobalDescribe().get(objectName);
        return token == null ? null : token.newSObject();
    }
    static SObject loadedReturn(Id accountId) {
        SObject row = loaded('ReturnOrder');
        row.put('AccountId', accountId);
        return row;
    }

    @IsTest static void returnDefaults() { System.assertEquals('OwnerId=ID', fieldsOf(loaded('ReturnOrder'))); }
    @IsTest static void returnLineDefaults() { System.assertEquals('QuantityReturned=0.00', fieldsOf(loaded('ReturnOrderLineItem'))); }
    @IsTest static void productItemDefaults() { System.assertEquals('CurrencyIsoCode=USD,IsDeleted=false,IsProduct2Serialized=false,OwnerId=ID', fieldsOf(loaded('ProductItem'))); }
    @IsTest static void campaignItemDefaults() { System.assertEquals('CurrencyIsoCode=USD,IsDeleted=false,Status=New,StatusCategory=None', fieldsOf(loaded('ProductServiceCampaignItem'))); }

    @IsTest static void returnLoadedOne() {
        System.assertEquals('OK 1', saveAll(new List<SObject>{loadedReturn(account())}));
    }
    @IsTest static void returnLoadedTwo() {
        Id accountId = account();
        System.assertEquals('OK 2', saveAll(new List<SObject>{loadedReturn(accountId), loadedReturn(accountId)}));
    }
    @IsTest static void returnLoadedNullAccount() {
        SObject row = loaded('ReturnOrder');
        row.put('AccountId', null);
        System.assertEquals('OK 1', saveAll(new List<SObject>{row}));
    }
    @IsTest static void returnLoadedOmitted() {
        System.assertEquals('OK 1', saveAll(new List<SObject>{loaded('ReturnOrder')}));
    }
    @IsTest static void returnLoadedPartial() {
        System.assertEquals('OK', savePartial(loadedReturn(account())));
    }
    @IsTest static void returnLoadedTyped() {
        ReturnOrder row = (ReturnOrder) ReturnOrder.SObjectType.newSObject(null, true);
        row.AccountId = account();
        try { insert row; System.assertEquals('OK', 'OK'); } catch (DmlException error) { System.assertEquals('OK', failure(error)); }
    }
    @IsTest static void returnPlain() {
        System.assertEquals('OK 1', saveAll(new List<SObject>{new ReturnOrder(AccountId = account())}));
    }
    @IsTest static void returnLoadedRunAs() {
        SObject row = loadedReturn(account());
        String obs;
        System.runAs(new User(Id = UserInfo.getUserId())) { obs = saveAll(new List<SObject>{row}); }
        System.assertEquals('OK 1', obs);
    }
    @IsTest static void returnLoadedWithSharing() {
        System.assertEquals('OK 1', RtoWithSharingSaver.save(new List<SObject>{loadedReturn(account())}));
    }
    @IsTest static void returnLoadedWithoutSharing() {
        System.assertEquals('OK 1', RtoWithoutSharingSaver.save(new List<SObject>{loadedReturn(account())}));
    }
    @IsTest static void returnLoadedUserMode() {
        SObject row = loadedReturn(account());
        String obs;
        try { Database.insert(row, AccessLevel.USER_MODE); obs = 'OK'; } catch (Exception error) { obs = failure(error); }
        System.assertEquals('OK', obs);
    }
    @IsTest static void returnLineLoaded() {
        ReturnOrder parent = new ReturnOrder(AccountId = account());
        insert parent;
        SObject row = loaded('ReturnOrderLineItem');
        row.put('ReturnOrderId', parent.Id);
        row.put('QuantityReturned', 1);
        System.assertEquals('OK 1', saveAll(new List<SObject>{row}));
    }
    @IsTest static void productItemLoadedEmpty() {
        System.assertEquals('REQUIRED_FIELD_MISSING|Required fields are missing: [LocationId, Product2Id, QuantityOnHand]|LocationId,Product2Id,QuantityOnHand', saveAll(new List<SObject>{loaded('ProductItem')}));
    }
    @IsTest static void productItemLoadedComplete() {
        Product2 product = new Product2(Name = 'Rto');
        insert product;
        Schema.Location place = new Schema.Location(Name = 'Rto', IsInventoryLocation = true);
        insert place;
        SObject row = loaded('ProductItem');
        row.put('Product2Id', product.Id);
        row.put('LocationId', place.Id);
        row.put('QuantityOnHand', 1);
        System.assertEquals('OK 1', saveAll(new List<SObject>{row}));
    }
    @IsTest static void productItemPlain() {
        Product2 product = new Product2(Name = 'Rto');
        insert product;
        Schema.Location place = new Schema.Location(Name = 'Rto', IsInventoryLocation = true);
        insert place;
        System.assertEquals('OK 1', saveAll(new List<SObject>{new ProductItem(Product2Id = product.Id, LocationId = place.Id, QuantityOnHand = 1)}));
    }
    @IsTest static void campaignItemLoadedEmpty() {
        System.assertEquals('FIELD_INTEGRITY_EXCEPTION|Select an Asset, Serialized Product, or Product.|AssetId', saveAll(new List<SObject>{loaded('ProductServiceCampaignItem')}));
    }
    @IsTest static void campaignItemPlainEmpty() {
        System.assertEquals('FIELD_INTEGRITY_EXCEPTION|Select an Asset, Serialized Product, or Product.|AssetId', saveAll(new List<SObject>{plain('ProductServiceCampaignItem')}));
    }
}
