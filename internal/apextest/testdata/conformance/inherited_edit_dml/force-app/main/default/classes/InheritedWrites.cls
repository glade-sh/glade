@IsTest private class InheritedWrites {
    static User actor(String role) {
        String contact = String.valueOf(Crypto.getRandomLong()) + '@example.invalid';
        User u = new User(ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,
            Username=contact, Email=contact, LastName='Access', Alias='access',
            TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        if (role != null) u.UserRoleId=[SELECT Id FROM UserRole WHERE DeveloperName=:role LIMIT 1].Id;
        Database.insert(u,AccessLevel.SYSTEM_MODE);
        Id grantId=[SELECT Id FROM PermissionSet WHERE Name='RecordReader'].Id;
        Database.insert(new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=grantId),AccessLevel.SYSTEM_MODE);
        return u;
    }
    @IsTest static void writes() {
        User owner, manager, peer, outside;
        System.runAs(new User(Id=UserInfo.getUserId())) {
            owner=actor('JgLow'); manager=actor('JgTop'); peer=actor('JgLow'); outside=actor(null);
        }
        JgNO__c record = new JgNO__c(OwnerId=owner.Id, Name='private');
        Database.insert(record, AccessLevel.SYSTEM_MODE);
        List<String> results = new List<String>();
        for (User who: new List<User>{owner,manager,peer,outside}) {
            Id uid = who.Id, target = record.Id;
            String name = 'changed' + results.size();
            String outcome;
            Boolean edit;
            System.runAs(who) {
                UserRecordAccess rights = [SELECT RecordId,HasEditAccess FROM UserRecordAccess WHERE UserId=:uid AND RecordId=:target WITH SYSTEM_MODE];
                edit = rights.HasEditAccess;
                try {
                    Database.SaveResult r = Database.update(new JgNO__c(Id=target, Name=name), false, AccessLevel.USER_MODE);
                    outcome = r.isSuccess() ? 'ok' : String.valueOf(r.getErrors()[0].getStatusCode());
                } catch (Exception e) {
                    outcome = e.getTypeName();
                }
            }
            JgNO__c stored = [SELECT Name FROM JgNO__c WHERE Id=:target WITH SYSTEM_MODE];
            results.add(edit+'/'+outcome+'/'+(stored.Name == name));
        }
        System.assert(false, 'writes '+String.join(results,','));
    }
}
