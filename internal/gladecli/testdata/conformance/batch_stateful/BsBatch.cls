public class BsBatch implements Database.Batchable<SObject>, Database.Stateful {
    public static Integer st = 0;
    public String kind; public Integer counter = 0; public List<String> items = new List<String>(); public Map<String, Integer> tally = new Map<String, Integer>(); public Deep deep = new Deep();
    public class Deep { public Integer n = 0; }
    public BsBatch(String kind) { this.kind = kind; }
    String see() { return 'counter=' + counter + ' items=' + String.join(items, ',') + ' tally=' + tally + ' deep=' + deep.n + ' static=' + st; }
    static void keep(String kind, String at, String text) { Database.insert(new BsLog__c(Name = 'out', Kind__c = kind, At__c = at, Text__c = text), AccessLevel.SYSTEM_MODE); }
    void raise(String who) { counter++; items.add(who); tally.put(who, counter); deep.n++; st++; }
    public Database.QueryLocator start(Database.BatchableContext c) { raise('start'); return Database.getQueryLocator('SELECT Name, At__c FROM BsLog__c WHERE Name = \'seed\' AND Kind__c = :kind ORDER BY At__c'); }
    public void execute(Database.BatchableContext c, List<BsLog__c> scope) {
        String n = scope[0].At__c; String before = see(); raise('scope' + n);
        if (n != '2' || kind.startsWith('control')) keep(kind, 'scope ' + n, 'before {' + before + '} after {' + see() + '}');
        if (n == '2') {
            if (kind.startsWith('replaced')) { items = new List<String>{ 'replaced' }; deep = new Deep(); deep.n = 100; }
            if (kind.startsWith('throws') || kind.startsWith('replaced')) throw new IllegalArgumentException('scope 2 stops ' + see());
            if (kind.startsWith('dml')) Database.insert(new BsLog__c(Name = 'out', Kind__c = kind, At__c = 'x'.repeat(300)), AccessLevel.SYSTEM_MODE);
            if (kind.startsWith('limit')) while (true) { List<BsLog__c> q = [SELECT Id FROM BsLog__c LIMIT 1]; }
        }
    }
    public void finish(Database.BatchableContext c) {
        AsyncApexJob j = [SELECT Status, TotalJobItems, JobItemsProcessed, NumberOfErrors, ExtendedStatus FROM AsyncApexJob WHERE Id = :c.getJobId() WITH SYSTEM_MODE];
        keep(kind, 'finish', '{' + see() + '} job ' + j.Status + ' total ' + j.TotalJobItems + ' processed ' + j.JobItemsProcessed + ' errors ' + j.NumberOfErrors + ' extended ' + j.ExtendedStatus);
    }
}
