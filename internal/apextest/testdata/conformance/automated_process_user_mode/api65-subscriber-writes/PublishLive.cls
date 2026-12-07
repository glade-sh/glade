public class PublishLive {
    public static void run() {
        Database.insert(new Probe__c(Name = 'seed', Val__c = 'v'), AccessLevel.SYSTEM_MODE);
        System.assert(EventBus.publish(new Evt__e(Note__c = 'n')).isSuccess());
    }
    public static String observations() {
        Map<String, Object> results = new Map<String, Object>();
        for (Obs__c record : (List<Obs__c>) Database.query('SELECT Name, Data__c FROM Obs__c ORDER BY Name', AccessLevel.SYSTEM_MODE)) {
            results.put(record.Name, JSON.deserializeUntyped(record.Data__c));
        }
        return JSON.serialize(results);
    }
}
