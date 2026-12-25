public class CstObjectAsInteger {
    public static String run() { Map<String, Object> a = new Map<String, Object>{ 'a' => 1 }; Object o = a; Map<String, Integer> b = (Map<String, Integer>) o; b.put('b', 2); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}
