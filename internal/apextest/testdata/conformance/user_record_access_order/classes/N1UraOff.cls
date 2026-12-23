@IsTest private class N1UraOff {
    @IsTest static void observe() {
        List<String> out = new List<String>();
        List<Id> up = N1UraH.accounts(14); List<Id> ids = N1UraH.reversed(up);
        out.add(ask('plain', ids, ''));
        out.add(ask('offsetOnly', ids, ' OFFSET 3'));
        out.add(ask('offset0', ids, ' OFFSET 0'));
        out.add(ask('limitOffset0', ids, ' LIMIT 5 OFFSET 0'));
        out.add(ask('limitOffset', ids, ' LIMIT 5 OFFSET 4'));
        out.add(ask('limitAll', ids, ' LIMIT 50'));
        out.add(ask('limitOffsetPastEnd', ids, ' LIMIT 50 OFFSET 4'));
        out.add(ask('idDesc', ids, ' ORDER BY RecordId DESC'));
        out.add(ask('idLimit', ids, ' ORDER BY RecordId LIMIT 5'));
        out.add(ask('idOffset', ids, ' ORDER BY RecordId LIMIT 5 OFFSET 2'));
        List<Id> gone = new List<Id>(); for (Integer i = 0; i < 14; i += 3) gone.add(ids[i]);
        Database.delete(gone);
        out.add(ask('gonePlain', ids, ''));
        out.add(ask('goneOffset', ids, ' LIMIT 6 OFFSET 2'));
        out.add(ask('goneReadAsc', ids, ' ORDER BY HasReadAccess'));
        out.add(ask('goneReadDesc', ids, ' ORDER BY HasReadAccess DESC'));
        out.add(ask('goneReadLimit', ids, ' ORDER BY HasReadAccess LIMIT 7'));
        out.add(ask('goneReadOffset', ids, ' ORDER BY HasReadAccess LIMIT 7 OFFSET 2'));
        out.add(ask('goneTrueOffset', ids, ' AND HasReadAccess = true LIMIT 4 OFFSET 2'));
        out.add(ask('goneTrueLimit', ids, ' AND HasReadAccess = true LIMIT 4'));
        System.assert(false, 'OBS|' + String.join(out, ' ; '));
    }
    static String ask(String label, List<Id> ids, String tail) {
        Id me = UserInfo.getUserId();
        try {
            return N1UraH.report(label, ids, (List<UserRecordAccess>) Database.query('SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = :me AND RecordId IN :ids' + tail));
        } catch (Exception e) { return label + '_' + e.getMessage().replace(';', ',').replace(' ', '_') + ' in= out='; }
    }
}
