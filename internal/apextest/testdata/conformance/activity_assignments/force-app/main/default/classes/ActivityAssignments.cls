@IsTest private class ActivityAssignments {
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
    static void check(String permission, String state) {
        String profile = 'Minimum Access - Salesforce';
        String contact = String.valueOf(Crypto.getRandomLong()) + '@example.invalid';
        User actor = new User(ProfileId=[SELECT Id FROM Profile WHERE Name=:profile LIMIT 1].Id,
            Username=contact, Email=contact, LastName='Activity', Alias='activity',
            TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        Database.insert(actor, AccessLevel.SYSTEM_MODE);
        Id grantId = [SELECT Id FROM PermissionSet WHERE Name=:permission LIMIT 1].Id;
        PermissionSetAssignment assignment = new PermissionSetAssignment(AssigneeId=actor.Id, PermissionSetId=grantId);
        if (state == 'past') assignment.put('ExpirationDate', System.now().addDays(-2));
        if (state == 'future') assignment.put('ExpirationDate', System.now().addDays(2));
        Database.insert(assignment, AccessLevel.SYSTEM_MODE);
        if (state == 'revoked') {
            assignment.put('IsRevoked', true);
            Database.update(assignment, AccessLevel.SYSTEM_MODE);
        }
        System.runAs(actor) {
            Datetime startAt = System.now().addDays(1);
            String tasks = probe(new Task(Subject='Call'));
            String events = probe(new Event(Subject='Meet', StartDateTime=startAt, EndDateTime=startAt.addHours(1)));
            System.assert(false, 'Task='+tasks+' Event='+events);
        }
    }
    @IsTest static void futureTask() { check('WriteTask', 'future'); }
    @IsTest static void pastTask() { check('WriteTask', 'past'); }
    @IsTest static void revokedTask() { check('WriteTask', 'revoked'); }
    @IsTest static void futureEvent() { check('WriteEvent', 'future'); }
    @IsTest static void pastEvent() { check('WriteEvent', 'past'); }
    @IsTest static void revokedEvent() { check('WriteEvent', 'revoked'); }
}
