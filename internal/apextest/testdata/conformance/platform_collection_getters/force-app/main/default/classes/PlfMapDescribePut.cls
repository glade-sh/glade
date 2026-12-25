public class PlfMapDescribePut {
    public static String run() { List<String> t = new List<String>(); Map<String, Schema.SObjectField> one = Account.SObjectType.getDescribe().fields.getMap(); Integer n = one.size(); one.put('nothing', one.get('name')); t.add('changed=' + (one.size() != n)); t.add('secondUnchanged=' + (Account.SObjectType.getDescribe().fields.getMap().size() == n)); return String.join(t, ' '); }
}
