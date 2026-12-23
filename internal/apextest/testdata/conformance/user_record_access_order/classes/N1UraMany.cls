@IsTest private class N1UraMany {
    @IsTest static void observe() {
        List<String> out = new List<String>();
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User'];
        User other = new User(ProfileId = p.Id, LastName = 'Tie', Alias = 'n1tie', Email = 'n1tie@example.invalid', Username = 'n1tie' + System.currentTimeMillis() + '@example.invalid', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8');
        System.runAs(new User(Id = UserInfo.getUserId())) { insert other; }
        List<Id> ids = N1UraH.accounts(100); List<Id> back = N1UraH.reversed(ids);
        out.add(ask('otherMany', ids, other.Id)); out.add(ask('otherManyBack', back, other.Id));
        System.assert(false, 'OBS|' + String.join(out, ' ; '));
    }
    static String ask(String label, List<Id> ids, Id who) {
        return N1UraH.report(label, ids, [SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = :who AND RecordId IN :ids]);
    }
}
