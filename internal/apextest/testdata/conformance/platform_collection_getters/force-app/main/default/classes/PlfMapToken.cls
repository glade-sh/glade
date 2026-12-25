public class PlfMapToken {
    public static String run() { List<String> t = new List<String>(); Map<String, Schema.SObjectField> one = Schema.SObjectType.Account.fields.getMap(); t.add('same=' + ((Object) Schema.SObjectType.Account.fields.getMap() === (Object) Schema.SObjectType.Account.fields.getMap())); t.add('found=' + (one.containsKey('Name'))); return String.join(t, ' '); }
}
