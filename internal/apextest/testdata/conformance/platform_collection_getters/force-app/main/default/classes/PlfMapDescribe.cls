public class PlfMapDescribe {
    public static String run() { List<String> t = new List<String>(); Map<String, Schema.SObjectField> one = Account.SObjectType.getDescribe().fields.getMap(); t.add('same=' + ((Object) Account.SObjectType.getDescribe().fields.getMap() === (Object) Account.SObjectType.getDescribe().fields.getMap())); t.add('found=' + (one.containsKey('Name'))); return String.join(t, ' '); }
}
