@IsTest private class AssetContactProbe {
    @IsTest static void privateContactWithAssetAccount() {
        Account account = new Account(Name = 'Owner');
        insert account;
        Contact contact = new Contact(LastName = 'Private');
        insert contact;
        observe(Database.insert(new Asset(Name = 'Asset', AccountId = account.Id, ContactId = contact.Id), false), true);
    }

    @IsTest static void privateContactWithoutAssetAccount() {
        Account account = new Account(Name = 'Owner');
        insert account;
        Contact linked = new Contact(LastName = 'Linked', AccountId = account.Id);
        Contact privateContact = new Contact(LastName = 'Private');
        insert new List<Contact>{linked, privateContact};
        insert new Asset(Name = 'Control', ContactId = linked.Id);
        observe(Database.insert(new Asset(Name = 'Asset', ContactId = privateContact.Id), false), true);
    }

    private static void observe(Database.SaveResult result, Boolean includeFields) {
        Map<String, Object> observation = new Map<String, Object>();
        if (!result.isSuccess()) {
            Database.Error err = result.getErrors()[0];
            observation.put('statusCode', String.valueOf(err.getStatusCode()));
            observation.put('message', err.getMessage());
            if (includeFields) {
                observation.put('fields', err.getFields());
            }
        }
        System.assert(false, 'DML_OBSERVATION|' + JSON.serialize(observation));
    }
}
