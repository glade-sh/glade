@IsTest private class GroupActivity {
    static void observe(String profile, String remove, Boolean shortened, Boolean direct) {
        String address = String.valueOf(Crypto.getRandomLong()) + '@example.invalid';
        User actor = new User(ProfileId=[SELECT Id FROM Profile WHERE Name=:profile LIMIT 1].Id,
            Username=address, Email=address, LastName='Member', Alias='member',
            TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        insert as system actor;
        Id tasks = [SELECT Id FROM PermissionSet WHERE Name='WriteTask' LIMIT 1].Id;
        Id events = [SELECT Id FROM PermissionSet WHERE Name='WriteEvent' LIMIT 1].Id;
        PermissionSetGroup g = new PermissionSetGroup(DeveloperName='WorkGroup', MasterLabel='Work Group');
        insert as system g;
        String key = String.valueOf(tasks);
        String groupKey = String.valueOf(g.Id);
        if (shortened) {
            key = key.left(15);
            groupKey = groupKey.left(15);
        }
        PermissionSetGroupComponent a = new PermissionSetGroupComponent(PermissionSetGroupId=groupKey, PermissionSetId=key);
        PermissionSetGroupComponent b = new PermissionSetGroupComponent(PermissionSetGroupId=g.Id, PermissionSetId=events);
        insert as system new List<PermissionSetGroupComponent>{a,b};
        Test.calculatePermissionSetGroup(g.Id);
        insert as system new PermissionSetAssignment(AssigneeId=actor.Id, PermissionSetGroupId=g.Id);
        if (direct) insert as system new PermissionSetAssignment(AssigneeId=actor.Id, PermissionSetId=tasks);
        if (remove != null) {
            if (remove == 'Task') delete as system a;
            else delete as system b;
            Test.calculatePermissionSetGroup(g.Id);
        }
        System.runAs(actor) {
            System.assert(false, 'Task='+Task.SObjectType.getDescribe().isCreateable()+
                ' Event='+Event.SObjectType.getDescribe().isCreateable());
        }
    }
    @IsTest static void allLive() { observe('Minimum Access - Salesforce', null, false, false); }
    @IsTest static void dropTask() { observe('Minimum Access - Salesforce', 'Task', false, false); }
    @IsTest static void dropEvent() { observe('Minimum Access - Salesforce', 'Event', false, false); }
    @IsTest static void keepDirect() { observe('Minimum Access - Salesforce', 'Task', false, true); }
    @IsTest static void shortKeys() { observe('ActivityNeither', null, true, false); }
    @IsTest static void longKeys() { observe('ActivityNeither', null, false, false); }
    @IsTest static void customDrop() { observe('ActivityNeither', 'Task', false, false); }
}
