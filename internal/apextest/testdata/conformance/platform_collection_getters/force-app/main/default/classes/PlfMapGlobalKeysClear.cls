public class PlfMapGlobalKeysClear {
    public static String run() { List<String> t = new List<String>(); Map<String, Schema.SObjectType> one = Schema.getGlobalDescribe(); Integer n = one.size(); one.keySet().clear(); t.add('changed=' + (one.size() != n)); t.add('secondUnchanged=' + (Schema.getGlobalDescribe().size() == n)); return String.join(t, ' '); }
}
