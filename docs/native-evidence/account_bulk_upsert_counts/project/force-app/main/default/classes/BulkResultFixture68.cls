@IsTest
private class BulkResultFixture68 {
    @TestSetup
    static void seedSharedRows() {
        insert new Account[]{
            new Account(Name='Before', ProbeExternalId__c='seed'),
            new Account(Name='Before', ProbeExternalId__c='existing-seed'),
            new Account(Name='Before', ProbeExternalId__c='existing-fresh')
        };
    }

    private static void checkBatch(String prefix, Boolean firstExists, Boolean secondExists, Boolean wrapped) {
        String first = prefix + 'seed';
        String second = prefix + 'fresh';
        Set<String> keys = new Set<String>{ first, second };
        Set<String> found = new Set<String>();
        for (Account a : [SELECT ProbeExternalId__c, Name FROM Account WHERE ProbeExternalId__c IN :keys]) {
            found.add(a.ProbeExternalId__c);
            System.assertEquals('Before', a.Name);
        }
        System.assertEquals(firstExists, found.contains(first));
        System.assertEquals(secondExists, found.contains(second));

        Account[] requests = new Account[]{
            new Account(Name='Updated', ProbeExternalId__c=first),
            new Account(Name='New', ProbeExternalId__c=second)
        };
        Database.UpsertResult[] outcomes;
        if (wrapped) {
            BulkResultProbe68 service = new BulkResultProbe68();
            service.save(requests);
            outcomes = service.outcomes;
            System.assertEquals(2, service.succeeded, 'service successes');
            System.assertEquals(0, service.failed, 'service failures');
            System.assertEquals(2 - found.size(), service.created, 'service creates');
            System.assertEquals(found.size(), service.updated, 'service updates');
        } else {
            outcomes = Database.upsert(requests, Account.ProbeExternalId__c, false);
        }
        System.assertEquals(2, outcomes.size());
        System.assertEquals(true, outcomes[0].isSuccess());
        System.assertEquals(true, outcomes[1].isSuccess());
        System.assertEquals(!firstExists, outcomes[0].isCreated());
        System.assertEquals(!secondExists, outcomes[1].isCreated());

        Account[] stored = [SELECT ProbeExternalId__c, Name FROM Account WHERE ProbeExternalId__c IN :keys ORDER BY ProbeExternalId__c];
        System.assertEquals(2, stored.size());
        System.assertEquals(second, stored[0].ProbeExternalId__c);
        System.assertEquals('New', stored[0].Name);
        System.assertEquals(first, stored[1].ProbeExternalId__c);
        System.assertEquals('Updated', stored[1].Name);
    }

    @IsTest static void directMixed() { checkBatch('', true, false, false); }
    @IsTest static void directExisting() { checkBatch('existing-', true, true, false); }
    @IsTest static void directNew() { checkBatch('new-', false, false, false); }
    @IsTest static void wrapperMixed() { checkBatch('', true, false, true); }
    @IsTest static void wrapperExisting() { checkBatch('existing-', true, true, true); }
    @IsTest static void wrapperNew() { checkBatch('new-', false, false, true); }
}
