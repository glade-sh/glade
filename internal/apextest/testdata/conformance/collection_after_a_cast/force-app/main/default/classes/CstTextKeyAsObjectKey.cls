public class CstTextKeyAsObjectKey {
    public static String run() { Map<String, String> a = new Map<String, String>{ 'a' => 'x' }; Object o = a; Map<Object, String> b = (Map<Object, String>) o; b.put('k', 'y'); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
