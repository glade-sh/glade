@IsTest private class N1UraRank {
    @IsTest static void observe() {
        List<String> out = new List<String>();
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User'];
        User other = new User(ProfileId = p.Id, LastName = 'Rank', Alias = 'n1rank', Email = 'n1rank@example.invalid', Username = 'n1rank' + System.currentTimeMillis() + '@example.invalid', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8');
        System.runAs(new User(Id = UserInfo.getUserId())) {
            insert other;
            insert new PermissionSetAssignment(AssigneeId = other.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'N1P'].Id);
        }
        List<P__c> mine = new List<P__c>{new P__c(Name = 'none'), new P__c(Name = 'read'), new P__c(Name = 'edit'), new P__c(Name = 'owned', OwnerId = other.Id)};
        insert mine;
        J__c child = new J__c(Name = 'child', P__c = mine[3].Id); insert child;
        insert new List<P__Share>{new P__Share(ParentId = mine[1].Id, UserOrGroupId = other.Id, AccessLevel = 'Read'), new P__Share(ParentId = mine[2].Id, UserOrGroupId = other.Id, AccessLevel = 'Edit')};
        Account parent = new Account(Name = 'Rank'); insert parent;
        Contract deal = new Contract(AccountId = parent.Id, OwnerId = other.Id); insert deal;
        List<Id> ids = new List<Id>{mine[3].Id, mine[0].Id, child.Id, mine[2].Id, deal.Id, mine[1].Id};
        List<String> tails = new List<String>();
        tails.add(''); tails.add(' ORDER BY MaxAccessLevel'); tails.add(' ORDER BY MaxAccessLevel DESC'); tails.add(' ORDER BY MaxAccessLevel OFFSET 0'); tails.add(' ORDER BY HasEditAccess'); tails.add(' ORDER BY HasEditAccess DESC, MaxAccessLevel');
        for (String tail : tails) out.add('admin' + ask(tail, ids, other.Id));
        System.runAs(other) { for (String tail : tails) out.add('self' + ask(tail, ids, other.Id)); }
        System.assert(false, 'OBS|' + String.join(out, ' ; '));
    }
    static String ask(String tail, List<Id> ids, Id who) {
        String label = tail.replace(' ', '_').replace(',', '+');
        try {
            List<UserRecordAccess> rows = Database.query('SELECT RecordId, HasReadAccess, HasEditAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :who AND RecordId IN :ids' + tail);
            List<String> levels = new List<String>();
            for (UserRecordAccess row : rows) levels.add(row.MaxAccessLevel);
            return N1UraH.report(label, ids, rows) + ' levels=' + String.join(levels, ',');
        } catch (Exception e) { return label + '_' + e.getMessage().replace(';', ',').replace(' ', '_') + ' in= out='; }
    }
}
