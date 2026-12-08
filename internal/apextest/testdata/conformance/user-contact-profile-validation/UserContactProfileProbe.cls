@IsTest private class UserContactProfileProbe {
    @IsTest static void contactOnInternalUser() {
        Account account = new Account(Name = 'Contact account');
        insert account;
        Contact contact = new Contact(LastName = 'Available', AccountId = account.Id);
        insert contact;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            insert makeUser('control', null);
            observe(Database.insert(makeUser('rejected', contact.Id), false), true);
        }
    }

    private static User makeUser(String tag, Id contactId) {
        return new User(
            Alias = 'probe', LastName = 'Probe', ProfileId = UserInfo.getProfileId(),
            Email = 'probe@example.invalid', Username = 'native-contact-' + tag + '-' + UserInfo.getOrganizationId() + '-' + System.now().getTime() + '@example.invalid',
            EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', TimeZoneSidKey = 'GMT', ContactId = contactId
        );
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
