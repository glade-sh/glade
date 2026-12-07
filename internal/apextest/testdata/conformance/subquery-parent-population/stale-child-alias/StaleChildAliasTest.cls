@IsTest private class StaleChildAliasTest {
    @IsTest static void probe() {
        Account source = new Account(Name='Source');
        Account destination = new Account(Name='Destination');
        insert new List<Account>{source, destination};
        Contact original = new Contact(LastName='Original', LeadSource='Web', AccountId=source.Id);
        insert original;
        Account parent = [SELECT Id, (SELECT Id, toLabel(LeadSource) accountid FROM Contacts)
                          FROM Account WHERE Id = :source.Id WITH USER_MODE];
        Contact stale = parent.Contacts[0];
        System.assertEquals('Web', stale.get('accountid'));
        System.assertEquals('Web', stale.get('AccountId'));
        update new Contact(Id=original.Id, AccountId=destination.Id);
        stale.LastName = 'Updated';
        for (Integer attempt = 0; attempt < 2; attempt++) {
            try {
                update stale;
                System.assert(false, 'Expected the casing-variant alias to be rejected');
            } catch (DmlException e) {
                System.assertEquals('INVALID_FIELD_FOR_INSERT_UPDATE', String.valueOf(e.getDmlStatusCode(0)));
                System.assertEquals(new List<String>{'accountid'}, e.getDmlFieldNames(0));
                System.assert(e.getMessage().contains('Contact: bad field names on insert/update call: accountid'));
            }
            stale.AccountId = source.Id;
        }
        Contact stored = [SELECT AccountId, LastName FROM Contact WHERE Id = :original.Id];
        System.assertEquals(destination.Id, stored.AccountId);
        System.assertEquals('Original', stored.LastName);
    }
}
