@IsTest private class N1UraSort {
    @IsTest static void observe() {
        List<String> out = new List<String>();
        for (Integer n : new List<Integer>{6, 7, 14, 45}) {
            List<Id> up = N1UraH.accounts(n); List<Id> ids = N1UraH.reversed(up);
            List<Id> gone = new List<Id>(); for (Integer i = 0; i < n; i += 3) gone.add(ids[i]);
            Database.delete(gone);
            for (String tail : new List<String>{'', ' ORDER BY HasReadAccess', ' ORDER BY HasReadAccess DESC', ' ORDER BY HasReadAccess LIMIT 2', ' ORDER BY HasReadAccess DESC LIMIT 5', ' ORDER BY HasReadAccess OFFSET 1', ' ORDER BY HasReadAccess DESC LIMIT 5 OFFSET 1', ' ORDER BY HasReadAccess, RecordId DESC', ' ORDER BY HasReadAccess DESC NULLS LAST, HasEditAccess', ' ORDER BY MaxAccessLevel', ' ORDER BY MaxAccessLevel DESC LIMIT 3'}) {
                out.add(ask(tail.trim().replace(' ', '_').replace(',', '+') + '_n' + n, ids, tail));
            }
        }
        System.assert(false, 'OBS|' + String.join(out, ' ; '));
    }
    static String ask(String label, List<Id> ids, String tail) {
        Id me = UserInfo.getUserId();
        try {
            return N1UraH.report(label, ids, (List<UserRecordAccess>) Database.query('SELECT RecordId, HasReadAccess, HasEditAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :me AND RecordId IN :ids' + tail));
        } catch (Exception e) { return label + '_' + e.getMessage().replace(';', ',').replace(' ', '_') + ' in= out='; }
    }
}
