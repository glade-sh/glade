public class PlfMapGlobalPut {
    public static String run() { List<String> t = new List<String>(); Map<String, Schema.SObjectType> one = Schema.getGlobalDescribe(); Integer n = one.size(); one.put('nothing', one.get('account')); t.add('changed=' + (one.size() != n)); t.add('secondUnchanged=' + (Schema.getGlobalDescribe().size() == n)); return String.join(t, ' '); }
}
