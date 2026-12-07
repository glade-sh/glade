@IsTest
private class ACRValidationTest {
    @IsTest static void observe() {
        Savepoint mark = Database.setSavepoint();
        Account a = new Account(Name='Primary');
        Account b = new Account(Name='Other');
        insert new List<Account>{a,b};
        Contact probe = new Contact(LastName='Validation', AccountId=a.Id);
        Database.SaveResult direct = Database.insert(probe, false);
        System.assert(direct.isSuccess());
        if (direct.isSuccess()) {
            Database.SaveResult indirect = Database.insert(new AccountContactRelation(AccountId=b.Id, ContactId=probe.Id), false);
            System.assertEquals(false, indirect.isSuccess());
            System.assertEquals(StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION, indirect.getErrors()[0].getStatusCode());
            System.assertEquals(1, [SELECT count() FROM AccountContactRelation WHERE ContactId=:probe.Id AND IsDirect=true]);
        }
        Database.rollback(mark);
    }
}
