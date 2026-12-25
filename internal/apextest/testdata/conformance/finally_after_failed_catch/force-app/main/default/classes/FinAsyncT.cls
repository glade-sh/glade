@IsTest
private class FinAsyncT {
    static List<String> lines = new List<String>();
    static void done() { System.assert(false, 'ROWS\n' + String.join(lines, '\n')); }
    static void save(String name) {
        FinRun.trail = '';
        try { insert new FinRow__c(Name = name); FinRun.add('ended'); }
        catch (DmlException e) { FinRun.add('out ' + e.getTypeName() + ' ' + e.getDmlType(0) + ' ' + (e.getDmlMessage(0).contains('second') ? 'second' : e.getDmlMessage(0).contains('first') ? 'first' : e.getDmlMessage(0)) + ' rows ' + e.getNumDml()); }
        lines.add(name + ': ' + FinRun.trail + 'saved ' + [SELECT COUNT() FROM FinRow__c]);
    }
    static void job(String kind) {
        Test.startTest(); System.enqueueJob(new FinJob(kind));
        try { Test.stopTest(); FinRun.add('ended'); } catch (Exception e) { FinRun.add('out ' + FinRun.told(e)); }
        lines.add('queueable ' + kind + ': ' + FinRun.trail); done();
    }
    @IsTest static void triggers() { save('before body'); save('before throw'); save('before handler'); save('before no catch'); save('before error'); save('after body'); done(); }
    @IsTest static void queueCall() { job('call'); }
    @IsTest static void queueThrow() { job('throw'); }
    @IsTest static void queueNone() { job('none'); }
    @IsTest static void queueBody() { job('body'); }
}
