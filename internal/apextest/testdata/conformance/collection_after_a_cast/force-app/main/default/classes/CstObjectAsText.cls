public class CstObjectAsText {
    public static String run() { Map<String, Object> a = new Map<String, Object>{ 'a' => 1 }; Object o = a; Map<String, String> b = (Map<String, String>) o; b.put('b', 'x'); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
