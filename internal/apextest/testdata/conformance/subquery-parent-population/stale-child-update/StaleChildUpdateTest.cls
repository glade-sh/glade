@IsTest private class StaleChildUpdateTest {
    @IsTest static void probe() {
        Account a = new Account(Name='Source');
        Account b = new Account(Name='Destination');
        insert new List<Account>{a,b};
        Contact c = new Contact(LastName='Original', AccountId=a.Id);
        insert c;
        Account parent = [SELECT Id, (SELECT Id, LastName FROM Contacts) FROM Account WHERE Id = :a.Id WITH USER_MODE];
        Contact snapshot = parent.Contacts[0];
        Boolean projected = snapshot.getPopulatedFieldsAsMap().containsKey('AccountId');
        update new Contact(Id=c.Id, AccountId=b.Id);
        snapshot.LastName = 'Updated';
        update snapshot;
        Contact stored = [SELECT AccountId, LastName FROM Contact WHERE Id = :c.Id];
        System.assertEquals(true, projected);
        System.assertEquals(a.Id, stored.AccountId);
        System.assertEquals('Updated', stored.LastName);
    }
}
