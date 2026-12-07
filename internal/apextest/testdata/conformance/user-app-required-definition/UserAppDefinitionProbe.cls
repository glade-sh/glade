@IsTest private class UserAppDefinitionProbe {
    @IsTest static void missingAppDefinition() {
        User actor = new User(Alias = 'probe', LastName = 'Test actor', ProfileId = UserInfo.getProfileId(), Email = 'probe@example.invalid',
            Username = 'app-definition-' + UserInfo.getOrganizationId() + '-' + System.now().getTime() + '@example.invalid',
            EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', TimeZoneSidKey = 'GMT');
        insert actor;
        Database.SaveResult result = Database.insert(new UserAppInfo(UserId = actor.Id, FormFactor = 'Large'), false);
        List<Object> errors = new List<Object>();
        for (Database.Error err : result.getErrors()) {
            errors.add(new Map<String, Object>{'statusCode' => String.valueOf(err.getStatusCode()), 'message' => err.getMessage(), 'fields' => err.getFields()});
        }
        System.assert(false, 'DML_OBSERVATION|' + JSON.serialize(new Map<String, Object>{'errors' => errors}));
    }
}
