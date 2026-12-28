@IsTest private class EventBatchTest {
    static void send(List<String> words) {
        List<FwxApex__e> events = new List<FwxApex__e>();
        for (String word : words) events.add(new FwxApex__e(Note__c=word));
        EventBus.publish(events);
        Test.getEventBus().deliver();
        System.assert(false, 'ROWS\ndelivery: calls' + EventMark.calls
            + ' markers ' + [SELECT count() FROM Account WHERE Name='marker']
            + ' saved ' + [SELECT count() FROM Contact]
            + ' recovered ' + [SELECT count() FROM Task WHERE Subject='recover']);
    }
    @IsTest static void one() { send(new List<String>{'ok'}); }
    @IsTest static void pair() { send(new List<String>{'ok','ok'}); }
    @IsTest static void oneFault() { send(new List<String>{null}); }
    @IsTest static void bothFault() { send(new List<String>{null,null}); }
    @IsTest static void firstFault() { send(new List<String>{null,'ok'}); }
    @IsTest static void lastFault() { send(new List<String>{'ok',null}); }
    @IsTest static void oneThrow() { send(new List<String>{'throw'}); }
    @IsTest static void sharedThrow() { send(new List<String>{'throw','ok'}); }
    @IsTest static void bothThrow() { send(new List<String>{'throw','throw'}); }
}
