@IsTest private class G3CdcV62Test {
    static void probe(Boolean batch, Boolean explicitDelivery) {
        Database.insert(new Account(Name='G3CdcRunner'), AccessLevel.SYSTEM_MODE);
        Test.enableChangeDataCapture();
        Test.startTest();
        if (batch) { Database.executeBatch(new G3CdcV62Batch(explicitDelivery), 1); }
        else { G3CdcV62Batch.emit(); Test.getEventBus().deliver(); }
        Test.stopTest();
        List<String> stages = new List<String>();
        List<Account> records = Database.query('SELECT Name, Description FROM Account WHERE Name LIKE \'G3CdcStage:%\' ORDER BY Name', AccessLevel.SYSTEM_MODE);
        for (Account a : records) { stages.add(a.Name + '=' + a.Description); }
        System.assert(false, 'OBS|' + JSON.serialize(stages));
    }
    @IsTest static void explicitBatch() { probe(true, true); }
    @IsTest static void stopTimeBatch() { probe(true, false); }
    @IsTest static void directExplicit() { probe(false, true); }
}
