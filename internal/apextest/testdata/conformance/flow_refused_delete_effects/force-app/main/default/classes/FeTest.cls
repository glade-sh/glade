@IsTest
private class FeTest {
    static void go(String mode, String shape) {
        String obj = mode == 'action' ? 'FiSrc__c' : 'FeSrc__c'; FeState.mode = mode;
        List<SObject> l = (List<SObject>) Type.forName('List<' + obj + '>').newInstance();
        for (Integer i = 0; i < 3; i++) { SObject x = (SObject) Type.forName(obj).newInstance(); x.put('Name', ((shape == 'mid' || shape == 'atomic') && i == 1 || shape == 'all' ? 'bad' : 'r') + i); l.add(x); }
        insert l; Test.startTest(); String o = FeRun.run(l, shape); Test.stopTest(); System.assert(false, 'OBS ' + o + ' | after stopTest ' + FeState.left());
    }
    @IsTest static void event_none() { go('event', 'none'); }
    @IsTest static void event_mid() { go('event', 'mid'); }
    @IsTest static void event_all() { go('event', 'all'); }
    @IsTest static void event_atomic() { go('event', 'atomic'); }
    @IsTest static void now_none() { go('now', 'none'); }
    @IsTest static void now_mid() { go('now', 'mid'); }
    @IsTest static void now_all() { go('now', 'all'); }
    @IsTest static void now_atomic() { go('now', 'atomic'); }
    @IsTest static void job_none() { go('job', 'none'); }
    @IsTest static void job_mid() { go('job', 'mid'); }
    @IsTest static void job_all() { go('job', 'all'); }
    @IsTest static void job_atomic() { go('job', 'atomic'); }
    @IsTest static void future_none() { go('future', 'none'); }
    @IsTest static void future_mid() { go('future', 'mid'); }
    @IsTest static void future_all() { go('future', 'all'); }
    @IsTest static void future_atomic() { go('future', 'atomic'); }
    @IsTest static void mail_none() { go('mail', 'none'); }
    @IsTest static void mail_mid() { go('mail', 'mid'); }
    @IsTest static void mail_all() { go('mail', 'all'); }
    @IsTest static void mail_atomic() { go('mail', 'atomic'); }
    @IsTest static void soql_none() { go('soql', 'none'); }
    @IsTest static void soql_mid() { go('soql', 'mid'); }
    @IsTest static void soql_all() { go('soql', 'all'); }
    @IsTest static void soql_atomic() { go('soql', 'atomic'); }
    @IsTest static void other_none() { go('other', 'none'); }
    @IsTest static void other_mid() { go('other', 'mid'); }
    @IsTest static void other_all() { go('other', 'all'); }
    @IsTest static void other_atomic() { go('other', 'atomic'); }
    @IsTest static void action_none() { go('action', 'none'); }
    @IsTest static void action_mid() { go('action', 'mid'); }
    @IsTest static void action_all() { go('action', 'all'); }
    @IsTest static void action_atomic() { go('action', 'atomic'); }
}
