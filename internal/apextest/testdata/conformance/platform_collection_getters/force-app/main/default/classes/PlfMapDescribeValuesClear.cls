public class PlfMapDescribeValuesClear {
    public static String run() { List<String> t = new List<String>(); Map<String, Schema.SObjectField> one = Account.SObjectType.getDescribe().fields.getMap(); Integer n = one.size(); one.values().clear(); t.add('changed=' + (one.size() != n)); t.add('secondUnchanged=' + (Account.SObjectType.getDescribe().fields.getMap().size() == n)); return String.join(t, ' '); }
}
