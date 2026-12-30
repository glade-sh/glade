public class FmState {
    public static Boolean active = false; public static List<String> log = new List<String>();
    public static String stored() { List<String> l = new List<String>(); for (FmMid__c m : [SELECT Total__c, Top__r.Total__c FROM FmMid__c ORDER BY Name]) l.add(m.Total__c + '/' + m.Top__r.Total__c); return String.join(l, ' '); }
}
