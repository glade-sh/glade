@IsTest private class ConsentLookupProbe {
    @IsTest static void missingFormText() {
        Account giver = new Account(Name = 'Consent giver');
        insert giver;
        AuthorizationForm form = new AuthorizationForm(Name = 'Authorization form');
        insert form;
        AuthorizationFormText text = new AuthorizationFormText(Name = 'Form text', AuthorizationFormId = form.Id);
        insert text;
        Database.SaveResult result = Database.insert(new AuthorizationFormConsent(Name = 'Missing text', ConsentGiverId = giver.Id), false);
        insert new AuthorizationFormConsent(Name = 'Consent', ConsentGiverId = giver.Id, AuthorizationFormTextId = text.Id);
        observe(result, true);
    }

    @IsTest static void clearedFormText() {
        Account giver = new Account(Name = 'Consent giver');
        insert giver;
        AuthorizationForm form = new AuthorizationForm(Name = 'Authorization form');
        insert form;
        AuthorizationFormText text = new AuthorizationFormText(Name = 'Form text', AuthorizationFormId = form.Id);
        insert text;
        AuthorizationFormConsent consent = new AuthorizationFormConsent(Name = 'Consent', ConsentGiverId = giver.Id, AuthorizationFormTextId = text.Id);
        insert consent;
        observe(Database.update(new AuthorizationFormConsent(Id = consent.Id, AuthorizationFormTextId = null), false), false);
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
