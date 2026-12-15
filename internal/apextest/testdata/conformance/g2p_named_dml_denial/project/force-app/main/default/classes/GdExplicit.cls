@IsTest
private class GdExplicit {
    @IsTest static void userStatement() {
        insert as user new GdRecord__c(Name='Statement', Gate__c=true);
    }
    @IsTest static void dbAtomic() {
        Database.insert(new GdRecord__c(Name='Atomic', Gate__c=true), true, AccessLevel.USER_MODE);
    }
    @IsTest static void allowedStatement() {
        GdRecord__c row = new GdRecord__c(Name='Allowed user');
        insert as user row;
        System.assertNotEquals(null, row.Id);
    }
    @IsTest static void allowedAtomic() {
        Database.SaveResult result = Database.insert(new GdRecord__c(Name='Allowed db'), true, AccessLevel.USER_MODE);
        System.assert(result.isSuccess());
    }
}
