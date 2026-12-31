public class FeState {
    public static String mode; public static Integer counter = 0; public static List<String> log = new List<String>();
    public static void act(Integer n) {
        counter += n; log.add('n' + n); System.debug('FE|trigger n' + n);
        if (mode == 'event') EventBus.publish(new FeEvt__e(Text__c = 'n' + n));
        if (mode == 'now') EventBus.publish(new FeNow__e(Text__c = 'n' + n));
        if (mode == 'job') System.enqueueJob(new FeJob('n' + n));
        if (mode == 'future') FeFuture.run('n' + n);
        if (mode == 'mail') { Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage(); m.setToAddresses(new List<String>{ 'user@example.com' }); m.setSubject('n' + n); m.setPlainTextBody('x'); Messaging.sendEmail(new List<Messaging.SingleEmailMessage>{ m }); }
        if (mode == 'soql') { AggregateResult[] a = [SELECT COUNT(Id) c FROM FeSrc__c GROUP BY Name]; List<List<SObject>> s = [FIND 'nothing' RETURNING Account(Id)]; }
        if (mode == 'other') insert new FeOther__c(Name = 'n' + n);
    }
    public static String now() { return 'queries=' + Limits.getQueries() + ' queryRows=' + Limits.getQueryRows() + ' aggregate=' + Limits.getAggregateQueries() + ' sosl=' + Limits.getSoslQueries() + ' statements=' + Limits.getDmlStatements() + ' rows=' + Limits.getDmlRows() + ' immediate=' + Limits.getPublishImmediateDML() + ' queueable=' + Limits.getQueueableJobs() + ' future=' + Limits.getFutureCalls() + ' mail=' + Limits.getEmailInvocations(); }
    public static String left() { List<String> l = new List<String>(); for (FeSay__c s : [SELECT Name, Text__c FROM FeSay__c ORDER BY Name, Text__c]) l.add(s.Name + ' ' + s.Text__c); for (FeOther__c o : [SELECT Name FROM FeOther__c ORDER BY Name]) l.add('other ' + o.Name); return '[' + String.join(l, ' ; ') + '] logs=' + [SELECT COUNT() FROM FeLog__c]; }
}
