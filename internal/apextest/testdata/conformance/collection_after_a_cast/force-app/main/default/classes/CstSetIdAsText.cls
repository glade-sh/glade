public class CstSetIdAsText {
    public static String run() { Set<Id> a = new Set<Id>{ '001000000000001AAA' }; Object o = a; Set<String> b = (Set<String>) o; b.add('001000000000002AAA'); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
