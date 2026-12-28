@IsTest
private class JobIterableTest {
    @IsTest static void run() {
        insert new List<Contact>{new Contact(LastName='one'), new Contact(LastName='two')};
        Test.startTest();
        Database.executeBatch(new JobIterable(), 5);
        Test.stopTest();
        System.assert(false, 'ROWS\nran: ' + [SELECT Name FROM Account LIMIT 1].Name);
    }
}
