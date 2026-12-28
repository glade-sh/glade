@IsTest private class ActivityExpiry {
    static String bit(Boolean value) { return value ? '1' : '0'; }
    static String probe(SObject record) {
        Schema.DescribeSObjectResult d = record.getSObjectType().getDescribe();
        String flags = bit(d.isAccessible()) + bit(d.isCreateable()) + bit(d.isUpdateable()) + bit(d.isDeletable());
        try {
            Database.SaveResult result = Database.insert(record, false, AccessLevel.USER_MODE);
            if (!result.isSuccess()) return flags + '/' + result.getErrors()[0].getStatusCode();
            record.put('Subject','Changed');
            Database.update(record, AccessLevel.USER_MODE);
            Database.delete(record, AccessLevel.USER_MODE);
            return flags + '/ok';
        } catch (Exception e) {
            return flags + '/' + e.getTypeName();
        }
    }
    static void assign(User actor, String permission, Integer days) {
        PermissionSetAssignment assignment = new PermissionSetAssignment(AssigneeId=actor.Id);
        if (permission == 'ActivityEditors') {
            assignment.PermissionSetGroupId = [SELECT Id FROM PermissionSetGroup WHERE DeveloperName=:permission LIMIT 1].Id;
        } else {
            assignment.PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name=:permission LIMIT 1].Id;
        }
        if (days != null) assignment.put('ExpirationDate', System.now().addDays(days));
        Database.insert(assignment, AccessLevel.SYSTEM_MODE);
    }
    static void check(String permission, Integer days, Boolean mixed) {
        String profile = 'Minimum Access - Salesforce';
        String contact = String.valueOf(Crypto.getRandomLong()) + '@example.invalid';
        User actor = new User(ProfileId=[SELECT Id FROM Profile WHERE Name=:profile LIMIT 1].Id,
            Username=contact, Email=contact, LastName='Activity', Alias='activity',
            TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        Database.insert(actor, AccessLevel.SYSTEM_MODE);
        try {
            if (permission != null) assign(actor, permission, days);
            if (mixed) assign(actor, 'WriteEvent', 2);
        } catch (Exception error) {
            System.assert(false, 'setup=' + error.getTypeName() + '/' + error.getMessage());
        }
        System.runAs(actor) {
            Datetime startAt = System.now().addDays(1);
            String tasks = probe(new Task(Subject='Call'));
            String events = probe(new Event(Subject='Meet', StartDateTime=startAt, EndDateTime=startAt.addHours(1)));
            System.assert(false, 'Task='+tasks+' Event='+events);
        }
    }
    @IsTest static void baseline() { check(null, null, false); }
    @IsTest static void noExpiry() { check('WriteTask', null, false); }
    @IsTest static void pastTask() { check('WriteTask', -2, false); }
    @IsTest static void pastEvent() { check('WriteEvent', -2, false); }
    @IsTest static void futureTask() { check('WriteTask', 2, false); }
    @IsTest static void futureEvent() { check('WriteEvent', 2, false); }
    @IsTest static void mixed() { check('WriteTask', -2, true); }
    @IsTest static void pastGroup() { check('ActivityEditors', -2, false); }
    @IsTest static void futureGroup() { check('ActivityEditors', 2, false); }
}
