public class CstTextTextAsIdText {
    public static String run() { Map<String, String> a = new Map<String, String>{ '001000000000001AAA' => 'a' }; Object o = a; Map<Id, String> b = (Map<Id, String>) o; b.put('001000000000002AAA', 'b'); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
