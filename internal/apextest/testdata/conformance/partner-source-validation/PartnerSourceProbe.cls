@IsTest private class PartnerSourceProbe {
    @IsTest static void missingPartnerSource() {
        List<Account> accounts = new List<Account>{new Account(Name = 'From'), new Account(Name = 'To')};
        insert accounts;
        insert new Partner(AccountFromId = accounts[0].Id, AccountToId = accounts[1].Id);
        observe(Database.insert(new Partner(AccountToId = accounts[1].Id), false));
    }

    @IsTest static void multipleAccountPartnerSources() {
        List<Account> accounts = new List<Account>{new Account(Name = 'From'), new Account(Name = 'To')};
        insert accounts;
        Opportunity opportunity = new Opportunity(Name = 'Sale', StageName = 'Prospecting', CloseDate = Date.today(), AccountId = accounts[0].Id);
        insert opportunity;
        observe(Database.insert(new AccountPartner(AccountFromId = accounts[0].Id, AccountToId = accounts[1].Id, OpportunityId = opportunity.Id), false));
    }

    private static void observe(Database.SaveResult result) {
        Map<String, Object> observation = new Map<String, Object>();
        if (!result.isSuccess()) {
            Database.Error err = result.getErrors()[0];
            observation.put('statusCode', String.valueOf(err.getStatusCode()));
            observation.put('message', err.getMessage());
            observation.put('fields', err.getFields());
        }
        System.assert(false, 'DML_OBSERVATION|' + JSON.serialize(observation));
    }
}
