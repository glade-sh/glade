public class NtKit {
    public static String go(String c, String fl) {
        Id me = UserInfo.getUserId(), t = [SELECT Id FROM CustomNotificationType WHERE DeveloperName = 'NtType'].Id; Account a = new Account(Name = 'a'); insert a; String gone = String.valueOf(t).left(12) + 'zzz';
        NtSrc__c s = new NtSrc__c(Name = 's', TypeId__c = t, Recip__c = me, Title__c = 'title', Body__c = 'body', Target__c = a.Id, Kind__c = 'rec_' + fl);
        if (c == 'base' || c == 'get' || c == 'getNone' || c == 'quick') s.Kind__c = c + '_' + fl; if (c == 'typeGone') s.TypeId__c = gone; if (c == 'typeAccount') s.TypeId__c = a.Id; if (c == 'typeText') s.TypeId__c = 'nope'; if (c == 'typeNull') s.TypeId__c = null;
        if (c == 'recipNone') s.Recip__c = null; if (c == 'recipGone') s.Recip__c = String.valueOf(me).left(12) + 'zzz'; if (c == 'recipAccount') s.Recip__c = a.Id; if (c == 'recipText') s.Recip__c = 'nope'; if (c == 'recipInactive') s.Recip__c = inactive; if (c == 'recipQueue') s.Recip__c = queue;
        if (c == 'titleNull') s.Title__c = null; if (c == 'bodyNull') s.Body__c = null; if (c == 'bothNull') { s.Title__c = null; s.Body__c = null; } if (c == 'targetNull') s.Target__c = null; if (c == 'targetGone') s.Target__c = String.valueOf(a.Id).left(12) + 'zzz'; if (c == 'targetText') s.Target__c = 'nope'; if (c == 'bodyLong') s.Body__c = 'x'.repeat(1000);
        List<Integer> x = lims(); String e = 'saved'; try { insert s; } catch (DmlException z) { e = 'REFUSED ' + z.getDmlType(0) + ' {' + z.getDmlMessage(0) + '}'; } List<Integer> y = lims(); List<String> d = new List<String>(); List<String> n = new List<String>{ 'dml', 'rows', 'queries', 'queryRows', 'push', 'callouts', 'future', 'queueable', 'email', 'publish' }; for (Integer i = 0; i < x.size(); i++) if (x[i] != y[i]) d.add(n[i] + ' ' + (y[i] - x[i]));
        List<String> o = new List<String>(); for (NtLog__c g : [SELECT Name, Msg__c FROM NtLog__c ORDER BY Name]) o.add(g.Name + ' {' + g.Msg__c + '}'); String k = ''; if (c == 'quick') { List<String> kk = new List<String>(); for (NtKid__c q : [SELECT Name, Par__c, Seen__c FROM NtKid__c]) kk.add(q.Name + (q.Par__c == s.Id ? ' under the record' : ' without parent') + ', trigger ' + q.Seen__c); k = ' | kids ' + kk; }
        return e + ' | log ' + (o.isEmpty() ? 'none' : String.join(o, ', ')) + k + ' | limits ' + String.join(d, ', ');
    }
    public static Id inactive; public static Id queue;
    static List<Integer> lims() { return new List<Integer>{ Limits.getDmlStatements(), Limits.getDmlRows(), Limits.getQueries(), Limits.getQueryRows(), Limits.getMobilePushApexCalls(), Limits.getCallouts(), Limits.getFutureCalls(), Limits.getQueueableJobs(), Limits.getEmailInvocations(), Limits.getPublishImmediateDML() }; }
}
