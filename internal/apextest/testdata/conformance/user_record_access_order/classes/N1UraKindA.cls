@IsTest private class N1UraKindA {
    @IsTest static void observe() {
        List<String> out = new List<String>();
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User'];
        User other = new User(ProfileId = p.Id, LastName = 'Tie', Alias = 'n1tie', Email = 'n1tie@example.invalid', Username = 'n1tie' + System.currentTimeMillis() + '@example.invalid', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8');
        System.runAs(new User(Id = UserInfo.getUserId())) { insert other; }
        Integer n = 6;
        Account parent = new Account(Name = 'Tie'); insert parent;
        List<SObject> made = new List<SObject>();
        List<Lead> l = new List<Lead>(); List<Opportunity> o = new List<Opportunity>(); List<Case> k = new List<Case>(); List<Contract> d = new List<Contract>(); List<Campaign> g = new List<Campaign>();
        for (Integer i = 0; i < n; i++) {
            l.add(new Lead(LastName = 'L' + i, Company = 'C')); o.add(new Opportunity(Name = 'O' + i, StageName = 'Prospecting', CloseDate = Date.today()));
            k.add(new Case(Subject = 'K' + i)); d.add(new Contract(AccountId = parent.Id)); g.add(new Campaign(Name = 'G' + i));
        }
        insert l; insert o; insert k; insert d; insert g;
        // Requested in the order Campaign, Lead, Contract, Opportunity, Case.
        List<Id> ids = new List<Id>();
        for (Integer i = 0; i < n; i++) { ids.add(g.get(i).Id); ids.add(l.get(i).Id); ids.add(d.get(i).Id); ids.add(o.get(i).Id); ids.add(k.get(i).Id); }
        List<Id> back = N1UraH.reversed(ids);
        out.add(ask('otherKinds', ids, other.Id)); out.add(ask('otherKindsBack', back, other.Id)); out.add(ask('selfKinds', ids, UserInfo.getUserId()));
        System.assert(false, 'OBS|' + String.join(out, ' ; '));
    }
    static String ask(String label, List<Id> ids, Id who) {
        return N1UraH.report(label, ids, [SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = :who AND RecordId IN :ids]);
    }
}
