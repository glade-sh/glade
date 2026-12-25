public class PlfRecordTypesOneDescribe {
    public static String run() { List<String> t = new List<String>(); Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe(); Map<String, Schema.RecordTypeInfo> one = d.getRecordTypeInfosByName(); Integer n = one.size(); one.clear(); t.add('secondUnchanged=' + (d.getRecordTypeInfosByName().size() == n)); return String.join(t, ' '); }
}
