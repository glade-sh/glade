public without sharing class RvwLog {
    public class BoomException extends Exception {}
    public static void put(String s) { insert new RvwNote__c(Name = 'log', Info__c = s.abbreviate(255)); }
    public static String dump() {
        List<String> l = new List<String>();
        for (RvwNote__c n : [SELECT Info__c FROM RvwNote__c WHERE Name = 'log']) l.add(n.Info__c);
        l.sort();
        return 'notes=' + l.size() + ' ' + String.join(l, ' | ');
    }
}
