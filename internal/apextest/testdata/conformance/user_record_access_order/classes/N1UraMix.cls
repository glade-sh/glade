@IsTest private class N1UraMix {
    @IsTest static void observe() {
        List<String> out = new List<String>();
        List<Id> a = N1UraH.accounts(5); List<Id> c = N1UraH.contacts(5);
        List<Id> mixed = new List<Id>(); for (Integer i = 0; i < 5; i++) { mixed.add(c[i]); mixed.add(a[i]); }
        out.add(N1UraH.report('mixed', mixed, N1UraH.ask(mixed)));
        List<Id> back = N1UraH.reversed(mixed); out.add(N1UraH.report('reversed', back, N1UraH.ask(back)));
        List<Id> dup = new List<Id>(mixed); dup.addAll(mixed); out.add(N1UraH.report('duplicate', dup, N1UraH.ask(dup)));
        Id me = UserInfo.getUserId();
        List<Id> bound = N1UraH.accounts(20);
        List<Id> rev = N1UraH.reversed(bound);
        out.add(N1UraH.report('rev20', rev, N1UraH.ask(rev)));
        out.add(N1UraH.report('limit3', bound, [SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = :me AND RecordId IN :bound LIMIT 3]));
        out.add(N1UraH.report('userLast', bound, [SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE RecordId IN :bound AND UserId = :me]));
        Set<Id> asSet = new Set<Id>(bound);
        out.add(N1UraH.report('set', bound, [SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = :me AND RecordId IN :asSet]));
        out.add(N1UraH.report('dynamic', bound, (List<UserRecordAccess>) Database.query('SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = \'' + me + '\' AND RecordId IN (\'' + String.join(strings(bound), '\',\'') + '\')')));
        out.add(N1UraH.report('readTrue', bound, [SELECT RecordId FROM UserRecordAccess WHERE UserId = :me AND RecordId IN :bound AND HasReadAccess = true]));
        System.assert(false, 'OBS|' + String.join(out, ' ; '));
    }
    static List<String> strings(List<Id> ids) { List<String> o = new List<String>(); for (Id i : ids) o.add(String.valueOf(i)); return o; }
}
