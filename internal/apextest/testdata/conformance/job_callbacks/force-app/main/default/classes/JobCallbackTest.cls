@IsTest
private class JobCallbackTest {
    @IsTest static void mapReads() { System.assert(false, 'ROWS\n' + JobLookup.report()); }
    @IsTest static void beforeFire() { System.assert(false, 'ROWS\n' + JobTimes.pending()); }
    @IsTest static void one() { insert new Contact(LastName='first'); run(new JobScalar()); }
    @IsTest static void several() { insert new List<Contact>{new Contact(LastName='first'), new Contact(LastName='next')}; run(new JobScalar()); }
    @IsTest static void mixed() { run(new JobTyped()); }
    static void run(Database.Batchable<SObject> work) {
        Test.startTest();
        Database.executeBatch(work, 5);
        Test.stopTest();
        List<String> out = new List<String>();
        for (Account a : [SELECT Name FROM Account ORDER BY Name]) { out.add(a.Name); }
        System.assert(false, 'ROWS\nran: ' + String.join(out, ','));
    }
}
