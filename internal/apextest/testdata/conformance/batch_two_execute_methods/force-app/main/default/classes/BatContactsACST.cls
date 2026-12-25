@IsTest
private class BatContactsACST {
    @IsTest static void run() {
        insert new List<Account>{ new Account(Name = 'one'), new Account(Name = 'two') };
        insert new Contact(LastName = 'three');
        String came = 'ended';
        Test.startTest();
        try { Database.executeBatch(new BatContactsACS(), 10); Test.stopTest(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); }
        System.assert(false, 'ROWS\nBatContactsACS: ' + BatRun.told() + '; ' + came);
    }
}
