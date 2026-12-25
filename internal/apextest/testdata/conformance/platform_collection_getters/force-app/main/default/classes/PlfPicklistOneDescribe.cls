public class PlfPicklistOneDescribe {
    public static String run() { List<String> t = new List<String>(); Schema.DescribeFieldResult d = Account.Industry.getDescribe(); List<Schema.PicklistEntry> one = d.getPicklistValues(); Integer n = one.size(); one.clear(); t.add('secondUnchanged=' + (d.getPicklistValues().size() == n)); return String.join(t, ' '); }
}
