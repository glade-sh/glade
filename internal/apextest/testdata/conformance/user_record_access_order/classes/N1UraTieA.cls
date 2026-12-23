@IsTest private class N1UraTieA {
    @IsTest static void observe() {
        List<String> out = new List<String>();
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User'];
        User other = new User(ProfileId = p.Id, LastName = 'Tie', Alias = 'n1tie', Email = 'n1tie@example.invalid', Username = 'n1tie' + System.currentTimeMillis() + '@example.invalid', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8');
        System.runAs(new User(Id = UserInfo.getUserId())) {
            insert other;
            insert new PermissionSetAssignment(AssigneeId = other.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'N1P'].Id);
        }
        List<Id> a = N1UraH.accounts(8); List<Id> c = N1UraH.contacts(8);
        List<P__c> made = new List<P__c>();
        for (Integer i = 0; i < 8; i++) made.add(new P__c(Name = 'P' + i));
        insert made;
        List<Id> p8 = new List<Id>(); for (P__c row : made) p8.add(row.Id);
        List<Id> mixed = new List<Id>();
        for (Integer i = 0; i < 8; i++) { mixed.add(p8.get(i)); mixed.add(c.get(i)); mixed.add(a.get(i)); }
        List<Id> grouped = new List<Id>(p8); grouped.addAll(c); grouped.addAll(a);
        List<Id> back = N1UraH.reversed(mixed);
        Id me = UserInfo.getUserId();
        out.add(ask('selfMixed', mixed, me)); out.add(ask('otherMixed', mixed, other.Id));
        out.add(ask('selfGrouped', grouped, me)); out.add(ask('otherGrouped', grouped, other.Id));
        out.add(ask('selfBack', back, me)); out.add(ask('otherBack', back, other.Id));
        System.runAs(other) { out.add(ask('runAsMixed', mixed, other.Id)); out.add(ask('runAsBack', back, other.Id)); }
        System.assert(false, 'OBS|' + String.join(out, ' ; '));
    }
    static String ask(String label, List<Id> ids, Id who) {
        return N1UraH.report(label, ids, [SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = :who AND RecordId IN :ids]);
    }
}
