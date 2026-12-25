public class PlfDmlFields {
    public static String run() { List<String> t = new List<String>(); try { insert new Account(); } catch (DmlException e1) { List<String> f = e1.getDmlFieldNames(0); t.add('names=' + (f.size())); f.clear(); t.add('afterClear=' + (e1.getDmlFieldNames(0).size())); } return String.join(t, ' '); }
}
