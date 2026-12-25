public class CstListIdAsText {
    public static String run() { List<Id> a = new List<Id>{ '001000000000001AAA' }; Object o = a; List<String> b = (List<String>) o; b.add('001000000000002AAA'); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
