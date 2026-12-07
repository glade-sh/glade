@IsTest private class OrderAccountProbe {
    @IsTest static void omittedAccount() {
        Account account = new Account(Name = 'Order customer');
        insert account;
        Database.SaveResult missing = Database.insert(new Order(EffectiveDate = Date.today(), Status = 'Draft'), false);
        Database.SaveResult control = Database.insert(new Order(AccountId = account.Id, EffectiveDate = Date.today(), Status = 'Draft'), false);
        System.assert(control.isSuccess(), 'populated account control');
        observe(missing, true);
    }

    @IsTest static void clearedAccount() {
        Account account = new Account(Name = 'Order customer');
        insert account;
        Order draft = new Order(AccountId = account.Id, EffectiveDate = Date.today(), Status = 'Draft');
        insert draft;
        Database.SaveResult result = Database.update(new Order(Id = draft.Id, AccountId = null), false);
        if (!result.isSuccess()) {
            System.assertEquals(account.Id, [SELECT AccountId FROM Order WHERE Id = :draft.Id].AccountId);
        }
        observe(result, false);
    }

    @IsTest static void defaultInsertWithLoadedDefaults() {
        observeLoadedDefaults(false);
    }

    @IsTest static void systemInsertWithLoadedDefaults() {
        observeLoadedDefaults(true);
    }

    private static void observeLoadedDefaults(Boolean systemMode) {
        List<Account> accounts = new List<Account>{new Account(Name = 'First'), new Account(Name = 'Second')};
        insert accounts;
        List<SObject> orders = new List<SObject>();
        for (Integer i = 0; i < 3; i++) {
            SObject draft = Order.SObjectType.newSObject(null, true);
            System.assertEquals(0, draft.get('TotalAmount'), 'loaded amount');
            draft.put('EffectiveDate', Date.today());
            draft.put('Status', 'Draft');
            draft.put('AccountId', i == 0 ? null : accounts[i - 1].Id);
            orders.add(draft);
        }
        Map<String, Object> observation = new Map<String, Object>();
        try {
            if (systemMode) {
                insert as system orders;
            } else {
                insert orders;
            }
        } catch (DmlException err) {
            observation.put('message', err.getMessage());
            observation.put('statusCode', String.valueOf(err.getDmlType(0)));
            observation.put('fields', err.getDmlFieldNames(0));
        }
        System.assert(false, 'DML_OBSERVATION|' + JSON.serialize(observation));
    }

    private static void observe(Database.SaveResult result, Boolean captureFields) {
        Map<String, Object> observation = new Map<String, Object>();
        if (!result.isSuccess()) {
            Database.Error err = result.getErrors()[0];
            observation.put('statusCode', String.valueOf(err.getStatusCode()));
            observation.put('message', err.getMessage());
            if (captureFields) {
                observation.put('fields', err.getFields());
            }
        }
        System.assert(false, 'DML_OBSERVATION|' + JSON.serialize(observation));
    }
}
