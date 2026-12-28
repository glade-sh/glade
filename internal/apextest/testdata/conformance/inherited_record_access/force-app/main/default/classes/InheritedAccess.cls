@IsTest private class InheritedAccess {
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
    static String bit(Boolean v) { return v ? '1' : '0'; }
    static String flags(Id uid, List<Id> ids) {
        Map<Id,String> byId=new Map<Id,String>();
        for (UserRecordAccess a : [SELECT RecordId,HasReadAccess,HasEditAccess,HasDeleteAccess,HasTransferAccess,HasAllAccess,MaxAccessLevel FROM UserRecordAccess WHERE UserId=:uid AND RecordId IN :ids WITH SYSTEM_MODE]) {
            byId.put(a.RecordId,bit(a.HasReadAccess)+bit(a.HasEditAccess)+bit(a.HasDeleteAccess)+bit(a.HasTransferAccess)+bit(a.HasAllAccess)+'/'+a.MaxAccessLevel);
        }
        List<String> out=new List<String>();
        for (Id key:ids) out.add(byId.containsKey(key) ? byId.get(key) : 'absent');
        return String.join(out,',');
    }
    @IsTest static void levels() {
        User owner, manager, member, outside;
        Id sourceGroup=[SELECT Id FROM Group WHERE DeveloperName='JgSrc'].Id;
        Id targetGroup=[SELECT Id FROM Group WHERE DeveloperName='JgTgt'].Id;
        System.runAs(new User(Id=UserInfo.getUserId())) {
            owner=actor('JgLow'); manager=actor('JgTop'); member=actor(null); outside=actor(null);
            Database.insert(new List<GroupMember>{new GroupMember(GroupId=sourceGroup,UserOrGroupId=owner.Id),new GroupMember(GroupId=targetGroup,UserOrGroupId=member.Id)},AccessLevel.SYSTEM_MODE);
        }
        JgNO__c own=new JgNO__c(OwnerId=owner.Id,Name='private');
        JgNO__c shared=new JgNO__c(OwnerId=owner.Id,Name='shared');
        JgGG__c readable=new JgGG__c(OwnerId=owner.Id,Name='read');
        JgGE__c editable=new JgGE__c(OwnerId=owner.Id,Name='edit');
        Database.insert(new List<SObject>{own,shared,readable,editable},AccessLevel.SYSTEM_MODE);
        Database.insert(new JgNO__Share(ParentId=shared.Id,UserOrGroupId=targetGroup,AccessLevel='Read'),AccessLevel.SYSTEM_MODE);
        List<Id> ids=new List<Id>{own.Id,shared.Id,readable.Id,editable.Id};
        List<String> out=new List<String>();
        for (User who:new List<User>{owner,manager,member,outside}) {
            String remote=flags(who.Id,ids);
            System.runAs(who) { out.add(remote+' self '+flags(who.Id,ids)); }
        }
        System.assert(false,'levels '+String.join(out,' | '));
    }
}
