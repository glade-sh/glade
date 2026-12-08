@IsTest private class ProvisioningInputProbe {
    @IsTest static void missingExternalId() {
        observe(Database.insert(new UserProvAccount(LinkState = 'Linked', Status = 'Active'), false), true);
    }

    @IsTest static void missingSalesforceUser() {
        observe(Database.insert(new UserProvAccount(LinkState = 'Linked', Status = 'Active', ExternalUserId = 'external'), false), true);
    }

    @IsTest static void missingStagingExternalId() {
        insert new UserProvAccountStaging(LinkState = 'Linked', Status = 'Active', ExternalUserId = 'control');
        observe(Database.insert(new UserProvAccountStaging(LinkState = 'Linked', Status = 'Active'), false), true);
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
