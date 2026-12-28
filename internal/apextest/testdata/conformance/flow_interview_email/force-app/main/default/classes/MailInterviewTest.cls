@IsTest private class MailInterviewTest {
    static void run(String name, String subject) {
        Contact c = new Contact(LastName='Reader',Email='reader@example.com');
        insert c;
        Case a = new Case(Subject='Example', ContactId=c.Id);
        insert a;
        Flow.Interview f = Flow.Interview.createInterview(name, new Map<String,Object>{
            'subjectText'=>subject, 'recipient'=>String.valueOf(c.Id), 'related'=>String.valueOf(a.Id)
        });
        String result = 'done';
        try { f.start(); } catch (Exception ex) { result = ex.getTypeName(); }
        System.assert(false,'ROWS\nresult: ' + result + MailEvents.log + ' mails ' + [SELECT count() FROM EmailMessage] + ' next ' + [SELECT count() FROM Task WHERE Subject='after'] + ' recovered ' + [SELECT count() FROM Task WHERE Subject='recover']);
    }
    @IsTest static void plainOk() { run('LogPlain','ok'); }
    @IsTest static void plainBad() { run('LogPlain','bad'); }
    @IsTest static void plainBefore() { run('LogPlain','before'); }
    @IsTest static void plainAfter() { run('LogPlain','after'); }
    @IsTest static void edgeOk() { run('LogEdge','ok'); }
    @IsTest static void edgeBad() { run('LogEdge','bad'); }
    @IsTest static void edgeBefore() { run('LogEdge','before'); }
    @IsTest static void edgeAfter() { run('LogEdge','after'); }
}
