@IsTest private class N1UraGone {
    @IsTest static void observe() {
        List<String> out = new List<String>();
        Id me = UserInfo.getUserId();
        List<Id> ids = N1UraH.accounts(20);
        List<Id> gone = new List<Id>(); for (Integer i = 0; i < 20; i += 2) gone.add(ids[i]);
        Database.delete(gone);
        List<UserRecordAccess> rows = N1UraH.ask(ids);
        out.add(N1UraH.report('deleted', ids, rows));
        String read = ''; for (UserRecordAccess r : rows) read += r.HasReadAccess ? 'T' : 'F';
        out.add('read_' + read + ' in= out=');
        out.add(N1UraH.report('deletedReadTrue', ids, [SELECT RecordId FROM UserRecordAccess WHERE UserId = :me AND RecordId IN :ids AND HasReadAccess = true]));
        List<Id> left = new List<Id>(); for (Integer i = 1; i < 20; i += 2) left.add(ids[i]);
        out.add(N1UraH.report('left', left, N1UraH.ask(left)));
        System.assert(false, 'OBS|' + String.join(out, ' ; '));
    }
}
