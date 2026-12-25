@IsTest
private class BatPlainSObjectFirstT {
    @IsTest static void run() {
        insert new List<Account>{ new Account(Name = 'one'), new Account(Name = 'two') };
        insert new Contact(LastName = 'three');
        String came = 'ended';
        Test.startTest();
        try { Database.executeBatch(new BatPlainSObjectFirst(), 10); Test.stopTest(); } catch (Exception e) { came = e.getTypeName() + ' ' + e.getMessage(); }
        System.assert(false, 'ROWS\nBatPlainSObjectFirst: ' + BatRun.told() + '; ' + came);
    }
}
