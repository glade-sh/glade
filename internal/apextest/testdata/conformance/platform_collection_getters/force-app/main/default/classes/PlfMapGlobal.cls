public class PlfMapGlobal {
    public static String run() { List<String> t = new List<String>(); Map<String, Schema.SObjectType> one = Schema.getGlobalDescribe(); t.add('same=' + ((Object) Schema.getGlobalDescribe() === (Object) Schema.getGlobalDescribe())); t.add('found=' + (one.containsKey('Account'))); return String.join(t, ' '); }
}
