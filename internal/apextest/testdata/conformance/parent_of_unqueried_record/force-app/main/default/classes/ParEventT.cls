@IsTest
private class ParEventT {
    @IsTest
    static void event() {
        Account up = new Account(Name = 'up');
        insert up;
        Contact c = new Contact(LastName = 'one', AccountId = up.Id);
        insert c;
        Test.startTest();
        Database.SaveResult r = EventBus.publish(new ParEvent__e(Text__c = c.Id));
        Test.getEventBus().deliver();
        Test.stopTest();
        System.assert(false, 'ROWS\npublished: ' + r.isSuccess() + '\n' + String.join(ParSeen.rows, '\n'));
    }
}
