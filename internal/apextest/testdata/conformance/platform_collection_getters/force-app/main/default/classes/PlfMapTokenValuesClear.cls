public class PlfMapTokenValuesClear {
    public static String run() { List<String> t = new List<String>(); Map<String, Schema.SObjectField> one = Schema.SObjectType.Account.fields.getMap(); Integer n = one.size(); one.values().clear(); t.add('changed=' + (one.size() != n)); t.add('secondUnchanged=' + (Schema.SObjectType.Account.fields.getMap().size() == n)); return String.join(t, ' '); }
}
