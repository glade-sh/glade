public class CstIdTextAsTextText {
    public static String run() { Map<Id, String> a = new Map<Id, String>{ '001000000000001AAA' => 'a' }; Object o = a; Map<String, String> b = (Map<String, String>) o; b.put('001000000000002AAA', 'b'); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
