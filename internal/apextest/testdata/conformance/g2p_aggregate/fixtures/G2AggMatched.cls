@IsTest private class G2AggMatched{{api}} {
    @TestSetup static void seed() {
        Account parent = new Account(Name='G2 Matched');
        insert parent;
        insert new Contact(LastName='Owned child', AccountId=parent.Id);
        insert new Opportunity(Name='Owned child', StageName='Prospecting', CloseDate=Date.today(), AccountId=parent.Id);
        List<Account> rows = [SELECT Id, (SELECT Id FROM Contacts), (SELECT Id FROM Opportunities) FROM Account WHERE Id = :parent.Id];
        System.assertEquals(1, rows.size());
        System.assertEquals(1, rows[0].Contacts.size());
        System.assertEquals(1, rows[0].Opportunities.size());
    }
    @IsTest static void first() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
    @IsTest static void second() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
}
