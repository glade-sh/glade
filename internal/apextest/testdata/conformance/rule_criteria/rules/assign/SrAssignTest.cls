@IsTest private class SrAssignTest {
    @IsTest static void go() {
        List<String> o = new List<String>(); Database.DMLOptions d = new Database.DMLOptions(); d.assignmentRuleHeader.useDefaultRule = true; List<Case> l = new List<Case>(); List<String> t = new List<String>(); String k = '__KIND__';
        if (k == 'subject') for (String s : new List<String>{ 'ab', 'CD', 'ab,cd', 'xabx', 'cdx', 'other', null }) { l.add(new Case(Subject = s)); t.add(s); }
        if (k == 'pick') for (String s : new List<String>{ 'va', 'vb', 'vold', null }) { l.add(new Case(Subject = 's', SrPick__c = s)); t.add(s); }
        if (k == 'box') for (Boolean b : new List<Boolean>{ true, false }) { l.add(new Case(Subject = 's', IsEscalated = b)); t.add(String.valueOf(b)); }
        if (k == 'parent') { for (Integer n : new List<Integer>{ 4, 5, null }) { Account a = new Account(Name = n == 4 ? 'other' : 'Acme', NumberOfEmployees = n); insert a; Contact c = new Contact(LastName = a.Name, AccountId = a.Id); insert c; l.add(new Case(Subject = 's', AccountId = a.Id, ContactId = c.Id)); t.add(a.Name + ' ' + n); } l.add(new Case(Subject = 's')); t.add('no parent'); }
        if (k == 'one') { l.add(new Case(Subject = 's')); t.add('any'); }
        for (Integer i = 0; i < l.size(); i++) { l[i].setOptions(d); insert l[i]; o.add(t[i] + ': ' + ([SELECT OwnerId FROM Case WHERE Id = :l[i].Id].OwnerId.getSobjectType() == Group.SObjectType ? 'FIRED' : 'no')); } System.assert(false, 'OBS ' + String.join(o, ' ; '));
    }
}
