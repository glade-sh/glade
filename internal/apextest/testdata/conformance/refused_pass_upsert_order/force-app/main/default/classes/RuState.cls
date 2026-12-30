public class RuState {
    public static List<String> log = new List<String>();
    public static String names(List<RuSrc__c> l) { List<String> n = new List<String>(); for (RuSrc__c s : l) n.add(s.Name); return n.size() > 6 ? n.size() + ':' + n[0] + '..' + n[n.size() - 1] : String.join(n, ' '); }
}
