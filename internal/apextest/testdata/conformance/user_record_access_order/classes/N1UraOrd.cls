@IsTest private class N1UraOrd {
    @IsTest static void observe() {
        List<String> out = new List<String>();
        Id me = UserInfo.getUserId();
        List<Id> ids = N1UraH.accounts(14);
        out.add(ask('byId', ids, ' ORDER BY RecordId'));
        out.add(ask('byRead', ids, ' ORDER BY HasReadAccess'));
        out.add(ask('byLevel', ids, ' ORDER BY MaxAccessLevel DESC'));
        out.add(ask('offset', ids, ' LIMIT 4 OFFSET 3'));
        System.assert(false, 'OBS|' + String.join(out, ' ; '));
    }
    static String ask(String label, List<Id> ids, String tail) {
        Id me = UserInfo.getUserId();
        try {
            return N1UraH.report(label, ids, (List<UserRecordAccess>) Database.query('SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = :me AND RecordId IN :ids' + tail));
        } catch (Exception e) { return label + '_' + e.getMessage().replace(';', ',').replace(' ', '_') + ' in= out='; }
    }
}
